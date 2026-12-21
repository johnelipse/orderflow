package modeltypes

import "time"

type OrderStatus string

const (
	OrderPending    OrderStatus = "pending"
	OrderConfirmed  OrderStatus = "confirmed"
	OrderProcessing OrderStatus = "processing"
	OrderCompleted  OrderStatus = "completed"
	OrderCancelled  OrderStatus = "cancelled"
)

type PaymentStatus string

const (
	PaymentUnpaid   PaymentStatus = "unpaid"
	PaymentPaid     PaymentStatus = "paid"
	PaymentPartial  PaymentStatus = "partial"
	PaymentRefunded PaymentStatus = "refunded"
)

// CreateOrderItemRequest represents one product line on a new order.
// Unit prices are always taken from the product, not from the request.
type CreateOrderItemRequest struct {
	ProductID      uint  `json:"product_id" binding:"required"`
	Quantity       int64 `json:"quantity" binding:"required,gt=0"`
	DiscountAmount int64 `json:"discount_amount" binding:"omitempty,gte=0"`
}

type CreateOrderRequest struct {
	CustomerID     *uint                    `json:"customer_id" binding:"omitempty,gt=0"`
	Items          []CreateOrderItemRequest `json:"items" binding:"required,min=1"`
	DiscountAmount int64                    `json:"discount_amount" binding:"omitempty,gte=0"`
	TaxAmount      int64                    `json:"tax_amount" binding:"omitempty,gte=0"`
	Notes          *string                  `json:"notes" binding:"omitempty,max=2000"`
	Status         *OrderStatus             `json:"status" binding:"omitempty,oneof=pending confirmed processing completed"`
	PaymentStatus  *PaymentStatus           `json:"payment_status" binding:"omitempty,oneof=unpaid paid partial refunded"`
}

type UpdateOrderStatusRequest struct {
	Status        OrderStatus    `json:"status" binding:"required,oneof=pending confirmed processing completed cancelled"`
	PaymentStatus *PaymentStatus `json:"payment_status" binding:"omitempty,oneof=unpaid paid partial refunded"`
	Comment       *string        `json:"comment" binding:"omitempty,max=500"`
}

type OrderItemResponse struct {
	ID             uint   `json:"id"`
	TenantID       uint   `json:"tenant_id"`
	OrderID        uint   `json:"order_id"`
	ProductID      *uint  `json:"product_id"`
	ProductName    string `json:"product_name"`
	SKU            string `json:"sku"`
	Quantity       int64  `json:"quantity"`
	UnitPrice      int64  `json:"unit_price"`
	DiscountAmount int64  `json:"discount_amount"`
	TotalPrice     int64  `json:"total_price"`
}

type OrderStatusHistoryResponse struct {
	ID        uint         `json:"id"`
	OldStatus *OrderStatus `json:"old_status"`
	NewStatus OrderStatus  `json:"new_status"`
	ChangedBy uint         `json:"changed_by"`
	Comment   *string      `json:"comment"`
	CreatedAt time.Time    `json:"created_at"`
}

type OrderResponse struct {
	ID             uint                         `json:"id"`
	TenantID       uint                         `json:"tenant_id"`
	CustomerID     *uint                        `json:"customer_id"`
	CustomerName   *string                      `json:"customer_name,omitempty"`
	OrderNumber    string                       `json:"order_number"`
	Status         OrderStatus                  `json:"status"`
	PaymentStatus  PaymentStatus                `json:"payment_status"`
	Currency       string                       `json:"currency"`
	Subtotal       int64                        `json:"subtotal"`
	DiscountAmount int64                        `json:"discount_amount"`
	TaxAmount      int64                        `json:"tax_amount"`
	TotalAmount    int64                        `json:"total_amount"`
	Notes          *string                      `json:"notes"`
	CreatedBy      uint                         `json:"created_by"`
	CreatedAt      time.Time                    `json:"created_at"`
	UpdatedAt      time.Time                    `json:"updated_at"`
	Items          []OrderItemResponse          `json:"items,omitempty"`
	History        []OrderStatusHistoryResponse `json:"history,omitempty"`
}
