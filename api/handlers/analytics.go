package handlers

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"github/johnelipse/orderflow/handlers/tenants"
	"github/johnelipse/orderflow/initiallizers"
	modelTypes "github/johnelipse/orderflow/modelTypes"
	"github/johnelipse/orderflow/models"

	"github.com/gin-gonic/gin"
)

func analyticsReader(c *gin.Context) (uint, bool) {
	user, ok := tenants.CurrentUser(c)
	if !ok {
		respondError(c, http.StatusUnauthorized, "Unauthorized")
		return 0, false
	}
	tenantID, valid := tenants.ParseResourceID(c.Param("tenantID"))
	if !valid {
		respondError(c, http.StatusBadRequest, "Invalid tenant ID")
		return 0, false
	}
	membership, err := tenants.FindActiveTenantMembership(user.ID, tenantID)
	if err != nil {
		respondError(c, http.StatusNotFound, "Tenant not found")
		return 0, false
	}
	if membership.Role != models.RoleOwner && membership.Role != models.RoleAdmin && membership.Role != models.RoleManager {
		respondError(c, http.StatusForbidden, "You do not have permission to view analytics")
		return 0, false
	}
	return tenantID, true
}

// AnalyticsOverview godoc
// @Summary Get analytics overview for a tenant
// @Description Returns summary cards.
// @Tags Analytics
// @Produce json
// @Security CookieAuth
// @Param tenantID path int true "Tenant ID"
// @Success 200 {object} initiallizers.SuccessResponse
// @Router /tenants/{tenantID}/analytics/overview [get]
func AnalyticsOverview(c *gin.Context) {
	tenantID, ok := analyticsReader(c)
	if !ok {
		return
	}

	var totalProducts int64
	initiallizers.DB.Model(&models.Product{}).Where("tenant_id = ?", tenantID).Count(&totalProducts)

	var activeProducts int64
	initiallizers.DB.Model(&models.Product{}).Where("tenant_id = ? AND status = ?", tenantID, models.ProductActive).Count(&activeProducts)

	var totalOrders int64
	initiallizers.DB.Model(&models.Order{}).Where("tenant_id = ?", tenantID).Count(&totalOrders)

	var pendingOrders int64
	initiallizers.DB.Model(&models.Order{}).Where("tenant_id = ? AND status = ?", tenantID, models.OrderPending).Count(&pendingOrders)

	var totalRevenue int64
	initiallizers.DB.Model(&models.Order{}).
		Where("tenant_id = ? AND status = ?", tenantID, models.OrderCompleted).
		Select("COALESCE(SUM(total_amount), 0)").Scan(&totalRevenue)

	overview := modelTypes.AnalyticsOverview{
		TotalProducts:  totalProducts,
		TotalOrders:    totalOrders,
		TotalRevenue:   totalRevenue,
		ActiveProducts: activeProducts,
		PendingOrders:  pendingOrders,
	}

	c.JSON(http.StatusOK, initiallizers.SuccessResponse{
		Success: true,
		Message: "Analytics overview fetched successfully.",
		Data:    overview,
	})
}

// AnalyticsSales godoc
// @Summary Get sales time series
// @Tags Analytics
// @Produce json
// @Security CookieAuth
// @Param tenantID path int true "Tenant ID"
// @Param start_date query string false "Start date (YYYY-MM-DD)"
// @Param end_date query string false "End date (YYYY-MM-DD)"
// @Success 200 {object} initiallizers.SuccessResponse
// @Router /tenants/{tenantID}/analytics/sales [get]
func AnalyticsSales(c *gin.Context) {
	tenantID, ok := analyticsReader(c)
	if !ok {
		return
	}

	startDate := strings.TrimSpace(c.Query("start_date"))
	endDate := strings.TrimSpace(c.Query("end_date"))
	query := initiallizers.DB.Model(&models.Order{}).
		Where("tenant_id = ? AND status = ?", tenantID, models.OrderCompleted)
	if start, err := time.Parse("2006-01-02", startDate); err == nil {
		query = query.Where("created_at >= ?", start)
	}
	if end, err := time.Parse("2006-01-02", endDate); err == nil {
		query = query.Where("created_at < ?", end.AddDate(0, 0, 1))
	}

	var orders []models.Order
	if err := query.Order("created_at ASC").Find(&orders).Error; err != nil {
		respondError(c, http.StatusInternalServerError, "Failed to fetch sales analytics")
		return
	}

	type dailyPoint struct {
		revenue int64
		orders  int64
	}
	byDate := make(map[string]*dailyPoint)
	for _, order := range orders {
		day := order.CreatedAt.Format("2006-01-02")
		point, exists := byDate[day]
		if !exists {
			point = &dailyPoint{}
			byDate[day] = point
		}
		point.revenue += order.TotalAmount
		point.orders++
	}

	points := make([]modelTypes.AnalyticsSalesPoint, 0, len(byDate))
	for day, point := range byDate {
		points = append(points, modelTypes.AnalyticsSalesPoint{
			Date:    day,
			Revenue: point.revenue,
			Orders:  point.orders,
		})
	}
	sortSalesPoints(points)

	c.JSON(http.StatusOK, initiallizers.SuccessResponse{
		Success: true,
		Message: "Sales analytics fetched successfully.",
		Data: modelTypes.AnalyticsSales{
			StartDate: startDate,
			EndDate:   endDate,
			Points:    points,
		},
	})
}

