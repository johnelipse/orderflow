package catalog

import (
	"net/http"
	"strconv"
	"strings"

	"github/johnelipse/orderflow/initiallizers"
	modeltypes "github/johnelipse/orderflow/modelTypes"
	"github/johnelipse/orderflow/models"

	"github.com/gin-gonic/gin"
)

type CategoriesResponse struct {
	Success bool                          `json:"success" example:"true"`
	Data    []modeltypes.CategoryResponse `json:"data"`
	Meta    modeltypes.PaginationMeta     `json:"meta"`
	Message string                        `json:"message" example:"Categories fetched successfully."`
}

// GetCategories godoc
// @Summary List tenant categories
// @Description Returns the categories of a tenant. The authenticated user must be an active member.
// @Tags Categories
// @Produce json
// @Security CookieAuth
// @Param tenantID path int true "Tenant ID"
// @Param page query int false "Page number (default 1)"
// @Param limit query int false "Page size (default 20, max 100)"
// @Success 200 {object} CategoriesResponse
// @Failure 400 {object} initiallizers.ErrorResponse
// @Failure 401 {object} initiallizers.ErrorResponse
// @Failure 404 {object} initiallizers.ErrorResponse
// @Failure 500 {object} initiallizers.ErrorResponse
// @Router /tenants/{tenantID}/categories [get]
func GetCategories(c *gin.Context) {
	_, tenantID, _, ok := requireMembership(c)
	if !ok {
		return
	}

	page := 1
	if raw := strings.TrimSpace(c.Query("page")); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil || v < 1 {
			respondError(c, http.StatusBadRequest, "Invalid page")
			return
		}
		page = v
	}
	limit := 20
	if raw := strings.TrimSpace(c.Query("limit")); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil || v < 1 {
			respondError(c, http.StatusBadRequest, "Invalid limit")
			return
		}
		if v > 100 {
			v = 100
		}
		limit = v
	}

	base := initiallizers.DB.Model(&models.Category{}).Where("tenant_id = ?", tenantID)
	var total int64
	if err := base.Count(&total).Error; err != nil {
		respondError(c, http.StatusInternalServerError, "Failed to fetch categories")
		return
	}

	var categories []models.Category
	if err := initiallizers.DB.
		Where("tenant_id = ?", tenantID).
		Order("name ASC").
		Offset((page - 1) * limit).
		Limit(limit).
		Find(&categories).Error; err != nil {
		respondError(c, http.StatusInternalServerError, "Failed to fetch categories")
		return
	}

	data := make([]modeltypes.CategoryResponse, 0, len(categories))
	for _, category := range categories {
		data = append(data, toCategoryResponse(category))
	}

	c.JSON(http.StatusOK, CategoriesResponse{
		Success: true,
		Message: "Categories fetched successfully.",
		Data:    data,
		Meta:    modeltypes.PaginationMeta{Page: page, Limit: limit, Total: total},
	})
}
