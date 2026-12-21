package handlers

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github/johnelipse/orderflow/initiallizers"
	modeltypes "github/johnelipse/orderflow/modelTypes"
	"github/johnelipse/orderflow/models"
	"github/johnelipse/orderflow/services/audit"
	"github/johnelipse/orderflow/services/notifications"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type OrderListResponse struct {
	Success bool                       `json:"success"`
	Data    []modeltypes.OrderResponse `json:"data"`
	Meta    modeltypes.PaginationMeta  `json:"meta"`
	Message string                     `json:"message"`
}

type OrderResponse struct {
	Success bool                     `json:"success"`
	Data    modeltypes.OrderResponse `json:"data"`
	Message string                   `json:"message"`
}

func toOrderResponse(order models.Order, includeHistory bool) modeltypes.OrderResponse {
	items := make([]modeltypes.OrderItemResponse, 0, len(order.Items))
	for _, item := range order.Items {
		items = append(items, modeltypes.OrderItemResponse{
			ID:             item.ID,
			TenantID:       item.TenantID,
			OrderID:        item.OrderID,
			ProductID:      item.ProductID,
			ProductName:    item.ProductName,
			SKU:            item.SKU,
			Quantity:       item.Quantity,
			UnitPrice:      item.UnitPrice,
			DiscountAmount: item.DiscountAmount,
			TotalPrice:     item.TotalPrice,
		})
	}

	result := modeltypes.OrderResponse{
		ID:             order.ID,
		TenantID:       order.TenantID,
		CustomerID:     order.CustomerID,
		OrderNumber:    order.OrderNumber,
		Status:         modeltypes.OrderStatus(order.Status),
		PaymentStatus:  modeltypes.PaymentStatus(order.PaymentStatus),
		Currency:       order.Currency,
		Subtotal:       order.Subtotal,
		DiscountAmount: order.DiscountAmount,
		TaxAmount:      order.TaxAmount,
		TotalAmount:    order.TotalAmount,
		Notes:          order.Notes,
		CreatedBy:      order.CreatedBy,
		CreatedAt:      order.CreatedAt,
		UpdatedAt:      order.UpdatedAt,
		Items:          items,
	}
	if includeHistory {
		history := make([]modeltypes.OrderStatusHistoryResponse, 0, len(order.History))
		for _, h := range order.History {
			history = append(history, modeltypes.OrderStatusHistoryResponse{
				ID:        h.ID,
				OldStatus: (*modeltypes.OrderStatus)(h.OldStatus),
				NewStatus: modeltypes.OrderStatus(h.NewStatus),
				ChangedBy: h.ChangedBy,
				Comment:   h.Comment,
				CreatedAt: h.CreatedAt,
			})
		}
		result.History = history
	}
	return result
}

func preloadOrderItems(query *gorm.DB, tenantID uint) *gorm.DB {
	return query.Preload("Items", "tenant_id = ?", tenantID)
}

func orderResponsesWithCustomers(tenantID uint, orders []models.Order, includeHistory bool) []modeltypes.OrderResponse {
	data := make([]modeltypes.OrderResponse, 0, len(orders))
	if len(orders) == 0 {
		return data
	}

	customerIDs := make([]uint, 0, len(orders))
	seen := make(map[uint]struct{}, len(orders))
	for _, order := range orders {
		if order.CustomerID == nil {
			continue
		}
		if _, exists := seen[*order.CustomerID]; exists {
			continue
		}
		seen[*order.CustomerID] = struct{}{}
		customerIDs = append(customerIDs, *order.CustomerID)
	}

	names := make(map[uint]string, len(customerIDs))
	if len(customerIDs) > 0 {
		var customers []models.Customer
		if err := initiallizers.DB.Select("id", "name").
			Where("tenant_id = ? AND id IN ?", tenantID, customerIDs).
			Find(&customers).Error; err == nil {
			for _, customer := range customers {
				names[customer.ID] = customer.Name
			}
		}
	}

	for _, order := range orders {
		response := toOrderResponse(order, includeHistory)
		if order.CustomerID != nil {
			if name, ok := names[*order.CustomerID]; ok {
				value := name
				response.CustomerName = &value
			}
		}
		data = append(data, response)
	}
	return data
}

