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

type UpdateProductResponse struct {
	Success bool                       `json:"success" example:"true"`
	Data    modeltypes.ProductResponse `json:"data"`
	Message string                     `json:"message" example:"Product updated successfully."`
}

// UpdateProduct godoc
// @Summary Update a tenant product
// @Description Updates a product. Send category_id 0 to remove the category. Set status active to restore an archived product.
// @Description The authenticated user must be an active owner, admin or manager.
// @Tags Products
// @Accept json
// @Produce json
// @Security CookieAuth
// @Param tenantID path int true "Tenant ID"
// @Param productID path int true "Product ID"
// @Param request body modeltypes.UpdateProductRequest true "Product fields to update"
// @Success 200 {object} UpdateProductResponse
// @Failure 400 {object} initiallizers.ErrorResponse
// @Failure 401 {object} initiallizers.ErrorResponse
// @Failure 403 {object} initiallizers.ErrorResponse
// @Failure 404 {object} initiallizers.ErrorResponse
// @Failure 409 {object} initiallizers.ErrorResponse
// @Failure 500 {object} initiallizers.ErrorResponse
// @Router /tenants/{tenantID}/products/{productID} [patch]
func UpdateProduct(c *gin.Context) {
	user, tenantID, _, ok := requireCatalogWriter(c)
	if !ok {
		return
	}

	productID, valid := tenants.ParseResourceID(c.Param("productID"))
	if !valid {
		respondError(c, http.StatusBadRequest, "Invalid product ID")
		return
	}

	var product models.Product
	if err := initiallizers.DB.
		Where("id = ? AND tenant_id = ?", productID, tenantID).
		First(&product).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			respondError(c, http.StatusNotFound, "Product not found")
			return
		}
		respondError(c, http.StatusInternalServerError, "Failed to fetch product")
		return
	}

	var req modeltypes.UpdateProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, "Invalid input: "+err.Error())
		return
	}

	updates := map[string]interface{}{}

	if req.Name != nil {
		name := normalizeName(*req.Name)
		if len(name) < 2 || len(name) > 200 {
			respondError(c, http.StatusBadRequest, "Product name must be between 2 and 200 characters")
			return
		}
		updates["name"] = name
	}

	if req.SKU != nil {
		sku := normalizeSKU(*req.SKU)
		if err := validateSKU(sku); err != nil {
			respondError(c, http.StatusBadRequest, err.Error())
			return
		}
		exists, err := productSKUExists(tenantID, sku, productID)
		if err != nil {
			respondError(c, http.StatusInternalServerError, "Failed to check SKU")
			return
		}
		if exists {
			respondError(c, http.StatusConflict, "A product with this SKU already exists")
			return
		}
		updates["sku"] = sku
	}

	if req.CategoryID != nil {
		if *req.CategoryID == 0 {
			updates["category_id"] = nil
		} else {
			categoryID, err := validateProductCategory(tenantID, req.CategoryID)
			if err != nil {
				if errors.Is(err, errCategoryNotFound) {
					respondError(c, http.StatusBadRequest, "Category not found")
					return
				}
				respondError(c, http.StatusInternalServerError, "Failed to validate category")
				return
			}
			updates["category_id"] = *categoryID
		}
	}

	if req.Description != nil {
		updates["description"] = nullableStringValue(req.Description)
	}
	if req.PriceMinor != nil {
		updates["price_minor"] = *req.PriceMinor
	}
	if req.CostPriceMinor != nil {
		updates["cost_price_minor"] = *req.CostPriceMinor
	}
	if req.TrackInventory != nil {
		updates["track_inventory"] = *req.TrackInventory
	}
	if req.LowStockThreshold != nil {
		updates["low_stock_threshold"] = *req.LowStockThreshold
	}
	if req.Status != nil {
		updates["status"] = models.ProductStatus(*req.Status)
	}

	if len(updates) == 0 {
		respondError(c, http.StatusBadRequest, "No fields provided for updating")
		return
	}

	if err := initiallizers.DB.Model(&product).Updates(updates).Error; err != nil {
		if isUniqueViolation(err) {
			respondError(c, http.StatusConflict, "A product with this SKU already exists")
			return
		}
		respondError(c, http.StatusInternalServerError, "Failed to update product")
		return
	}

	if err := initiallizers.DB.
		Where("id = ? AND tenant_id = ?", productID, tenantID).
		First(&product).Error; err != nil {
		respondError(c, http.StatusInternalServerError, "Failed to reload product")
		return
	}

	audit.LogFromContext(c, initiallizers.DB, tenantID, user.ID, "product.updated", "product", &product.ID, map[string]any{
		"updated_fields": keysOfMap(updates),
	})

	c.JSON(http.StatusOK, initiallizers.SuccessResponse{
		Success: true,
		Message: "Product updated successfully.",
		Data:    toProductResponse(product),
	})
}

func keysOfMap(m map[string]interface{}) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	return keys
}
