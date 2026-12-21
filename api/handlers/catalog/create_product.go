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

type CreateProductResponse struct {
	Success bool                       `json:"success" example:"true"`
	Data    modeltypes.ProductResponse `json:"data"`
	Message string                     `json:"message" example:"Product created successfully."`
}

// CreateProduct godoc
// @Summary Create a tenant product
// @Description Creates a product. Prices are integer minor units in the tenant currency.
// @Description The authenticated user must be an active owner, admin or manager.
// @Tags Products
// @Accept json
// @Produce json
// @Security CookieAuth
// @Param tenantID path int true "Tenant ID"
// @Param request body modeltypes.CreateProductRequest true "Product details"
// @Success 201 {object} CreateProductResponse
// @Failure 400 {object} initiallizers.ErrorResponse
// @Failure 401 {object} initiallizers.ErrorResponse
// @Failure 403 {object} initiallizers.ErrorResponse
// @Failure 404 {object} initiallizers.ErrorResponse
// @Failure 409 {object} initiallizers.ErrorResponse
// @Failure 500 {object} initiallizers.ErrorResponse
// @Router /tenants/{tenantID}/products [post]
func CreateProduct(c *gin.Context) {
	user, tenantID, _, ok := requireCatalogWriter(c)
	if !ok {
		return
	}

	var req modeltypes.CreateProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, "Invalid input: "+err.Error())
		return
	}

	name := normalizeName(req.Name)
	if len(name) < 2 || len(name) > 200 {
		respondError(c, http.StatusBadRequest, "Product name must be between 2 and 200 characters")
		return
	}

	sku := normalizeSKU(req.SKU)
	if err := validateSKU(sku); err != nil {
		respondError(c, http.StatusBadRequest, err.Error())
		return
	}

	categoryID, err := validateProductCategory(tenantID, req.CategoryID)
	if err != nil {
		if errors.Is(err, errCategoryNotFound) {
			respondError(c, http.StatusBadRequest, "Category not found")
			return
		}
		respondError(c, http.StatusInternalServerError, "Failed to validate category")
		return
	}

	exists, err := productSKUExists(tenantID, sku, 0)
	if err != nil {
		respondError(c, http.StatusInternalServerError, "Failed to check SKU")
		return
	}
	if exists {
		respondError(c, http.StatusConflict, "A product with this SKU already exists")
		return
	}

	trackInventory := true
	if req.TrackInventory != nil {
		trackInventory = *req.TrackInventory
	}
	lowStockThreshold := int64(5)
	if req.LowStockThreshold != nil {
		lowStockThreshold = *req.LowStockThreshold
	}

	product := models.Product{
		TenantID:          tenantID,
		CategoryID:        categoryID,
		Name:              name,
		Description:       normalizeOptionalText(req.Description),
		SKU:               sku,
		PriceMinor:        req.PriceMinor,
		CostPriceMinor:    req.CostPriceMinor,
		TrackInventory:    trackInventory,
		LowStockThreshold: lowStockThreshold,
		Status:            models.ProductActive,
	}
	if err := initiallizers.DB.Create(&product).Error; err != nil {
		if isUniqueViolation(err) {
			respondError(c, http.StatusConflict, "A product with this SKU already exists")
			return
		}
		respondError(c, http.StatusInternalServerError, "Failed to create product")
		return
	}

	audit.LogFromContext(c, initiallizers.DB, tenantID, user.ID, "product.created", "product", &product.ID, map[string]any{
		"name": product.Name,
		"sku":  product.SKU,
	})

	c.JSON(http.StatusCreated, initiallizers.SuccessResponse{
		Success: true,
		Message: "Product created successfully.",
		Data:    toProductResponse(product),
	})
}