func orderResponseWithCustomer(tenantID uint, order models.Order, includeHistory bool) modeltypes.OrderResponse {
	return orderResponsesWithCustomers(tenantID, []models.Order{order}, includeHistory)[0]
}

// ListOrders godoc
// @Summary List tenant orders
// @Description Returns paginated orders for an active member of the tenant.
// @Tags Orders
// @Produce json
// @Security CookieAuth
// @Param tenantID path int true "Tenant ID"
// @Param page query int false "Page number (default 20)"
// @Param limit query int false "Page size (default 20, max 100)"
// @Param status query string false "Filter by order status"
// @Param payment_status query string false "Filter by payment status"
// @Param search query string false "Search by order number"
// @Param start_date query string false "Created at on or after (YYYY-MM-DD)"
// @Param end_date query string false "Created at on or before (YYYY-MM-DD)"
// @Success 200 {object} OrderListResponse
// @Router /tenants/{tenantID}/orders [get]
func ListOrders(c *gin.Context) {
	_, tenantID, ok := requireOrderReader(c)
	if !ok {
		return
	}

	page, limit, ok := ParsePagination(c, 20, 100)
	if !ok {
		respondError(c, http.StatusBadRequest, "Invalid pagination parameters")
		return
	}

	query := initiallizers.DB.Model(&models.Order{}).Where("tenant_id = ?", tenantID)
	if status := strings.TrimSpace(c.Query("status")); status != "" {
		query = query.Where("status = ?", status)
	}
	if paymentStatus := strings.TrimSpace(c.Query("payment_status")); paymentStatus != "" {
		query = query.Where("payment_status = ?", paymentStatus)
	}
	if search := strings.TrimSpace(c.Query("search")); search != "" {
		query = query.Where("LOWER(order_number) LIKE LOWER(?)", "%"+search+"%")
	}
	if start := strings.TrimSpace(c.Query("start_date")); start != "" {
		if parsed, err := time.Parse("2006-01-02", start); err == nil {
			query = query.Where("created_at >= ?", parsed)
		}
	}
	if end := strings.TrimSpace(c.Query("end_date")); end != "" {
		if parsed, err := time.Parse("2006-01-02", end); err == nil {
			query = query.Where("created_at < ?", parsed.AddDate(0, 0, 1))
		}
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		respondError(c, http.StatusInternalServerError, "Failed to fetch orders")
		return
	}

	var orders []models.Order
	err := preloadOrderItems(query, tenantID).
		Order("created_at DESC").
		Order("id DESC").
		Offset((page - 1) * limit).
		Limit(limit).
		Find(&orders).Error
	if err != nil {
		respondError(c, http.StatusInternalServerError, "Failed to fetch orders")
		return
	}

	c.JSON(http.StatusOK, OrderListResponse{
		Success: true,
		Message: "Orders fetched successfully.",
		Data:    orderResponsesWithCustomers(tenantID, orders, false),
		Meta:    PaginationMeta(page, limit, total),
	})
}

// GetOrder godoc
// @Summary Get an order
// @Description Returns order details, items and status history to an active member of the tenant.
// @Tags Orders
// @Produce json
// @Security CookieAuth
// @Param tenantID path int true "Tenant ID"
// @Param orderID path int true "Order ID"
// @Success 200 {object} OrderResponse
// @Router /tenants/{tenantID}/orders/{orderID} [get]
func GetOrder(c *gin.Context) {
	_, tenantID, ok := requireOrderReader(c)
	if !ok {
		return
	}
	orderID, ok := parseOrderID(c)
	if !ok {
		return
	}

	var order models.Order
	err := preloadOrderItems(initiallizers.DB, tenantID).
		Preload("History", "tenant_id = ?", tenantID, func(db *gorm.DB) *gorm.DB {
			return db.Order("created_at ASC")
		}).
		Where("id = ? AND tenant_id = ?", orderID, tenantID).
		First(&order).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			respondError(c, http.StatusNotFound, "Order not found")
		} else {
			respondError(c, http.StatusInternalServerError, "Failed to fetch order")
		}
		return
	}

	c.JSON(http.StatusOK, OrderResponse{
		Success: true,
		Message: "Order fetched successfully.",
		Data:    orderResponseWithCustomer(tenantID, order, true),
	})
}