func sortSalesPoints(points []modelTypes.AnalyticsSalesPoint) {
	for i := 1; i < len(points); i++ {
		for j := i; j > 0 && points[j].Date < points[j-1].Date; j-- {
			points[j], points[j-1] = points[j-1], points[j]
		}
	}
}

// AnalyticsProducts godoc
// @Summary Get product performance analytics
// @Tags Analytics
// @Produce json
// @Security CookieAuth
// @Param tenantID path int true "Tenant ID"
// @Param limit query int false "Max results (default 10, max 50)"
// @Success 200 {object} initiallizers.SuccessResponse
// @Router /tenants/{tenantID}/analytics/products [get]
func AnalyticsProducts(c *gin.Context) {
	tenantID, ok := analyticsReader(c)
	if !ok {
		return
	}

	limit := 10
	if raw := strings.TrimSpace(c.Query("limit")); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed < 1 {
			respondError(c, http.StatusBadRequest, "Invalid limit")
			return
		}
		if parsed > 50 {
			parsed = 50
		}
		limit = parsed
	}

	type productStat struct {
		ProductID uint
		UnitsSold int64
		Revenue   int64
	}
	var stats []productStat
	err := initiallizers.DB.Model(&models.OrderItem{}).
		Select("order_items.product_id AS product_id, SUM(order_items.quantity) AS units_sold, SUM(order_items.total_price) AS revenue").
		Joins("JOIN orders ON orders.id = order_items.order_id AND orders.tenant_id = order_items.tenant_id").
		Where("order_items.tenant_id = ? AND orders.status = ? AND order_items.product_id IS NOT NULL", tenantID, models.OrderCompleted).
		Group("order_items.product_id").
		Order("units_sold DESC").
		Limit(limit).
		Scan(&stats).Error
	if err != nil {
		respondError(c, http.StatusInternalServerError, "Failed to fetch product analytics")
		return
	}

	productIDs := make([]uint, 0, len(stats))
	for _, stat := range stats {
		productIDs = append(productIDs, stat.ProductID)
	}
	products := make(map[uint]models.Product)
	if len(productIDs) > 0 {
		var found []models.Product
		if err := initiallizers.DB.Where("tenant_id = ? AND id IN ?", tenantID, productIDs).Find(&found).Error; err != nil {
			respondError(c, http.StatusInternalServerError, "Failed to fetch product analytics")
			return
		}
		for _, product := range found {
			products[product.ID] = product
		}
	}

	data := make([]modelTypes.AnalyticsProduct, 0, len(stats))
	for _, stat := range stats {
		product, exists := products[stat.ProductID]
		if !exists {
			continue
		}
		lowStock := product.LowStockThreshold > 0 && (product.Quantity-product.Reserved) <= product.LowStockThreshold
		data = append(data, modelTypes.AnalyticsProduct{
			ProductID:   product.ID,
			ProductName: product.Name,
			SKU:         product.SKU,
			UnitsSold:   stat.UnitsSold,
			Revenue:     stat.Revenue,
			LowStock:    lowStock,
		})
	}

	c.JSON(http.StatusOK, initiallizers.SuccessResponse{
		Success: true,
		Message: "Product analytics fetched successfully.",
		Data:    modelTypes.AnalyticsProducts{Products: data},
	})
}

// AnalyticsOrders godoc
// @Summary Get order statistics
// @Tags Analytics
// @Produce json
// @Security CookieAuth
// @Param tenantID path int true "Tenant ID"
// @Success 200 {object} initiallizers.SuccessResponse
// @Router /tenants/{tenantID}/analytics/orders [get]
func AnalyticsOrders(c *gin.Context) {
	tenantID, ok := analyticsReader(c)
	if !ok {
		return
	}

	statuses := []models.OrderStatus{
		models.OrderPending,
		models.OrderConfirmed,
		models.OrderProcessing,
		models.OrderCompleted,
		models.OrderCancelled,
	}
	orderStats := make(map[string]int64)
	revenueStats := make(map[string]int64)
	for _, status := range statuses {
		var count int64
		var revenue int64
		initiallizers.DB.Model(&models.Order{}).
			Where("tenant_id = ? AND status = ?", tenantID, status).
			Count(&count)
		initiallizers.DB.Model(&models.Order{}).
			Where("tenant_id = ? AND status = ?", tenantID, status).
			Select("COALESCE(SUM(total_amount), 0)").Scan(&revenue)
		orderStats[string(status)] = count
		revenueStats[string(status)] = revenue
	}

	c.JSON(http.StatusOK, initiallizers.SuccessResponse{
		Success: true,
		Message: "Order analytics fetched successfully.",
		Data: modelTypes.AnalyticsOrders{
			OrderCounts:   orderStats,
			RevenueByDate: revenueStats,
		},
	})
}
