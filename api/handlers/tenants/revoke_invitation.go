package tenants

import (
	"errors"
	"net/http"
	"strconv"

	"github/johnelipse/orderflow/initiallizers"
	modeltypes "github/johnelipse/orderflow/modelTypes"
	"github/johnelipse/orderflow/models"
	"github/johnelipse/orderflow/services/audit"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type RevokeInvitationResponse struct {
	Success bool                     `json:"success" example:"true"`
	Data    TenantInvitationResponse `json:"data"`
	Message string                   `json:"message" example:"Invitation revoked successfully."`
}

// RevokeInvitation godoc
// @Summary Revoke a tenant invitation
// @Description Revokes a pending invitation. The authenticated user must be an active owner or admin.
// @Tags Tenants
// @Produce json
// @Security CookieAuth
// @Param tenantID path int true "Tenant ID"
// @Param invitationID path int true "Invitation ID"
// @Success 200 {object} RevokeInvitationResponse
// @Failure 400 {object} initiallizers.ErrorResponse
// @Failure 401 {object} initiallizers.ErrorResponse
// @Failure 403 {object} initiallizers.ErrorResponse
// @Failure 404 {object} initiallizers.ErrorResponse
// @Failure 409 {object} initiallizers.ErrorResponse
// @Failure 500 {object} initiallizers.ErrorResponse
// @Router /tenants/{tenantID}/invitations/{invitationID}/revoke [post]
func RevokeInvitation(c *gin.Context) {
	user, ok := authenticatedUser(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, initiallizers.ErrorResponse{Success: false, Error: "Unauthorized"})
		return
	}

	tenantID, valid := parseTenantID(c.Param("tenantID"))
	if !valid {
		c.JSON(http.StatusBadRequest, initiallizers.ErrorResponse{Success: false, Error: "Invalid tenant ID"})
		return
	}

	invitationID64, err := strconv.ParseUint(c.Param("invitationID"), 10, 64)
	if err != nil || invitationID64 == 0 {
		c.JSON(http.StatusBadRequest, initiallizers.ErrorResponse{Success: false, Error: "Invalid invitation ID"})
		return
	}
	invitationID := uint(invitationID64)

	member, err := findActiveMembership(user.ID, tenantID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, initiallizers.ErrorResponse{Success: false, Error: "Tenant not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, initiallizers.ErrorResponse{Success: false, Error: "Failed to check tenant access"})
		return
	}
	if !canManageTenant(member.Role) {
		c.JSON(http.StatusForbidden, initiallizers.ErrorResponse{Success: false, Error: "You do not have permission to revoke invitations"})
		return
	}

	var invitation models.Invitation
	if err := initiallizers.DB.Where("id = ? AND tenant_id = ?", invitationID, tenantID).First(&invitation).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, initiallizers.ErrorResponse{Success: false, Error: "Invitation not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, initiallizers.ErrorResponse{Success: false, Error: "Failed to fetch invitation"})
		return
	}

	if invitation.Status != models.InvitationPending {
		c.JSON(http.StatusConflict, initiallizers.ErrorResponse{Success: false, Error: "Only pending invitations can be revoked"})
		return
	}

	if err := initiallizers.DB.Model(&invitation).Update("status", models.InvitationRevoked).Error; err != nil {
		c.JSON(http.StatusInternalServerError, initiallizers.ErrorResponse{Success: false, Error: "Failed to revoke invitation"})
		return
	}
	invitation.Status = models.InvitationRevoked

	var acceptedAt *string
	if invitation.AcceptedAt != nil {
		s := invitation.AcceptedAt.UTC().Format("2006-01-02T15:04:05Z07:00")
		acceptedAt = &s
	}

	audit.LogFromContext(c, initiallizers.DB, tenantID, user.ID, "invitation.revoked", "invitation", &invitation.ID, map[string]any{
		"email": invitation.Email,
		"role":  invitation.Role,
	})

	c.JSON(http.StatusOK, RevokeInvitationResponse{
		Success: true,
		Message: "Invitation revoked successfully.",
		Data: TenantInvitationResponse{
			ID:         invitation.ID,
			TenantID:   invitation.TenantID,
			Email:      invitation.Email,
			Role:       modeltypes.MemberRole(invitation.Role),
			Status:     modeltypes.InvitationStatus(invitation.Status),
			InvitedBy:  invitation.InvitedBy,
			ExpiresAt:  invitation.ExpiresAt.UTC().Format("2006-01-02T15:04:05Z07:00"),
			AcceptedAt: acceptedAt,
			CreatedAt:  invitation.CreatedAt.UTC().Format("2006-01-02T15:04:05Z07:00"),
		},
	})
}
