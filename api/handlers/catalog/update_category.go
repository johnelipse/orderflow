package catalog

import (
	"errors"
	"net/http"

	"github/johnelipse/orderflow/handlers/tenants"
	"github/johnelipse/orderflow/initiallizers"
	modeltypes "github/johnelipse/orderflow/modelTypes"
	"github/johnelipse/orderflow/models"
	"github/johnelipse/orderflow/services/audit"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// UpdateCategory godoc
// @Summary Update a tenant category
// @Description Updates a category. Send parent_id 0 to make it a root category.
// @Description The authenticated user must be an active owner, admin or manager.
// @Tags Categories
// @Accept json
// @Produce json
// @Security CookieAuth
// @Param tenantID path int true "Tenant ID"
// @Param categoryID path int true "Category ID"
// @Param request body modeltypes.UpdateCategoryRequest true "Category fields to update"
// @Success 200 {object} CategoryResponse
// @Failure 400 {object} initiallizers.ErrorResponse
// @Failure 401 {object} initiallizers.ErrorResponse
// @Failure 403 {object} initiallizers.ErrorResponse
// @Failure 404 {object} initiallizers.ErrorResponse
// @Failure 409 {object} initiallizers.ErrorResponse
// @Failure 500 {object} initiallizers.ErrorResponse
// @Router /tenants/{tenantID}/categories/{categoryID} [patch]
func UpdateCategory(c *gin.Context) {
	user, tenantID, _, ok := requireCatalogWriter(c)
	if !ok {
		return
	}

	categoryID, valid := tenants.ParseResourceID(c.Param("categoryID"))
	if !valid {
		respondError(c, http.StatusBadRequest, "Invalid category ID")
		return
	}

	var category models.Category
	if err := initiallizers.DB.
		Where("id = ? AND tenant_id = ?", categoryID, tenantID).
		First(&category).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			respondError(c, http.StatusNotFound, "Category not found")
			return
		}
		respondError(c, http.StatusInternalServerError, "Failed to fetch category")
		return
	}

	var req modeltypes.UpdateCategoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, "Invalid input: "+err.Error())
		return
	}

	updates := map[string]interface{}{}

	if req.Name != nil {
		name := normalizeName(*req.Name)
		if len(name) < 2 || len(name) > 100 {
			respondError(c, http.StatusBadRequest, "Category name must be between 2 and 100 characters")
			return
		}
		exists, err := categoryNameExists(tenantID, name, categoryID)
		if err != nil {
			respondError(c, http.StatusInternalServerError, "Failed to check category name")
			return
		}
		if exists {
			respondError(c, http.StatusConflict, "A category with this name already exists")
			return
		}
		updates["name"] = name
	}

	if req.Description != nil {
		updates["description"] = nullableStringValue(req.Description)
	}

	if req.ParentID != nil {
		parentID, err := validateCategoryParent(tenantID, req.ParentID, categoryID)
		if err != nil {
			if errors.Is(err, errCategoryParentMissing) {
				respondError(c, http.StatusBadRequest, "Parent category not found")
				return
			}
			if errors.Is(err, errCategoryCycle) {
				respondError(c, http.StatusBadRequest, "Category hierarchy cannot contain a cycle")
				return
			}
			respondError(c, http.StatusInternalServerError, "Failed to validate parent category")
			return
		}
		if parentID == nil {
			updates["parent_id"] = nil
		} else {
			updates["parent_id"] = *parentID
		}
	}

	if len(updates) == 0 {
		respondError(c, http.StatusBadRequest, "No fields provided for updating")
		return
	}

	if err := initiallizers.DB.Model(&category).Updates(updates).Error; err != nil {
		if isUniqueViolation(err) {
			respondError(c, http.StatusConflict, "A category with this name already exists")
			return
		}
		respondError(c, http.StatusInternalServerError, "Failed to update category")
		return
	}

	if err := initiallizers.DB.
		Where("id = ? AND tenant_id = ?", categoryID, tenantID).
		First(&category).Error; err != nil {
		respondError(c, http.StatusInternalServerError, "Failed to reload category")
		return
	}

	audit.LogFromContext(c, initiallizers.DB, tenantID, user.ID, "category.updated", "category", &category.ID, map[string]any{
		"name":           category.Name,
		"updated_fields": keysOfMap(updates),
	})

	c.JSON(http.StatusOK, initiallizers.SuccessResponse{
		Success: true,
		Message: "Category updated successfully.",
		Data:    toCategoryResponse(category),
	})
}