// CreateOrder godoc
// @Summary Create an order
// @Description Creates an order with product lines. Prices are taken from tenant products; stock is reserved or consumed atomically.
// @Tags Orders
// @Accept json
// @Produce json
// @Security CookieAuth
// @Param tenantID path int true "Tenant ID"
// @Param request body modeltypes.CreateOrderRequest true "Order details"
// @Success 201 {object} OrderResponse
// @Router /tenants/{tenantID}/orders [post]
func CreateOrder(c *gin.Context) {
	user, tenantID, ok := requireOrderWriter(c)
	if !ok {
		return
	}

	var req modeltypes.CreateOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, "Invalid input: "+err.Error())
		return
	}

	record, ok := claimOrderIdempotency(c, tenantID, user.ID, req)
	if !ok {
		return
	}
	respond := func(status int, payload any) {
		storeIdempotencyResponse(record, status, payload)
		c.JSON(status, payload)
	}
	fail := func(status int, message string) {
		respond(status, initiallizers.ErrorResponse{Success: false, Error: message})
	}

	var tenant models.Tenant
	if err := initiallizers.DB.Where("id = ?", tenantID).First(&tenant).Error; err != nil {
		fail(http.StatusNotFound, "Tenant not found")
		return
	}

	var customerID *uint
	if req.CustomerID != nil {
		var customer models.Customer
		if err := initiallizers.DB.Where("id = ? AND tenant_id = ?", *req.CustomerID, tenantID).First(&customer).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				fail(http.StatusBadRequest, "Customer not found")
			} else {
				fail(http.StatusInternalServerError, "Failed to validate customer")
			}
			return
		}
		if customer.ArchivedAt != nil {
			fail(http.StatusBadRequest, "Selected customer is archived")
			return
		}
		id := customer.ID
		customerID = &id
	}

	productIDs := make([]uint, 0, len(req.Items))
	for _, item := range req.Items {
		productIDs = append(productIDs, item.ProductID)
	}
	var products []models.Product
	if err := initiallizers.DB.
		Where("tenant_id = ? AND id IN ?", tenantID, productIDs).
		Find(&products).Error; err != nil {
		fail(http.StatusInternalServerError, "Failed to fetch products")
		return
	}
	productMap := make(map[uint]models.Product, len(products))
	for _, product := range products {
		productMap[product.ID] = product
	}

	status := models.OrderPending
	if req.Status != nil {
		status = models.OrderStatus(*req.Status)
	}
	paymentStatus := models.PaymentUnpaid
	if req.PaymentStatus != nil {
		paymentStatus = models.PaymentStatus(*req.PaymentStatus)
	}

	var subtotal int64
	var itemDiscountLimit int64
	items := make([]models.OrderItem, 0, len(req.Items))
	stockItems := make([]resolvedOrderItem, 0, len(req.Items))
	for _, line := range req.Items {
		product, found := productMap[line.ProductID]
		if !found || product.Status != models.ProductActive {
			fail(http.StatusBadRequest, "One or more products are unavailable")
			return
		}
		if product.PriceMinor < 0 {
			fail(http.StatusBadRequest, "Invalid product price")
			return
		}
		lineTotal := product.PriceMinor * line.Quantity
		discount := line.DiscountAmount
		if discount > lineTotal {
			discount = lineTotal
		}
		subtotal += lineTotal
		itemDiscountLimit += discount
		productID := product.ID
		items = append(items, models.OrderItem{
			TenantID:       tenantID,
			ProductID:      &productID,
			ProductName:    product.Name,
			SKU:            product.SKU,
			Quantity:       line.Quantity,
			UnitPrice:      product.PriceMinor,
			DiscountAmount: discount,
			TotalPrice:     lineTotal - discount,
		})
		stockItems = append(stockItems, resolvedOrderItem{ProductID: product.ID, Quantity: line.Quantity})
	}

	discount := req.DiscountAmount
	if discount > itemDiscountLimit {
		discount = itemDiscountLimit
	}
	tax := req.TaxAmount
	if tax < 0 {
		tax = 0
	}
	total := subtotal - discount + tax
	if total < 0 {
		total = 0
	}
	notes := normalizeOrderNotes(req.Notes)

	var order models.Order
	err := initiallizers.DB.Transaction(func(tx *gorm.DB) error {
		var count int64
		if err := tx.Model(&models.Order{}).Where("tenant_id = ?", tenantID).Count(&count).Error; err != nil {
			return err
		}
		orderNumber := fmt.Sprintf("ORD-%s-%05d", time.Now().Format("20060102"), count+1)

		order = models.Order{
			TenantID:       tenantID,
			CustomerID:     customerID,
			OrderNumber:    orderNumber,
			Status:         status,
			PaymentStatus:  paymentStatus,
			Currency:       tenant.Currency,
			Subtotal:       subtotal,
			DiscountAmount: discount,
			TaxAmount:      tax,
			TotalAmount:    total,
			Notes:          notes,
			CreatedBy:      user.ID,
		}
		if err := tx.Create(&order).Error; err != nil {
			return err
		}
		for i := range items {
			items[i].OrderID = order.ID
		}
		if err := tx.Create(&items).Error; err != nil {
			return err
		}
		comment := "Order created"
		if err := tx.Create(&models.OrderStatusHistory{
			TenantID:  tenantID,
			OrderID:   order.ID,
			NewStatus: status,
			ChangedBy: user.ID,
			Comment:   &comment,
		}).Error; err != nil {
			return err
		}
		return applyNewOrderStock(tx, tenantID, orderNumber, status, stockItems, user.ID)
	})
	if err != nil {
		if errors.Is(err, errInsufficientStock) {
			fail(http.StatusBadRequest, "Insufficient stock for one or more products")
		} else if errors.Is(err, gorm.ErrRecordNotFound) {
			fail(http.StatusBadRequest, "One or more products are unavailable")
		} else {
			fail(http.StatusInternalServerError, "Failed to create order")
		}
		return
	}

	var created models.Order
	if err := preloadOrderItems(initiallizers.DB, tenantID).Where("id = ?", order.ID).First(&created).Error; err != nil {
		fail(http.StatusInternalServerError, "Order created but could not be loaded")
		return
	}

	audit.LogFromContext(c, initiallizers.DB, tenantID, user.ID, "order.created", "order", &created.ID, map[string]any{
		"order_number": created.OrderNumber,
		"status":       created.Status,
		"total":        created.TotalAmount,
	})
	actorID := user.ID
	notifications.NotifyTenantRoles(initiallizers.DB, tenantID, []models.MemberRole{models.RoleOwner, models.RoleAdmin, models.RoleManager}, user.ID, notifications.CreateInput{
		ActorID:    &actorID,
		Type:       "order.created",
		Title:      "New order created",
		Body:       fmt.Sprintf("Order %s was created (%s).", created.OrderNumber, created.Status),
		EntityType: "order",
		EntityID:   &created.ID,
		Metadata:   map[string]any{"order_number": created.OrderNumber, "status": created.Status},
	})
	productIDs = make([]uint, 0, len(created.Items))
	for _, item := range created.Items {
		if item.ProductID != nil {
			productIDs = append(productIDs, *item.ProductID)
		}
	}
	notifications.CheckAndNotifyLowStock(initiallizers.DB, tenantID, &actorID, productIDs)

	respond(http.StatusCreated, OrderResponse{
		Success: true,
		Message: "Order created successfully.",
		Data:    orderResponseWithCustomer(tenantID, created, false),
	})
}

