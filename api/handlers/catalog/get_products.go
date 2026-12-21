package catalog

import (
	"net/http"
	"strconv"
	"strings"

	"github/johnelipse/orderflow/initiallizers"
	modeltypes "github/johnelipse/orderflow/modelTypes"
	"github/johnelipse/orderflow/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type ProductsResponse struct {
	Success bool                         `json:"success" example:"true"`
	Data    []modeltypes.ProductResponse `json:"data"`
	Meta    modeltypes.PaginationMeta    `json:"meta"`
	Message string                       `json:"message" example:"Products fetched successfully."`
}

// GetProducts godoc
// @Summary List and search tenant products
// @Description Returns products for a tenant. Archived products are excluded unless status=archived is requested.
// @Description The authenticated user must be an active member.
// @Tags Products
// @Produce json
// @Security CookieAuth
// @Param tenantID path int true "Tenant ID"
// @Param page query int false "Page number (default 1)"
// @Param limit query int false "Page size (default 20, max 100)"
// @Param search query string false "Search by name or SKU"
// @Param status query string false "Filter by status (active, draft, archived)"
// @Param category_id query int false "Filter by category ID"
// @Param sort query string false "Sort by name, created_at or price_minor (default created_at)"
// @Param direction query string false "Sort direction asc or desc (default desc)"
// @Success 200 {object} ProductsResponse
// @Failure 400 {object} initiallizers.ErrorResponse
// @Failure 401 {object} initiallizers.ErrorResponse
// @Failure 404 {object} initiallizers.ErrorResponse
// @Failure 500 {object} initiallizers.ErrorResponse
// @Router /tenants/{tenantID}/products [get]
func GetProducts(c *gin.Context) {
	_, tenantID, _, ok := requireMembership(c)
	if !ok {
		return
	}

	page := 1
	if raw := strings.TrimSpace(c.Query("page")); raw != "" {
		value, err := strconv.Atoi(raw)
		if err != nil || value < 1 {
			respondError(c, http.StatusBadRequest, "Invalid page")
			return
		}
		page = value
	}

	limit := 20
	if raw := strings.TrimSpace(c.Query("limit")); raw != "" {
		value, err := strconv.Atoi(raw)
		if err != nil || value < 1 {
			respondError(c, http.StatusBadRequest, "Invalid limit")
			return
		}
		if value > 100 {
			value = 100
		}
		limit = value
	}

	sortField := strings.ToLower(strings.TrimSpace(c.DefaultQuery("sort", "created_at")))
	switch sortField {
	case "name", "created_at", "price_minor":
	default:
		respondError(c, http.StatusBadRequest, "Invalid sort field")
		return
	}

	direction := strings.ToLower(strings.TrimSpace(c.DefaultQuery("direction", "desc")))
	if direction != "asc" && direction != "desc" {
		respondError(c, http.StatusBadRequest, "Invalid sort direction")
		return
	}

	status := strings.ToLower(strings.TrimSpace(c.Query("status")))
	if status != "" && status != "active" && status != "draft" && status != "archived" {
		respondError(c, http.StatusBadRequest, "Invalid status filter")
		return
	}

	var categoryID *uint
	if raw := strings.TrimSpace(c.Query("category_id")); raw != "" {
		value, err := strconv.ParseUint(raw, 10, 64)
		if err != nil {
			respondError(c, http.StatusBadRequest, "Invalid category ID")
			return
		}
		parsed := uint(value)
		categoryID = &parsed
	}

	search := strings.TrimSpace(c.Query("search"))

	applyFilters := func(q *gorm.DB) *gorm.DB {
		q = q.Where("tenant_id = ?", tenantID)
		if status != "" {
			q = q.Where("status = ?", status)
		} else {
			q = q.Where("status <> ?", models.ProductArchived)
		}
		if categoryID != nil {
			q = q.Where("category_id = ?", *categoryID)
		}
		if search != "" {
			like := "%" + search + "%"
			q = q.Where("name ILIKE ? OR sku ILIKE ?", like, like)
		}
		return q
	}

	var total int64
	if err := applyFilters(initiallizers.DB.Model(&models.Product{})).
		Count(&total).Error; err != nil {
		respondError(c, http.StatusInternalServerError, "Failed to count products")
		return
	}

	var products []models.Product
	if err := applyFilters(initiallizers.DB.Model(&models.Product{})).
		Order(sortField + " " + direction).
		Offset((page - 1) * limit).
		Limit(limit).
		Find(&products).Error; err != nil {
		respondError(c, http.StatusInternalServerError, "Failed to fetch products")
		return
	}

	data := make([]modeltypes.ProductResponse, 0, len(products))
	for _, product := range products {
		data = append(data, toProductResponse(product))
	}

	c.JSON(http.StatusOK, ProductsResponse{
		Success: true,
		Message: "Products fetched successfully.",
		Data:    data,
		Meta:    modeltypes.PaginationMeta{Page: page, Limit: limit, Total: total},
	})
}
