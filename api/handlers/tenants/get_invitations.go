package tenants

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github/johnelipse/orderflow/initiallizers"
	modeltypes "github/johnelipse/orderflow/modelTypes"
	"github/johnelipse/orderflow/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type TenantInvitationResponse struct {
	ID        uint                    `json:"id"`
	TenantID  uint                    `json:"tenant_id"`
	Email     string                  `json:"email"`
	Role      modeltypes.MemberRole   `json:"role"`
	Status    modeltypes.InvitationStatus `json:"status"`
	InvitedBy string                  `json:"invited_by"`
	ExpiresAt string                  `json:"expires_at"`
	AcceptedAt *string                `json:"accepted_at"`
	CreatedAt string                  `json:"created_at"`
}

type TenantInvitationsResponse struct {
	Success bool                       `json:"success" example:"true"`
	Data    []TenantInvitationResponse `json:"data"`
	Meta    modeltypes.PaginationMeta  `json:"meta"`
	Message string                     `json:"message" example:"Invitations fetched successfully."`
}

// GetTenantInvitations godoc
// @Summary List tenant invitations
// @Description Returns invitations for a tenant. The authenticated user must be an active owner or admin.
// @Tags Tenants
// @Produce json
// @Security CookieAuth
// @Param tenantID path int true "Tenant ID"
// @Param page query int false "Page number (default 1)"
// @Param limit query int false "Page size (default 20, max 100)"
// @Param status query string false "Filter by status (pending, accepted, expired, revoked, all). Defaults to all."
// @Success 200 {object} TenantInvitationsResponse
// @Failure 400 {object} initiallizers.ErrorResponse
// @Failure 401 {object} initiallizers.ErrorResponse
// @Failure 403 {object} initiallizers.ErrorResponse
// @Failure 404 {object} initiallizers.ErrorResponse
// @Failure 500 {object} initiallizers.ErrorResponse
// @Router /tenants/{tenantID}/invitations [get]
func GetTenantInvitations(c *gin.Context) {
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
		c.JSON(http.StatusForbidden, initiallizers.ErrorResponse{Success: false, Error: "You do not have permission to view invitations"})
		return
	}

	page := 1
	if raw := strings.TrimSpace(c.Query("page")); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil || v < 1 {
			c.JSON(http.StatusBadRequest, initiallizers.ErrorResponse{Success: false, Error: "Invalid page"})
			return
		}
		page = v
	}
	limit := 20
	if raw := strings.TrimSpace(c.Query("limit")); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil || v < 1 {
			c.JSON(http.StatusBadRequest, initiallizers.ErrorResponse{Success: false, Error: "Invalid limit"})
			return
		}
		if v > 100 {
			v = 100
		}
		limit = v
	}

	status := strings.ToLower(strings.TrimSpace(c.DefaultQuery("status", "all")))
	switch status {
	case "pending", "accepted", "expired", "revoked", "all":
	default:
		c.JSON(http.StatusBadRequest, initiallizers.ErrorResponse{Success: false, Error: "Invalid status filter"})
		return
	}

	base := initiallizers.DB.Model(&models.Invitation{}).Where("tenant_id = ?", tenantID)
	if status != "all" {
		base = base.Where("status = ?", status)
	}

	var total int64
	if err := base.Count(&total).Error; err != nil {
		c.JSON(http.StatusInternalServerError, initiallizers.ErrorResponse{Success: false, Error: "Failed to count invitations"})
		return
	}

	var invitations []models.Invitation
	q := initiallizers.DB.Where("tenant_id = ?", tenantID)
	if status != "all" {
		q = q.Where("status = ?", status)
	}
	if err := q.Order("created_at DESC").Offset((page - 1) * limit).Limit(limit).Find(&invitations).Error; err != nil {
		c.JSON(http.StatusInternalServerError, initiallizers.ErrorResponse{Success: false, Error: "Failed to fetch invitations"})
		return
	}

	data := make([]TenantInvitationResponse, 0, len(invitations))
	for _, inv := range invitations {
		var acceptedAt *string
		if inv.AcceptedAt != nil {
			s := inv.AcceptedAt.UTC().Format("2006-01-02T15:04:05Z07:00")
			acceptedAt = &s
		}
		data = append(data, TenantInvitationResponse{
			ID:         inv.ID,
			TenantID:   inv.TenantID,
			Email:      inv.Email,
			Role:       modeltypes.MemberRole(inv.Role),
			Status:     modeltypes.InvitationStatus(inv.Status),
			InvitedBy:  inv.InvitedBy,
			ExpiresAt:  inv.ExpiresAt.UTC().Format("2006-01-02T15:04:05Z07:00"),
			AcceptedAt: acceptedAt,
			CreatedAt:  inv.CreatedAt.UTC().Format("2006-01-02T15:04:05Z07:00"),
		})
	}

	c.JSON(http.StatusOK, TenantInvitationsResponse{
		Success: true,
		Message: "Invitations fetched successfully.",
		Data:    data,
		Meta:    modeltypes.PaginationMeta{Page: page, Limit: limit, Total: total},
	})
}
