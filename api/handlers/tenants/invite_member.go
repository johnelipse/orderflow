package tenants

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github/johnelipse/orderflow/auth"
	"github/johnelipse/orderflow/config"
	"github/johnelipse/orderflow/initiallizers"
	modeltypes "github/johnelipse/orderflow/modelTypes"
	"github/johnelipse/orderflow/models"
	"github/johnelipse/orderflow/services"
	"github/johnelipse/orderflow/services/audit"
	"github/johnelipse/orderflow/services/notifications"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

const invitationTTL = 7 * 24 * time.Hour

type InviteMemberResponse struct {
	Success bool                            `json:"success" example:"true"`
	Data    modeltypes.InviteMemberResponse `json:"data"`
	Message string                          `json:"message" example:"Invitation created successfully."`
}

// InviteMember godoc
// @Summary Invite a tenant member
// @Description Creates a pending invitation for an email address. Owners may invite any role; admins may invite manager or staff only.
// @Description Outside production the raw invitation token is returned in the response until email delivery is configured.
// @Tags Tenants
// @Accept json
// @Produce json
// @Security CookieAuth
// @Param tenantID path int true "Tenant ID"
// @Param request body modeltypes.InviteMemberRequest true "Invitation details"
// @Success 201 {object} InviteMemberResponse
// @Failure 400 {object} initiallizers.ErrorResponse
// @Failure 401 {object} initiallizers.ErrorResponse
// @Failure 403 {object} initiallizers.ErrorResponse
// @Failure 404 {object} initiallizers.ErrorResponse
// @Failure 409 {object} initiallizers.ErrorResponse
// @Failure 500 {object} initiallizers.ErrorResponse
// @Router /tenants/{tenantID}/invitations [post]
func InviteMember(c *gin.Context) {
	user, ok := authenticatedUser(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, initiallizers.ErrorResponse{
			Success: false,
			Error:   "Unauthorized",
		})
		return
	}

	tenantID, valid := parseTenantID(c.Param("tenantID"))
	if !valid {
		c.JSON(http.StatusBadRequest, initiallizers.ErrorResponse{
			Success: false,
			Error:   "Invalid tenant ID",
		})
		return
	}

	actor, err := findActiveMembership(user.ID, tenantID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, initiallizers.ErrorResponse{
				Success: false,
				Error:   "Tenant not found",
			})
			return
		}
		c.JSON(http.StatusInternalServerError, initiallizers.ErrorResponse{
			Success: false,
			Error:   "Failed to check tenant access",
		})
		return
	}

	if !canManageTenant(actor.Role) {
		c.JSON(http.StatusForbidden, initiallizers.ErrorResponse{
			Success: false,
			Error:   "You do not have permission to invite members",
		})
		return
	}

	var req modeltypes.InviteMemberRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, initiallizers.ErrorResponse{
			Success: false,
			Error:   "Invalid input: " + err.Error(),
		})
		return
	}

	invitedRole := models.MemberRole(req.Role)
	if !canAssignRole(actor.Role, invitedRole) {
		c.JSON(http.StatusForbidden, initiallizers.ErrorResponse{
			Success: false,
			Error:   "You do not have permission to assign this role",
		})
		return
	}

	email := strings.ToLower(strings.TrimSpace(req.Email))
	if email == "" {
		c.JSON(http.StatusBadRequest, initiallizers.ErrorResponse{
			Success: false,
			Error:   "Email is required",
		})
		return
	}

	var tenant models.Tenant
	if err := initiallizers.DB.First(&tenant, tenantID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, initiallizers.ErrorResponse{
				Success: false,
				Error:   "Tenant not found",
			})
			return
		}
		c.JSON(http.StatusInternalServerError, initiallizers.ErrorResponse{
			Success: false,
			Error:   "Failed to fetch tenant",
		})
		return
	}
	if tenant.Status != models.TenantActive {
		c.JSON(http.StatusConflict, initiallizers.ErrorResponse{
			Success: false,
			Error:   "Tenant is not active",
		})
		return
	}

	var existingUser models.User
	userErr := initiallizers.DB.Where("LOWER(email) = ?", email).First(&existingUser).Error
	if userErr == nil {
		var membershipCount int64
		if err := initiallizers.DB.Model(&models.TenantMember{}).
			Where("tenant_id = ? AND user_id = ?", tenantID, existingUser.ID).
			Count(&membershipCount).Error; err != nil {
			c.JSON(http.StatusInternalServerError, initiallizers.ErrorResponse{
				Success: false,
				Error:   "Failed to check membership",
			})
			return
		}
		if membershipCount > 0 {
			c.JSON(http.StatusConflict, initiallizers.ErrorResponse{
				Success: false,
				Error:   "User is already a member of this tenant",
			})
			return
		}
	} else if !errors.Is(userErr, gorm.ErrRecordNotFound) {
		c.JSON(http.StatusInternalServerError, initiallizers.ErrorResponse{
			Success: false,
			Error:   "Failed to check user",
		})
		return
	}

	now := time.Now()
	var pendingCount int64
	if err := initiallizers.DB.Model(&models.Invitation{}).
		Where("tenant_id = ? AND LOWER(email) = ? AND status = ? AND expires_at > ?", tenantID, email, models.InvitationPending, now).
		Count(&pendingCount).Error; err != nil {
		c.JSON(http.StatusInternalServerError, initiallizers.ErrorResponse{
			Success: false,
			Error:   "Failed to check invitations",
		})
		return
	}
	if pendingCount > 0 {
		c.JSON(http.StatusConflict, initiallizers.ErrorResponse{
			Success: false,
			Error:   "A pending invitation already exists for this email",
		})
		return
	}

	rawToken, err := auth.GenerateToken()
	if err != nil {
		c.JSON(http.StatusInternalServerError, initiallizers.ErrorResponse{
			Success: false,
			Error:   "Failed to generate invitation token",
		})
		return
	}

	invitation := models.Invitation{
		TenantID:  tenantID,
		Email:     email,
		Role:      invitedRole,
		TokenHash: auth.HashToken(rawToken),
		Status:    models.InvitationPending,
		InvitedBy: strconv.FormatUint(uint64(user.ID), 10),
		ExpiresAt: now.Add(invitationTTL),
	}

	cfg, cfgErr := config.Load()
	resendConfigured := cfgErr == nil && strings.TrimSpace(cfg.ResendAPIKey) != ""

	response := modeltypes.InviteMemberResponse{
		TenantID:  invitation.TenantID,
		Email:     invitation.Email,
		Role:      modeltypes.MemberRole(invitation.Role),
		Status:    modeltypes.InvitationStatus(models.InvitationPending),
		ExpiresAt: invitation.ExpiresAt,
	}
	message := "Invitation created successfully."

	if resendConfigured {
		var emailErr error
		txErr := initiallizers.DB.Transaction(func(tx *gorm.DB) error {
			if err := tx.Create(&invitation).Error; err != nil {
				return err
			}
			emailErr = services.SendInvitationEmail(c.Request.Context(), cfg, invitation.Email, tenant.Name, string(invitation.Role), user.Name, rawToken)
			if emailErr != nil {
				return emailErr // rolls back invitation creation
			}
			return nil
		})
		if txErr != nil {
			if emailErr != nil {
				c.JSON(http.StatusBadGateway, initiallizers.ErrorResponse{
					Success: false,
					Error:   "Invitation email could not be sent: " + emailErr.Error(),
				})
				return
			}
			c.JSON(http.StatusInternalServerError, initiallizers.ErrorResponse{
				Success: false,
				Error:   "Failed to create invitation",
			})
			return
		}
		response.InvitationID = invitation.ID
		response.ExpiresAt = invitation.ExpiresAt
		response.Status = modeltypes.InvitationStatus(invitation.Status)
		message = "Invitation email sent successfully."
	} else {
		if err := initiallizers.DB.Create(&invitation).Error; err != nil {
			c.JSON(http.StatusInternalServerError, initiallizers.ErrorResponse{
				Success: false,
				Error:   "Failed to create invitation",
			})
			return
		}
		response.InvitationID = invitation.ID
		response.ExpiresAt = invitation.ExpiresAt
		response.Status = modeltypes.InvitationStatus(invitation.Status)
		if cfgErr == nil && !strings.EqualFold(cfg.AppEnv, "production") {
			// No email provider configured in dev: return token for manual testing.
			response.Token = rawToken
			message = "Invitation created. Share the token with the invitee."
		}
	}

	audit.LogFromContext(c, initiallizers.DB, tenantID, user.ID, "member.invited", "invitation", &invitation.ID, map[string]any{
		"email": invitation.Email,
		"role":  invitation.Role,
	})
	actorID := user.ID
	notifications.NotifyTenantRoles(initiallizers.DB, tenantID, []models.MemberRole{models.RoleOwner, models.RoleAdmin}, user.ID, notifications.CreateInput{
		ActorID:    &actorID,
		Type:       "member.invited",
		Title:      "Team invitation sent",
		Body:       fmt.Sprintf("%s invited %s as %s.", user.Name, invitation.Email, invitation.Role),
		EntityType: "invitation",
		EntityID:   &invitation.ID,
		Metadata:   map[string]any{"email": invitation.Email, "role": invitation.Role},
	})

	c.JSON(http.StatusCreated, initiallizers.SuccessResponse{
		Success: true,
		Message: message,
		Data:    response,
	})
}
