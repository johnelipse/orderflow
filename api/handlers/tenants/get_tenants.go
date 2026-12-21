package tenants

import (
	"net/http"
	"strconv"
	"strings"

	"github/johnelipse/orderflow/initiallizers"
	modeltypes "github/johnelipse/orderflow/modelTypes"
	"github/johnelipse/orderflow/models"

	"github.com/gin-gonic/gin"
)

type AllTenantsResponse struct {
	Success bool                            `json:"success" example:"true"`
	Data    []modeltypes.UserTenantResponse `json:"data"`
	Meta    modeltypes.PaginationMeta       `json:"meta"`
	Message string                          `json:"message" example:"Tenants fetched successfully."`
}

// GetAllTenants godoc
// @Summary Get the current user's tenants
// @Description Returns only tenants where the authenticated user has an active membership.
// @Tags Tenants
// @Produce json
// @Security CookieAuth
// @Param page query int false "Page number (default 1)"
// @Param limit query int false "Page size (default 20, max 100)"
// @Success 200 {object} AllTenantsResponse
// @Failure 401 {object} initiallizers.ErrorResponse
// @Failure 500 {object} initiallizers.ErrorResponse
// @Router /tenants [get]
func GetAllTenants(c *gin.Context) {
	user, ok := authenticatedUser(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, initiallizers.ErrorResponse{Success: false, Error: "Unauthorized"})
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

	base := initiallizers.DB.Model(&models.TenantMember{}).Where("user_id = ? AND status = ?", user.ID, models.MemberActive)
	var total int64
	if err := base.Count(&total).Error; err != nil {
		c.JSON(http.StatusInternalServerError, initiallizers.ErrorResponse{Success: false, Error: "Failed to fetch tenants"})
		return
	}

	var memberships []models.TenantMember
	if err := initiallizers.DB.
		Preload("Tenant").
		Where("user_id = ? AND status = ?", user.ID, models.MemberActive).
		Order("tenant_members.created_at ASC").
		Offset((page - 1) * limit).
		Limit(limit).
		Find(&memberships).Error; err != nil {
		c.JSON(http.StatusInternalServerError, initiallizers.ErrorResponse{Success: false, Error: "Failed to fetch tenants"})
		return
	}

	tenants := make([]modeltypes.UserTenantResponse, 0, len(memberships))
	for _, membership := range memberships {
		tenant := membership.Tenant
		if tenant.ID == 0 {
			continue
		}
		tenants = append(tenants, modeltypes.UserTenantResponse{
			ID:       tenant.ID,
			Name:     tenant.Name,
			Slug:     tenant.Slug,
			Currency: tenant.Currency,
			Timezone: tenant.Timezone,
			Status:   modeltypes.TenantStatus(tenant.Status),
			Role:     modeltypes.MemberRole(membership.Role),
		})
	}

	c.JSON(http.StatusOK, AllTenantsResponse{
		Success: true,
		Message: "Tenants fetched successfully.",
		Data:    tenants,
		Meta:    modeltypes.PaginationMeta{Page: page, Limit: limit, Total: total},
	})
}
