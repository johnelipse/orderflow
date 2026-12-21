package handlers

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github/johnelipse/orderflow/handlers/tenants"
	"github/johnelipse/orderflow/initiallizers"
	modeltypes "github/johnelipse/orderflow/modelTypes"
	"github/johnelipse/orderflow/models"
	"github/johnelipse/orderflow/services/audit"
	"github/johnelipse/orderflow/services/notifications"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// InventoryItemResponse is the response DTO for inventory items.
type InventoryItemResponse struct {
	ProductID   uint   `json:"product_id"`
	ProductName string `json:"product_name"`
	SKU         string `json:"sku"`
	Quantity    int64  `json:"quantity"`
	Reserved    int64  `json:"reserved"`
	ReorderLvl  int64  `json:"reorder_level"`
	LowStock    bool   `json:"low_stock"`
}

type InventoryListResponse struct {
	Success bool                      `json:"success"`
	Data    []InventoryItemResponse   `json:"data"`
	Meta    modeltypes.PaginationMeta `json:"meta"`
	Message string                    `json:"message"`
}

// AdjustStockRequest is the request body for adjusting stock.
type AdjustStockRequest struct {
	ProductID uint    `json:"product_id" binding:"required"`
	Delta     int64   `json:"delta" binding:"required"`
	Reason    *string `json:"reason"`
}

// InventoryList godoc
// @Summary List tenant inventory
// @Description Returns inventory levels for products in a tenant.
// @Tags Inventory
// @Produce json
// @Security CookieAuth
// @Param tenantID path int true "Tenant ID"
// @Param page query int false "Page number (default 1)"
// @Param limit query int false "Page size (default 20, max 100)"
// @Success 200 {object} InventoryListResponse
// @Router /tenants/{tenantID}/inventory [get]
func InventoryList(c *gin.Context) {
	user, ok := tenants.CurrentUser(c)
	if !ok {
		respondError(c, http.StatusUnauthorized, "Unauthorized")
		return
	}
	tenantID, valid := tenants.ParseResourceID(c.Param("tenantID"))
	if !valid {
		respondError(c, http.StatusBadRequest, "Invalid tenant ID")
		return
	}
	membership, err := tenants.FindActiveTenantMembership(user.ID, tenantID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			respondError(c, http.StatusNotFound, "Tenant not found")
		} else {
			respondError(c, http.StatusInternalServerError, "Failed to check tenant access")
		}
		return
	}
	if membership.Role != models.RoleOwner && membership.Role != models.RoleAdmin && membership.Role != models.RoleManager {
		respondError(c, http.StatusForbidden, "You do not have permission to view inventory")
		return
	}

	page, limit, ok := ParsePagination(c, 20, 100)
	if !ok {
		respondError(c, http.StatusBadRequest, "Invalid pagination parameters")
		return
	}

	base := initiallizers.DB.Model(&models.Product{}).Where("tenant_id = ? AND track_inventory = ?", tenantID, true)
	var total int64
	if err := base.Count(&total).Error; err != nil {
		respondError(c, http.StatusInternalServerError, "Failed to fetch inventory")
		return
	}

	var products []models.Product
	if err := initiallizers.DB.
		Where("tenant_id = ? AND track_inventory = ?", tenantID, true).
		Order("name ASC").
		Offset((page - 1) * limit).
		Limit(limit).
		Find(&products).Error; err != nil {
		respondError(c, http.StatusInternalServerError, "Failed to fetch inventory")
		return
	}

	data := make([]InventoryItemResponse, 0, len(products))
	for _, p := range products {
		lowStock := p.LowStockThreshold > 0 && (p.Quantity-p.Reserved) <= p.LowStockThreshold
		data = append(data, InventoryItemResponse{
			ProductID:   p.ID,
			ProductName: p.Name,
			SKU:         p.SKU,
			Quantity:    p.Quantity,
			Reserved:    p.Reserved,
			ReorderLvl:  p.LowStockThreshold,
			LowStock:    lowStock,
		})
	}

	c.JSON(http.StatusOK, InventoryListResponse{
		Success: true,
		Message: "Inventory fetched successfully.",
		Data:    data,
		Meta:    PaginationMeta(page, limit, total),
	})
}

type LowStockItem struct {
	ProductID   uint   `json:"product_id"`
	ProductName string `json:"product_name"`
	SKU         string `json:"sku"`
	Quantity    int64  `json:"quantity"`
	Reserved    int64  `json:"reserved"`
	Threshold   int64  `json:"threshold"`
}

type LowStockResponse struct {
	Success bool                      `json:"success"`
	Data    []LowStockItem            `json:"data"`
	Meta    modeltypes.PaginationMeta `json:"meta"`
	Message string                    `json:"message"`
}

