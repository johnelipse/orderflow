package catalog

import (
	"errors"
	"net/http"

	"github/johnelipse/orderflow/handlers/tenants"
	"github/johnelipse/orderflow/initiallizers"
	modeltypes "github/johnelipse/orderflow/modelTypes"
	"github/johnelipse/orderflow/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type ProductDetailResponse struct {
	Success bool                       `json:"success" example:"true"`
	Data    modeltypes.ProductResponse `json:"data"`
	Message string                     `json:"message" example:"Product fetched successfully."`
}

// GetProduct godoc
// @Summary Get a tenant product
// @Description Returns a product only when it belongs to the tenant and the user is an active member.
// @Tags Products
// @Produce json
// @Security CookieAuth
// @Param tenantID path int true "Tenant ID"
// @Param productID path int true "Product ID"
// @Success 200 {object} ProductDetailResponse
// @Failure 400 {object} initiallizers.ErrorResponse
// @Failure 401 {object} initiallizers.ErrorResponse
// @Failure 404 {object} initiallizers.ErrorResponse
// @Failure 500 {object} initiallizers.ErrorResponse
// @Router /tenants/{tenantID}/products/{productID} [get]
func GetProduct(c *gin.Context) {
	_, tenantID, _, ok := requireMembership(c)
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

	c.JSON(http.StatusOK, initiallizers.SuccessResponse{
		Success: true,
		Message: "Product fetched successfully.",
		Data:    toProductResponse(product),
	})
}
