package modeltypes

import "time"

type ProductStatus string

const (
	ProductActive   ProductStatus = "active"
	ProductDraft    ProductStatus = "draft"
	ProductArchived ProductStatus = "archived"
)

type StockMovementType string

const (
	MovementStockIn    StockMovementType = "stock_in"
	MovementStockOut   StockMovementType = "stock_out"
	MovementAdjustment StockMovementType = "adjustment"
	MovementReturn     StockMovementType = "return"
)

// AnalyticsOverview represents summary analytics cards.
type AnalyticsOverview struct {
	TotalProducts    int64 `json:"total_products"`
	TotalOrders      int64 `json:"total_orders"`
	TotalRevenue     int64 `json:"total_revenue"`
	ActiveProducts   int64 `json:"active_products"`
	PendingOrders    int64 `json:"pending_orders"`
}

// AnalyticsSalesPoint represents a single data point in a sales time series.
type AnalyticsSalesPoint struct {
	Date  string `json:"date"`
	Revenue int64  `json:"revenue"`
	Orders  int64  `json:"orders"`
}

// AnalyticsSales represents sales time series data.
type AnalyticsSales struct {
	StartDate string               `json:"start_date"`
	EndDate   string               `json:"end_date"`
	Points    []AnalyticsSalesPoint `json:"points"`
}

// AnalyticsProduct represents product performance data.
type AnalyticsProduct struct {
	ProductID   uint     `json:"product_id"`
	ProductName string   `json:"product_name"`
	SKU         string   `json:"sku"`
	UnitsSold   int64    `json:"units_sold"`
	Revenue     int64    `json:"revenue"`
	LowStock    bool     `json:"low_stock"`
}

// AnalyticsProducts represents product performance list.
type AnalyticsProducts struct {
	Products []AnalyticsProduct `json:"products"`
}

// AnalyticsOverview represents summary analytics cards.
// AnalyticsOrderStatusCount maps order status to count.
type AnalyticsOrderStatusCount map[string]int64

// AnalyticsOrders represents order statistics.
type AnalyticsOrders struct {
	OrderCounts    map[string]int64 `json:"order_counts"`
	RevenueByDate  map[string]int64 `json:"revenue_by_date"`
}

type CreateCategoryRequest struct {
	Name        string  `json:"name" binding:"required,min=2,max=100"`
	Description *string `json:"description" binding:"omitempty,max=500"`
	ParentID    *uint   `json:"parent_id"`
}

type UpdateCategoryRequest struct {
	Name        *string `json:"name" binding:"omitempty,min=2,max=100"`
	Description *string `json:"description" binding:"omitempty,max=500"`
	// ParentID moves the category. Send 0 to make it a root category.
	ParentID *uint `json:"parent_id"`
}

type CategoryResponse struct {
	ID          uint      `json:"id"`
	TenantID    uint      `json:"tenant_id"`
	Name        string    `json:"name"`
	Description *string   `json:"description"`
	ParentID    *uint     `json:"parent_id"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type CreateProductRequest struct {
	Name              string  `json:"name" binding:"required,min=2,max=200"`
	SKU               string  `json:"sku" binding:"required,max=80"`
	CategoryID        *uint   `json:"category_id"`
	Description       *string `json:"description" binding:"omitempty,max=2000"`
	PriceMinor        int64   `json:"price_minor" binding:"gte=0"`
	CostPriceMinor    *int64  `json:"cost_price_minor" binding:"omitempty,gte=0"`
	TrackInventory    *bool   `json:"track_inventory"`
	LowStockThreshold *int64  `json:"low_stock_threshold" binding:"omitempty,gte=0"`
}

type UpdateProductRequest struct {
	Name              *string        `json:"name" binding:"omitempty,min=2,max=200"`
	SKU               *string        `json:"sku" binding:"omitempty,max=80"`
	CategoryID        *uint          `json:"category_id"`
	Description       *string        `json:"description" binding:"omitempty,max=2000"`
	PriceMinor        *int64         `json:"price_minor" binding:"omitempty,gte=0"`
	CostPriceMinor    *int64         `json:"cost_price_minor" binding:"omitempty,gte=0"`
	TrackInventory    *bool          `json:"track_inventory"`
	LowStockThreshold *int64         `json:"low_stock_threshold" binding:"omitempty,gte=0"`
	Status            *ProductStatus `json:"status" binding:"omitempty,oneof=active draft archived"`
}

type ProductResponse struct {
	ID                uint          `json:"id"`
	TenantID          uint          `json:"tenant_id"`
	CategoryID        *uint         `json:"category_id"`
	Name              string        `json:"name"`
	Description       *string       `json:"description"`
	SKU               string        `json:"sku"`
	PriceMinor        int64         `json:"price_minor"`
	CostPriceMinor    *int64        `json:"cost_price_minor"`
	TrackInventory    bool          `json:"track_inventory"`
	LowStockThreshold int64         `json:"low_stock_threshold"`
	Status            ProductStatus `json:"status"`
	CreatedAt         time.Time     `json:"created_at"`
	UpdatedAt         time.Time     `json:"updated_at"`
}

type PaginationMeta struct {
	Page  int   `json:"page"`
	Limit int   `json:"limit"`
	Total int64 `json:"total"`
}