// LowStock godoc
// @Summary List low-stock products
// @Tags Inventory
// @Produce json
// @Security CookieAuth
// @Param tenantID path int true "Tenant ID"
// @Param page query int false "Page number (default 1)"
// @Param limit query int false "Page size (default 20, max 100)"
// @Success 200 {object} LowStockResponse
// @Router /tenants/{tenantID}/inventory/low-stock [get]
func LowStock(c *gin.Context) {
	user, ok := tenants.CurrentUser(c)
	if !ok {
		respondError(c, http.StatusUnauthorized, "Unauthorized")
		return
	}
	tenantID, valid := tenants.ParseResourceID(c.Param("tenantID"))
	if !valid {
		respondError(c, http.StatusBadRequest, "Invalid tenant ID")
		return
	}
	membership, err := tenants.FindActiveTenantMembership(user.ID, tenantID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			respondError(c, http.StatusNotFound, "Tenant not found")
		} else {
			respondError(c, http.StatusInternalServerError, "Failed to check tenant access")
		}
		return
	}
	if membership.Role != models.RoleOwner && membership.Role != models.RoleAdmin && membership.Role != models.RoleManager {
		respondError(c, http.StatusForbidden, "You do not have permission to view low-stock items")
		return
	}

	page, limit, ok := ParsePagination(c, 20, 100)
	if !ok {
		respondError(c, http.StatusBadRequest, "Invalid pagination parameters")
		return
	}

	base := initiallizers.DB.Model(&models.Product{}).
		Where("tenant_id = ? AND track_inventory = ? AND (quantity - reserved) <= low_stock_threshold", tenantID, true)
	var total int64
	if err := base.Count(&total).Error; err != nil {
		respondError(c, http.StatusInternalServerError, "Failed to fetch low-stock items")
		return
	}

	var products []models.Product
	if err := initiallizers.DB.
		Where("tenant_id = ? AND track_inventory = ? AND (quantity - reserved) <= low_stock_threshold", tenantID, true).
		Order("name ASC").
		Offset((page - 1) * limit).
		Limit(limit).
		Find(&products).Error; err != nil {
		respondError(c, http.StatusInternalServerError, "Failed to fetch low-stock items")
		return
	}

	data := make([]LowStockItem, 0, len(products))
	for _, p := range products {
		data = append(data, LowStockItem{
			ProductID:   p.ID,
			ProductName: p.Name,
			SKU:         p.SKU,
			Quantity:    p.Quantity,
			Reserved:    p.Reserved,
			Threshold:   p.LowStockThreshold,
		})
	}

	c.JSON(http.StatusOK, LowStockResponse{
		Success: true,
		Message: "Low-stock items fetched successfully.",
		Data:    data,
		Meta:    PaginationMeta(page, limit, total),
	})
}

// AdjustStock godoc
// @Summary Adjust stock level
// @Tags Inventory
// @Accept json
// @Produce json
// @Security CookieAuth
// @Param tenantID path int true "Tenant ID"
// @Param request body AdjustStockRequest true "Stock adjustment details"
// @Success 200 {object} initiallizers.SuccessResponse
// @Router /tenants/{tenantID}/inventory/adjustments [post]
func AdjustStock(c *gin.Context) {
	user, ok := tenants.CurrentUser(c)
	if !ok {
		respondError(c, http.StatusUnauthorized, "Unauthorized")
		return
	}
	tenantID, valid := tenants.ParseResourceID(c.Param("tenantID"))
	if !valid {
		respondError(c, http.StatusBadRequest, "Invalid tenant ID")
		return
	}
	membership, err := tenants.FindActiveTenantMembership(user.ID, tenantID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			respondError(c, http.StatusNotFound, "Tenant not found")
		} else {
			respondError(c, http.StatusInternalServerError, "Failed to check tenant access")
		}
		return
	}
	if membership.Role != models.RoleOwner && membership.Role != models.RoleAdmin {
		respondError(c, http.StatusForbidden, "Only owners and admins can adjust stock")
		return
	}

	var req AdjustStockRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, "Invalid input: "+err.Error())
		return
	}

	var product models.Product
	if err := initiallizers.DB.
		Where("id = ? AND tenant_id = ?", req.ProductID, tenantID).
		First(&product).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			respondError(c, http.StatusNotFound, "Product not found")
		} else {
			respondError(c, http.StatusInternalServerError, "Failed to fetch product")
		}
		return
	}

	previousQty := product.Quantity
	product.Quantity = product.Quantity + req.Delta
	if product.Quantity < 0 {
		product.Quantity = 0
	}
	actualDelta := product.Quantity - previousQty

	tx := initiallizers.DB.Begin()
	if err := tx.Save(&product).Error; err != nil {
		tx.Rollback()
		respondError(c, http.StatusInternalServerError, "Failed to update stock")
		return
	}

	productID := product.ID
	movement := models.StockMovement{
		TenantID:  tenantID,
		ProductID: &productID,
		Type:      models.MovementAdjustment,
		Quantity:  actualDelta,
		Reason:    req.Reason,
		CreatedBy: strconv.FormatUint(uint64(user.ID), 10),
	}
	if err := tx.Create(&movement).Error; err != nil {
		tx.Rollback()
		respondError(c, http.StatusInternalServerError, "Failed to record stock movement")
		return
	}
	if err := tx.Commit().Error; err != nil {
		respondError(c, http.StatusInternalServerError, "Failed to save stock adjustment")
		return
	}

	audit.LogFromContext(c, initiallizers.DB, tenantID, user.ID, "inventory.adjusted", "product", &product.ID, map[string]any{
		"product_name":   product.Name,
		"sku":            product.SKU,
		"delta":          actualDelta,
		"quantity_after": product.Quantity,
		"reason":         req.Reason,
	})

	lowStock := product.LowStockThreshold > 0 && product.Quantity-product.Reserved <= product.LowStockThreshold
	if lowStock {
		actorID := user.ID
		notifications.CheckAndNotifyLowStock(initiallizers.DB, tenantID, &actorID, []uint{product.ID})
	}

	c.JSON(http.StatusOK, initiallizers.SuccessResponse{
		Success: true,
		Message: "Stock adjusted successfully.",
		Data: InventoryItemResponse{
			ProductID:   product.ID,
			ProductName: product.Name,
			SKU:         product.SKU,
			Quantity:    product.Quantity,
			Reserved:    product.Reserved,
			ReorderLvl:  product.LowStockThreshold,
			LowStock:    lowStock,
		},
	})
}

