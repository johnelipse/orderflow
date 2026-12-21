package catalog

import (
	"errors"
	"net/http"

	"github/johnelipse/orderflow/handlers/tenants"
	"github/johnelipse/orderflow/initiallizers"
	"github/johnelipse/orderflow/models"
	"github/johnelipse/orderflow/services/audit"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// ArchiveProduct godoc
// @Summary Archive a tenant product
// @Description Archives a product instead of deleting it. This is idempotent.
// @Description The authenticated user must be an active owner, admin or manager.
// @Tags Products
// @Produce json
// @Security CookieAuth
// @Param tenantID path int true "Tenant ID"
// @Param productID path int true "Product ID"
// @Success 200 {object} ProductDetailResponse
// @Failure 400 {object} initiallizers.ErrorResponse
// @Failure 401 {object} initiallizers.ErrorResponse
// @Failure 403 {object} initiallizers.ErrorResponse
// @Failure 404 {object} initiallizers.ErrorResponse
// @Failure 500 {object} initiallizers.ErrorResponse
// @Router /tenants/{tenantID}/products/{productID} [delete]
func ArchiveProduct(c *gin.Context) {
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

	if product.Status != models.ProductArchived {
		if err := initiallizers.DB.Model(&product).Update("status", models.ProductArchived).Error; err != nil {
			respondError(c, http.StatusInternalServerError, "Failed to archive product")
			return
		}
	}

	if err := initiallizers.DB.
		Where("id = ? AND tenant_id = ?", productID, tenantID).
		First(&product).Error; err != nil {
		respondError(c, http.StatusInternalServerError, "Failed to reload product")
		return
	}

	audit.LogFromContext(c, initiallizers.DB, tenantID, user.ID, "product.archived", "product", &product.ID, map[string]any{
		"name": product.Name,
		"sku":  product.SKU,
	})

	c.JSON(http.StatusOK, initiallizers.SuccessResponse{
		Success: true,
		Message: "Product archived successfully.",
		Data:    toProductResponse(product),
	})
}