// UpdateOrderStatus godoc
// @Summary Update an order status
// @Description Updates an order status and payment status, records history and applies stock movements atomically.
// @Tags Orders
// @Accept json
// @Produce json
// @Security CookieAuth
// @Param tenantID path int true "Tenant ID"
// @Param orderID path int true "Order ID"
// @Param request body modeltypes.UpdateOrderStatusRequest true "New status"
// @Success 200 {object} OrderResponse
// @Router /tenants/{tenantID}/orders/{orderID}/status [patch]
func UpdateOrderStatus(c *gin.Context) {
	user, tenantID, ok := requireOrderWriter(c)
	if !ok {
		return
	}
	orderID, ok := parseOrderID(c)
	if !ok {
		return
	}

	var req modeltypes.UpdateOrderStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, "Invalid input: "+err.Error())
		return
	}

	var order models.Order
	if err := preloadOrderItems(initiallizers.DB, tenantID).
		Where("id = ? AND tenant_id = ?", orderID, tenantID).
		First(&order).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			respondError(c, http.StatusNotFound, "Order not found")
		} else {
			respondError(c, http.StatusInternalServerError, "Failed to fetch order")
		}
		return
	}

	newStatus := models.OrderStatus(req.Status)
	oldStatus := order.Status
	err := initiallizers.DB.Transaction(func(tx *gorm.DB) error {
		updates := map[string]interface{}{
			"status":     newStatus,
			"updated_at": time.Now(),
		}
		if req.PaymentStatus != nil {
			updates["payment_status"] = models.PaymentStatus(*req.PaymentStatus)
		}
		if err := tx.Model(&models.Order{}).
			Where("id = ? AND tenant_id = ?", orderID, tenantID).
			Updates(updates).Error; err != nil {
			return err
		}
		comment := normalizeOrderNotes(req.Comment)
		oldStatusValue := oldStatus
		if err := tx.Create(&models.OrderStatusHistory{
			TenantID:  tenantID,
			OrderID:   orderID,
			OldStatus: &oldStatusValue,
			NewStatus: newStatus,
			ChangedBy: user.ID,
			Comment:   comment,
		}).Error; err != nil {
			return err
		}
		return applyOrderStatusStock(tx, tenantID, order.OrderNumber, oldStatus, newStatus, order.Items, user.ID)
	})
	if err != nil {
		if errors.Is(err, errInsufficientStock) {
			respondError(c, http.StatusBadRequest, "Insufficient stock to complete this status change")
		} else if errors.Is(err, gorm.ErrRecordNotFound) {
			respondError(c, http.StatusBadRequest, "A product on this order is unavailable")
		} else {
			respondError(c, http.StatusInternalServerError, "Failed to update order")
		}
		return
	}

	var updated models.Order
	if err := preloadOrderItems(initiallizers.DB, tenantID).
		Preload("History", "tenant_id = ?", tenantID, func(db *gorm.DB) *gorm.DB {
			return db.Order("created_at ASC")
		}).
		Where("id = ?", orderID).
		First(&updated).Error; err != nil {
		respondError(c, http.StatusInternalServerError, "Order updated but could not be loaded")
		return
	}

	audit.LogFromContext(c, initiallizers.DB, tenantID, user.ID, "order.status_changed", "order", &updated.ID, map[string]any{
		"order_number":   updated.OrderNumber,
		"old_status":     oldStatus,
		"new_status":     updated.Status,
		"payment_status": updated.PaymentStatus,
	})
	actorID := user.ID
	notifications.NotifyTenantRoles(initiallizers.DB, tenantID, []models.MemberRole{models.RoleOwner, models.RoleAdmin, models.RoleManager}, user.ID, notifications.CreateInput{
		ActorID:    &actorID,
		Type:       "order.status_changed",
		Title:      "Order status updated",
		Body:       fmt.Sprintf("Order %s changed from %s to %s.", updated.OrderNumber, oldStatus, updated.Status),
		EntityType: "order",
		EntityID:   &updated.ID,
		Metadata:   map[string]any{"order_number": updated.OrderNumber, "old_status": oldStatus, "new_status": updated.Status},
	})
	productIDs := make([]uint, 0, len(updated.Items))
	for _, item := range updated.Items {
		if item.ProductID != nil {
			productIDs = append(productIDs, *item.ProductID)
		}
	}
	notifications.CheckAndNotifyLowStock(initiallizers.DB, tenantID, &actorID, productIDs)

	c.JSON(http.StatusOK, OrderResponse{
		Success: true,
		Message: "Order status updated successfully.",
		Data:    orderResponseWithCustomer(tenantID, updated, true),
	})
}

func normalizeOrderNotes(raw *string) *string {
	if raw == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*raw)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}
