package tenants

import (
	"errors"
	"net/http"

	"github/johnelipse/orderflow/initiallizers"
	modeltypes "github/johnelipse/orderflow/modelTypes"
	"github/johnelipse/orderflow/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type TenantDetailResponse struct {
	Success bool                          `json:"success" example:"true"`
	Data    modeltypes.UserTenantResponse `json:"data"`
	Message string                        `json:"message" example:"Tenant fetched successfully."`
}

// GetTenant godoc
// @Summary Get a tenant
// @Description Returns a tenant only when the authenticated user is an active member.
// @Tags Tenants
// @Produce json
// @Security CookieAuth
// @Param tenantID path int true "Tenant ID"
// @Success 200 {object} TenantDetailResponse
// @Failure 400 {object} initiallizers.ErrorResponse
// @Failure 401 {object} initiallizers.ErrorResponse
// @Failure 404 {object} initiallizers.ErrorResponse
// @Failure 500 {object} initiallizers.ErrorResponse
// @Router /tenants/{tenantID} [get]
func GetTenant(c *gin.Context) {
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

	membership, err := findMembership(user.ID, tenantID)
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
			Error:   "Failed to fetch tenant",
		})
		return
	}

	if membership.Status != models.MemberActive {
		c.JSON(http.StatusNotFound, initiallizers.ErrorResponse{
			Success: false,
			Error:   "Tenant not found",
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

	c.JSON(http.StatusOK, initiallizers.SuccessResponse{
		Success: true,
		Message: "Tenant fetched successfully.",
		Data: modeltypes.UserTenantResponse{
			ID:       tenant.ID,
			Name:     tenant.Name,
			Slug:     tenant.Slug,
			Currency: tenant.Currency,
			Timezone: tenant.Timezone,
			Status:   modeltypes.TenantStatus(tenant.Status),
			Role:     modeltypes.MemberRole(membership.Role),
		},
	})
}