type MovementDetail struct {
	ID        uint    `json:"id"`
	ProductID uint    `json:"product_id"`
	Type      string  `json:"type"`
	Quantity  int64   `json:"quantity"`
	Reason    *string `json:"reason"`
	CreatedBy string  `json:"created_by"`
	CreatedAt string  `json:"created_at"`
}

type MovementHistoryResponse struct {
	Success bool                      `json:"success"`
	Data    []MovementDetail          `json:"data"`
	Meta    modeltypes.PaginationMeta `json:"meta"`
	Message string                    `json:"message"`
}

// MovementHistory godoc
// @Summary List stock movement history
// @Tags Inventory
// @Produce json
// @Security CookieAuth
// @Param tenantID path int true "Tenant ID"
// @Param product_id query int false "Filter by product ID"
// @Param type query string false "Filter by movement type"
// @Param page query int false "Page number (default 1)"
// @Param limit query int false "Page size (default 20, max 100)"
// @Success 200 {object} MovementHistoryResponse
// @Router /tenants/{tenantID}/inventory/movements [get]
func MovementHistory(c *gin.Context) {
	user, ok := tenants.CurrentUser(c)
	if !ok {
		respondError(c, http.StatusUnauthorized, "Unauthorized")
		return
	}
	tenantID, valid := tenants.ParseResourceID(c.Param("tenantID"))
	if !valid {
		respondError(c, http.StatusBadRequest, "Invalid tenant ID")
		return
	}
	membership, err := tenants.FindActiveTenantMembership(user.ID, tenantID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			respondError(c, http.StatusNotFound, "Tenant not found")
		} else {
			respondError(c, http.StatusInternalServerError, "Failed to check tenant access")
		}
		return
	}
	if membership.Role != models.RoleOwner && membership.Role != models.RoleAdmin && membership.Role != models.RoleManager {
		respondError(c, http.StatusForbidden, "You do not have permission to view movement history")
		return
	}

	page, limit, ok := ParsePagination(c, 20, 100)
	if !ok {
		respondError(c, http.StatusBadRequest, "Invalid pagination parameters")
		return
	}

	query := initiallizers.DB.Model(&models.StockMovement{}).Where("tenant_id = ?", tenantID)
	if raw := strings.TrimSpace(c.Query("product_id")); raw != "" {
		pid, err := strconv.ParseUint(raw, 10, 64)
		if err != nil {
			respondError(c, http.StatusBadRequest, "Invalid product ID")
			return
		}
		query = query.Where("product_id = ?", uint(pid))
	}
	if mvType := strings.TrimSpace(c.Query("type")); mvType != "" {
		query = query.Where("type = ?", mvType)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		respondError(c, http.StatusInternalServerError, "Failed to fetch movement history")
		return
	}

	var movements []models.StockMovement
	if err := query.Order("created_at desc").Offset((page - 1) * limit).Limit(limit).Find(&movements).Error; err != nil {
		respondError(c, http.StatusInternalServerError, "Failed to fetch movement history")
		return
	}

	data := make([]MovementDetail, 0, len(movements))
	for _, m := range movements {
		pid := uint(0)
		if m.ProductID != nil {
			pid = *m.ProductID
		}
		data = append(data, MovementDetail{
			ID:        m.ID,
			ProductID: pid,
			Type:      string(m.Type),
			Quantity:  m.Quantity,
			Reason:    m.Reason,
			CreatedBy: m.CreatedBy,
			CreatedAt: m.CreatedAt.Format("2006-01-02T15:04:05Z"),
		})
	}

	c.JSON(http.StatusOK, MovementHistoryResponse{
		Success: true,
		Message: "Movement history fetched successfully.",
		Data:    data,
		Meta:    PaginationMeta(page, limit, total),
	})
}

// respondError writes a JSON error response.
func respondError(c *gin.Context, status int, message string) {
	c.JSON(status, initiallizers.ErrorResponse{
		Success: false,
		Error:   message,
	})
}
