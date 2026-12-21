package tenants

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github/johnelipse/orderflow/auth"
	"github/johnelipse/orderflow/initiallizers"
	modeltypes "github/johnelipse/orderflow/modelTypes"
	"github/johnelipse/orderflow/models"
	"github/johnelipse/orderflow/services/audit"
	"github/johnelipse/orderflow/services/notifications"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type AcceptInvitationResponse struct {
	Success bool                                `json:"success" example:"true"`
	Data    modeltypes.AcceptInvitationResponse `json:"data"`
	Message string                              `json:"message" example:"Invitation accepted successfully."`
}

// AcceptInvitation godoc
// @Summary Accept a tenant invitation
// @Description Accepts a pending invitation for the authenticated user's email address.
// @Tags Invitations
// @Accept json
// @Produce json
// @Security CookieAuth
// @Param request body modeltypes.AcceptInvitationRequest true "Invitation token"
// @Success 200 {object} AcceptInvitationResponse
// @Failure 400 {object} initiallizers.ErrorResponse
// @Failure 401 {object} initiallizers.ErrorResponse
// @Failure 403 {object} initiallizers.ErrorResponse
// @Failure 409 {object} initiallizers.ErrorResponse
// @Failure 500 {object} initiallizers.ErrorResponse
// @Router /invitations/accept [post]
func AcceptInvitation(c *gin.Context) {
	user, ok := authenticatedUser(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, initiallizers.ErrorResponse{
			Success: false,
			Error:   "Unauthorized",
		})
		return
	}

	var req modeltypes.AcceptInvitationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, initiallizers.ErrorResponse{
			Success: false,
			Error:   "Invalid input: " + err.Error(),
		})
		return
	}

	rawToken := strings.TrimSpace(req.Token)
	if rawToken == "" {
		c.JSON(http.StatusBadRequest, initiallizers.ErrorResponse{
			Success: false,
			Error:   "Invitation token is required",
		})
		return
	}

	var acceptedTenant models.Tenant
	var acceptedRole models.MemberRole

	err := initiallizers.DB.Transaction(func(tx *gorm.DB) error {
		now := time.Now()

		var invitation models.Invitation
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("token_hash = ?", auth.HashToken(rawToken)).
			First(&invitation).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return errInvitationInvalid
			}
			return err
		}

		if invitation.Status != models.InvitationPending {
			return errInvitationInvalid
		}
		if !invitation.ExpiresAt.After(now) {
			if err := tx.Model(&invitation).Update("status", models.InvitationExpired).Error; err != nil {
				return err
			}
			return errInvitationExpired
		}
		if !strings.EqualFold(strings.TrimSpace(invitation.Email), strings.TrimSpace(user.Email)) {
			return errInvitationEmailMismatch
		}

		var tenant models.Tenant
		if err := tx.First(&tenant, invitation.TenantID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return errInvitationInvalid
			}
			return err
		}
		if tenant.Status != models.TenantActive {
			return errTenantNotActive
		}

		var existing models.TenantMember
		findErr := tx.Where("tenant_id = ? AND user_id = ?", tenant.ID, user.ID).First(&existing).Error
		if findErr == nil {
			return errAlreadyMember
		}
		if !errors.Is(findErr, gorm.ErrRecordNotFound) {
			return findErr
		}

		joinedAt := now
		member := models.TenantMember{
			TenantID: tenant.ID,
			UserID:   user.ID,
			Role:     invitation.Role,
			Status:   models.MemberActive,
			JoinedAt: &joinedAt,
		}
		if err := tx.Create(&member).Error; err != nil {
			return err
		}

		if err := tx.Model(&invitation).Updates(map[string]interface{}{
			"status":      models.InvitationAccepted,
			"accepted_at": now,
		}).Error; err != nil {
			return err
		}

		acceptedTenant = tenant
		acceptedRole = invitation.Role

		// Audit + notify. Notifications are enqueued to the durable outbox in the
		// same transaction so they commit with membership acceptance.
		actorID := user.ID
		_ = audit.Log(tx, tenant.ID, user.ID, "invitation.accepted", "invitation", &invitation.ID, map[string]any{
			"email": user.Email,
			"role":  invitation.Role,
		}, strings.TrimSpace(c.ClientIP()))
		_ = notifications.EnqueueNotifyTenantRoles(tx, tenant.ID, []models.MemberRole{models.RoleOwner, models.RoleAdmin}, user.ID, notifications.CreateInput{
			ActorID:    &actorID,
			Type:       "invitation.accepted",
			Title:      "Invitation accepted",
			Body:       fmt.Sprintf("%s joined %s as %s.", user.Name, tenant.Name, invitation.Role),
			EntityType: "member",
			EntityID:   nil,
			Metadata:   map[string]any{"email": user.Email, "role": invitation.Role},
		})
		// Also notify inviter if identifiable and different.
		if inviterID, err := strconv.ParseUint(strings.TrimSpace(invitation.InvitedBy), 10, 64); err == nil && inviterID > 0 && uint(inviterID) != user.ID {
			_ = notifications.EnqueueCreate(tx, notifications.CreateInput{
				TenantID:   tenant.ID,
				UserID:     uint(inviterID),
				ActorID:    &actorID,
				Type:       "invitation.accepted",
				Title:      "Your invite was accepted",
				Body:       fmt.Sprintf("%s accepted your invitation to %s.", user.Name, tenant.Name),
				EntityType: "invitation",
				EntityID:   &invitation.ID,
				Metadata:   map[string]any{"email": user.Email, "role": invitation.Role},
			})
		}
		return nil
	})

	if err != nil {
		switch {
		case errors.Is(err, errInvitationInvalid):
			c.JSON(http.StatusBadRequest, initiallizers.ErrorResponse{
				Success: false,
				Error:   "Invitation is invalid or no longer pending",
			})
		case errors.Is(err, errInvitationExpired):
			c.JSON(http.StatusBadRequest, initiallizers.ErrorResponse{
				Success: false,
				Error:   "Invitation has expired",
			})
		case errors.Is(err, errInvitationEmailMismatch):
			c.JSON(http.StatusForbidden, initiallizers.ErrorResponse{
				Success: false,
				Error:   "This invitation was sent to a different email address",
			})
		case errors.Is(err, errAlreadyMember):
			c.JSON(http.StatusConflict, initiallizers.ErrorResponse{
				Success: false,
				Error:   "You are already a member of this tenant",
			})
		case errors.Is(err, errTenantNotActive):
			c.JSON(http.StatusConflict, initiallizers.ErrorResponse{
				Success: false,
				Error:   "This tenant is not active",
			})
		case isUniqueViolation(err):
			c.JSON(http.StatusConflict, initiallizers.ErrorResponse{
				Success: false,
				Error:   "You are already a member of this tenant",
			})
		default:
			c.JSON(http.StatusInternalServerError, initiallizers.ErrorResponse{
				Success: false,
				Error:   "Failed to accept invitation",
			})
		}
		return
	}

	c.JSON(http.StatusOK, initiallizers.SuccessResponse{
		Success: true,
		Message: "Invitation accepted successfully.",
		Data: modeltypes.AcceptInvitationResponse{
			TenantID: acceptedTenant.ID,
			Name:     acceptedTenant.Name,
			Slug:     acceptedTenant.Slug,
			Role:     modeltypes.MemberRole(acceptedRole),
			Status:   modeltypes.MemberActive,
		},
	})
}
