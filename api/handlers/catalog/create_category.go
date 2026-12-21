package catalog

import (
	"errors"
	"net/http"

	"github/johnelipse/orderflow/initiallizers"
	modeltypes "github/johnelipse/orderflow/modelTypes"
	"github/johnelipse/orderflow/models"
	"github/johnelipse/orderflow/services/audit"

	"github.com/gin-gonic/gin"
)

type CategoryResponse struct {
	Success bool                        `json:"success" example:"true"`
	Data    modeltypes.CategoryResponse `json:"data"`
	Message string                      `json:"message" example:"Category created successfully."`
}

// CreateCategory godoc
// @Summary Create a tenant category
// @Description Creates a category. The authenticated user must be an active owner, admin or manager.
// @Tags Categories
// @Accept json
// @Produce json
// @Security CookieAuth
// @Param tenantID path int true "Tenant ID"
// @Param request body modeltypes.CreateCategoryRequest true "Category details"
// @Success 201 {object} CategoryResponse
// @Failure 400 {object} initiallizers.ErrorResponse
// @Failure 401 {object} initiallizers.ErrorResponse
// @Failure 403 {object} initiallizers.ErrorResponse
// @Failure 404 {object} initiallizers.ErrorResponse
// @Failure 409 {object} initiallizers.ErrorResponse
// @Failure 500 {object} initiallizers.ErrorResponse
// @Router /tenants/{tenantID}/categories [post]
func CreateCategory(c *gin.Context) {
	user, tenantID, _, ok := requireCatalogWriter(c)
	if !ok {
		return
	}

	var req modeltypes.CreateCategoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, "Invalid input: "+err.Error())
		return
	}

	name := normalizeName(req.Name)
	if len(name) < 2 || len(name) > 100 {
		respondError(c, http.StatusBadRequest, "Category name must be between 2 and 100 characters")
		return
	}

	parentID, err := validateCategoryParent(tenantID, req.ParentID, 0)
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

	exists, err := categoryNameExists(tenantID, name, 0)
	if err != nil {
		respondError(c, http.StatusInternalServerError, "Failed to check category name")
		return
	}
	if exists {
		respondError(c, http.StatusConflict, "A category with this name already exists")
		return
	}

	category := models.Category{
		TenantID:    tenantID,
		Name:        name,
		Description: normalizeOptionalText(req.Description),
		ParentID:    parentID,
	}
	if err := initiallizers.DB.Create(&category).Error; err != nil {
		if isUniqueViolation(err) {
			respondError(c, http.StatusConflict, "A category with this name already exists")
			return
		}
		respondError(c, http.StatusInternalServerError, "Failed to create category")
		return
	}

	audit.LogFromContext(c, initiallizers.DB, tenantID, user.ID, "category.created", "category", &category.ID, map[string]any{
		"name": category.Name,
	})

	c.JSON(http.StatusCreated, initiallizers.SuccessResponse{
		Success: true,
		Message: "Category created successfully.",
		Data:    toCategoryResponse(category),
	})
}
