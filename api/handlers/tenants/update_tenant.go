package tenants

import (
	"errors"
	"log"
	"net/http"
	"strings"

	"github/johnelipse/orderflow/initiallizers"
	modeltypes "github/johnelipse/orderflow/modelTypes"
	"github/johnelipse/orderflow/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type UpdateTenantResponse struct {
	Success bool                            `json:"success" example:"true"`
	Data    modeltypes.UpdateTenantResponse `json:"data"`
	Message string                          `json:"message" example:"Tenant updated successfully."`
}

// UpdateTenant godoc
// @Summary Update a tenant
// @Description Updates a tenant. The authenticated user must be an active owner or admin.
// @Tags Tenants
// @Accept json
// @Produce json
// @Security CookieAuth
// @Param tenantID path int true "Tenant ID"
// @Param request body modeltypes.UpdateTenantRequest true "Tenant fields to update"
// @Success 200 {object} UpdateTenantResponse
// @Failure 400 {object} initiallizers.ErrorResponse
// @Failure 401 {object} initiallizers.ErrorResponse
// @Failure 403 {object} initiallizers.ErrorResponse
// @Failure 404 {object} initiallizers.ErrorResponse
// @Failure 409 {object} initiallizers.ErrorResponse
// @Failure 500 {object} initiallizers.ErrorResponse
// @Router /tenants/{tenantID} [patch]
func UpdateTenant(c *gin.Context) {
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
			Error:   "Failed to check tenant access",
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

	if !canManageTenant(membership.Role) {
		c.JSON(http.StatusForbidden, initiallizers.ErrorResponse{
			Success: false,
			Error:   "You do not have permission to update this tenant",
		})
		return
	}

	var req modeltypes.UpdateTenantRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, initiallizers.ErrorResponse{
			Success: false,
			Error:   "Invalid input: " + err.Error(),
		})
		return
	}

	updates := map[string]interface{}{}

	if req.Name != nil {
		newName := strings.TrimSpace(*req.Name)
		if len(newName) < 2 || len(newName) > 100 {
			c.JSON(http.StatusBadRequest, initiallizers.ErrorResponse{
				Success: false,
				Error:   "Tenant name must be between 2 and 100 characters",
			})
			return
		}

		newSlug := GenerateSlug(newName)
		if newSlug == "" || len(newSlug) > 100 {
			c.JSON(http.StatusBadRequest, initiallizers.ErrorResponse{
				Success: false,
				Error:   "Invalid tenant slug",
			})
			return
		}

		var existing int64
		if err := initiallizers.DB.Model(&models.Tenant{}).
			Where("slug = ? AND id <> ?", newSlug, tenantID).
			Count(&existing).Error; err != nil {
			c.JSON(http.StatusInternalServerError, initiallizers.ErrorResponse{
				Success: false,
				Error:   "Failed to validate tenant slug",
			})
			return
		}
		if existing > 0 {
			c.JSON(http.StatusConflict, initiallizers.ErrorResponse{
				Success: false,
				Error:   "A tenant with this slug already exists",
			})
			return
		}

		updates["name"] = newName
		updates["slug"] = newSlug
	}

	if req.Currency != nil {
		currency, err := normalizeCurrency(*req.Currency)
		if err != nil {
			c.JSON(http.StatusBadRequest, initiallizers.ErrorResponse{
				Success: false,
				Error:   err.Error(),
			})
			return
		}
		updates["currency"] = currency
	}

	if req.Timezone != nil {
		timezone, err := normalizeTimezone(*req.Timezone)
		if err != nil {
			c.JSON(http.StatusBadRequest, initiallizers.ErrorResponse{
				Success: false,
				Error:   err.Error(),
			})
			return
		}
		updates["timezone"] = timezone
	}

	if len(updates) == 0 {
		c.JSON(http.StatusBadRequest, initiallizers.ErrorResponse{
			Success: false,
			Error:   "No fields provided for updating",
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
			Error:   "Failed to retrieve tenant",
		})
		return
	}

	if err := initiallizers.DB.Model(&tenant).Updates(updates).Error; err != nil {
		if isUniqueViolation(err) {
			c.JSON(http.StatusConflict, initiallizers.ErrorResponse{
				Success: false,
				Error:   "A tenant with this slug already exists",
			})
			return
		}
		log.Println("Tenant update error:", err)
		c.JSON(http.StatusInternalServerError, initiallizers.ErrorResponse{
			Success: false,
			Error:   "Failed to update tenant",
		})
		return
	}

	if err := initiallizers.DB.First(&tenant, tenantID).Error; err != nil {
		c.JSON(http.StatusInternalServerError, initiallizers.ErrorResponse{
			Success: false,
			Error:   "Failed to reload tenant",
		})
		return
	}

	c.JSON(http.StatusOK, initiallizers.SuccessResponse{
		Success: true,
		Message: "Tenant updated successfully.",
		Data: modeltypes.UpdateTenantResponse{
			TenantID: tenant.ID,
			Name:     tenant.Name,
			Slug:     tenant.Slug,
			Currency: tenant.Currency,
			Timezone: tenant.Timezone,
			Status:   modeltypes.TenantStatus(tenant.Status),
		},
	})
}
