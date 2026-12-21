package handlers

import (
	"errors"
	"net/http"
	"net/mail"
	"strings"
	"time"
	"unicode/utf8"

	"github/johnelipse/orderflow/initiallizers"
	modeltypes "github/johnelipse/orderflow/modelTypes"
	"github/johnelipse/orderflow/models"
	"github/johnelipse/orderflow/services/audit"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type CustomerListResponse struct {
	Success bool                          `json:"success"`
	Data    []modeltypes.CustomerResponse `json:"data"`
	Meta    modeltypes.PaginationMeta     `json:"meta"`
	Message string                        `json:"message"`
}

type CustomerResponse struct {
	Success bool                        `json:"success"`
	Data    modeltypes.CustomerResponse `json:"data"`
	Message string                      `json:"message"`
}

func toCustomerResponse(customer models.Customer) modeltypes.CustomerResponse {
	return modeltypes.CustomerResponse{
		ID:         customer.ID,
		TenantID:   customer.TenantID,
		Name:       customer.Name,
		Email:      customer.Email,
		Phone:      customer.Phone,
		Address:    customer.Address,
		Notes:      customer.Notes,
		ArchivedAt: customer.ArchivedAt,
		CreatedAt:  customer.CreatedAt,
		UpdatedAt:  customer.UpdatedAt,
	}
}

func normalizeCustomerName(raw string) string {
	return strings.Join(strings.Fields(strings.TrimSpace(raw)), " ")
}

func normalizeCustomerEmail(raw *string) *string {
	if raw == nil {
		return nil
	}
	cleaned := strings.ToLower(strings.TrimSpace(*raw))
	if cleaned == "" {
		return nil
	}
	return &cleaned
}

func normalizeOptionalCustomerField(raw *string) *string {
	if raw == nil {
		return nil
	}
	cleaned := strings.TrimSpace(*raw)
	if cleaned == "" {
		return nil
	}
	return &cleaned
}

func isValidCustomerEmail(email string) bool {
	if len(email) > 254 {
		return false
	}
	address, err := mail.ParseAddress(email)
	return err == nil && address.Address == email && strings.Contains(email, "@")
}

// ListCustomers godoc
// @Summary List and search tenant customers
// @Description Returns paginated customers for a tenant. Archived customers are excluded unless status=archived or status=all.
// @Description The authenticated user must be an active member.
// @Tags Customers
// @Produce json
// @Security CookieAuth
// @Param tenantID path int true "Tenant ID"
// @Param page query int false "Page number (default 1)"
// @Param limit query int false "Page size (default 20, max 100)"
// @Param search query string false "Search by name, email or phone"
// @Param status query string false "Filter by status (active, archived, all)"
// @Param sort query string false "Sort by name or created_at (default name)"
// @Param direction query string false "Sort direction asc or desc"
// @Success 200 {object} CustomerListResponse
// @Failure 400 {object} initiallizers.ErrorResponse
// @Failure 401 {object} initiallizers.ErrorResponse
// @Failure 404 {object} initiallizers.ErrorResponse
// @Failure 500 {object} initiallizers.ErrorResponse
// @Router /tenants/{tenantID}/customers [get]
func ListCustomers(c *gin.Context) {
	_, tenantID, ok := requireCustomerReader(c)
	if !ok {
		return
	}

	page, limit, ok := ParsePagination(c, 20, 100)
	if !ok {
		respondError(c, http.StatusBadRequest, "Invalid pagination parameters")
		return
	}

	sortField := strings.ToLower(strings.TrimSpace(c.DefaultQuery("sort", "name")))
	if sortField != "name" && sortField != "created_at" {
		respondError(c, http.StatusBadRequest, "Invalid sort field")
		return
	}
	direction := strings.ToLower(strings.TrimSpace(c.DefaultQuery("direction", "asc")))
	if direction != "asc" && direction != "desc" {
		respondError(c, http.StatusBadRequest, "Invalid sort direction")
		return
	}

	status := strings.ToLower(strings.TrimSpace(c.Query("status")))
	if status == "" {
		status = "active"
	}
	if status != "active" && status != "archived" && status != "all" {
		respondError(c, http.StatusBadRequest, "Invalid status filter")
		return
	}

	search := strings.TrimSpace(c.Query("search"))
	applyFilters := func(q *gorm.DB) *gorm.DB {
		q = q.Where("tenant_id = ?", tenantID)
		switch status {
		case "active":
			q = q.Where("archived_at IS NULL")
		case "archived":
			q = q.Where("archived_at IS NOT NULL")
		}
		if search != "" {
			like := "%" + search + "%"
			q = q.Where("name ILIKE ? OR COALESCE(email, '') ILIKE ? OR COALESCE(phone, '') ILIKE ?", like, like, like)
		}
		return q
	}

	var total int64
	if err := applyFilters(initiallizers.DB.Model(&models.Customer{})).Count(&total).Error; err != nil {
		respondError(c, http.StatusInternalServerError, "Failed to count customers")
		return
	}

	var customers []models.Customer
	if err := applyFilters(initiallizers.DB.Model(&models.Customer{})).
		Order(sortField + " " + direction).
		Order("id DESC").
		Offset((page - 1) * limit).
		Limit(limit).
		Find(&customers).Error; err != nil {
		respondError(c, http.StatusInternalServerError, "Failed to fetch customers")
		return
	}

	data := make([]modeltypes.CustomerResponse, 0, len(customers))
	for _, customer := range customers {
		data = append(data, toCustomerResponse(customer))
	}

	c.JSON(http.StatusOK, CustomerListResponse{
		Success: true,
		Message: "Customers fetched successfully.",
		Data:    data,
		Meta:    PaginationMeta(page, limit, total),
	})
}

// GetCustomer godoc
// @Summary Get a tenant customer
// @Description Returns a customer belonging to the tenant, including archived customers.
// @Description The authenticated user must be an active member.
// @Tags Customers
// @Produce json
// @Security CookieAuth
// @Param tenantID path int true "Tenant ID"
// @Param customerID path int true "Customer ID"
// @Success 200 {object} CustomerResponse
// @Failure 400 {object} initiallizers.ErrorResponse
// @Failure 401 {object} initiallizers.ErrorResponse
// @Failure 404 {object} initiallizers.ErrorResponse
// @Failure 500 {object} initiallizers.ErrorResponse
// @Router /tenants/{tenantID}/customers/{customerID} [get]
func GetCustomer(c *gin.Context) {
	_, tenantID, ok := requireCustomerReader(c)
	if !ok {
		return
	}
	customerID, ok := parseCustomerID(c)
	if !ok {
		return
	}

	var customer models.Customer
	if err := initiallizers.DB.Where("id = ? AND tenant_id = ?", customerID, tenantID).First(&customer).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			respondError(c, http.StatusNotFound, "Customer not found")
		} else {
			respondError(c, http.StatusInternalServerError, "Failed to fetch customer")
		}
		return
	}

	c.JSON(http.StatusOK, CustomerResponse{
		Success: true,
		Message: "Customer fetched successfully.",
		Data:    toCustomerResponse(customer),
	})
}

// CreateCustomer godoc
// @Summary Create a tenant customer
// @Description Creates a tenant-scoped customer. The authenticated user must be an active owner, admin or manager.
// @Tags Customers
// @Accept json
// @Produce json
// @Security CookieAuth
// @Param tenantID path int true "Tenant ID"
// @Param request body modeltypes.CreateCustomerRequest true "Customer details"
// @Success 201 {object} CustomerResponse
// @Failure 400 {object} initiallizers.ErrorResponse
// @Failure 401 {object} initiallizers.ErrorResponse
// @Failure 403 {object} initiallizers.ErrorResponse
// @Failure 404 {object} initiallizers.ErrorResponse
// @Failure 500 {object} initiallizers.ErrorResponse
// @Router /tenants/{tenantID}/customers [post]
func CreateCustomer(c *gin.Context) {
	user, tenantID, ok := requireCustomerWriter(c)
	if !ok {
		return
	}

	var req modeltypes.CreateCustomerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, "Invalid input: "+err.Error())
		return
	}

	name := normalizeCustomerName(req.Name)
	if count := utf8.RuneCountInString(name); count < 2 || count > 150 {
		respondError(c, http.StatusBadRequest, "Customer name must be between 2 and 150 characters")
		return
	}
	email := normalizeCustomerEmail(req.Email)
	if email != nil && !isValidCustomerEmail(*email) {
		respondError(c, http.StatusBadRequest, "Invalid email address")
		return
	}

	customer := models.Customer{
		TenantID: tenantID,
		Name:     name,
		Email:    email,
		Phone:    normalizeOptionalCustomerField(req.Phone),
		Address:  normalizeOptionalCustomerField(req.Address),
		Notes:    normalizeOptionalCustomerField(req.Notes),
	}
	if err := initiallizers.DB.Create(&customer).Error; err != nil {
		respondError(c, http.StatusInternalServerError, "Failed to create customer")
		return
	}

	audit.LogFromContext(c, initiallizers.DB, tenantID, user.ID, "customer.created", "customer", &customer.ID, map[string]any{
		"name":  customer.Name,
		"email": customer.Email,
	})

	c.JSON(http.StatusCreated, CustomerResponse{
		Success: true,
		Message: "Customer created successfully.",
		Data:    toCustomerResponse(customer),
	})
}

// UpdateCustomer godoc
// @Summary Update a tenant customer
// @Description Updates a customer belonging to the tenant. Send an empty string to clear optional contact fields.
// @Description The authenticated user must be an active owner, admin or manager.
// @Tags Customers
// @Accept json
// @Produce json
// @Security CookieAuth
// @Param tenantID path int true "Tenant ID"
// @Param customerID path int true "Customer ID"
// @Param request body modeltypes.UpdateCustomerRequest true "Customer fields to update"
// @Success 200 {object} CustomerResponse
// @Failure 400 {object} initiallizers.ErrorResponse
// @Failure 401 {object} initiallizers.ErrorResponse
// @Failure 403 {object} initiallizers.ErrorResponse
// @Failure 404 {object} initiallizers.ErrorResponse
// @Failure 500 {object} initiallizers.ErrorResponse
// @Router /tenants/{tenantID}/customers/{customerID} [patch]
func UpdateCustomer(c *gin.Context) {
	user, tenantID, ok := requireCustomerWriter(c)
	if !ok {
		return
	}
	customerID, ok := parseCustomerID(c)
	if !ok {
		return
	}

	var customer models.Customer
	if err := initiallizers.DB.Where("id = ? AND tenant_id = ?", customerID, tenantID).First(&customer).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			respondError(c, http.StatusNotFound, "Customer not found")
		} else {
			respondError(c, http.StatusInternalServerError, "Failed to fetch customer")
		}
		return
	}

	var req modeltypes.UpdateCustomerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, "Invalid input: "+err.Error())
		return
	}

	updates := map[string]interface{}{}
	if req.Name != nil {
		name := normalizeCustomerName(*req.Name)
		if count := utf8.RuneCountInString(name); count < 2 || count > 150 {
			respondError(c, http.StatusBadRequest, "Customer name must be between 2 and 150 characters")
			return
		}
		updates["name"] = name
	}
	if req.Email != nil {
		email := normalizeCustomerEmail(req.Email)
		if email != nil && !isValidCustomerEmail(*email) {
			respondError(c, http.StatusBadRequest, "Invalid email address")
			return
		}
		updates["email"] = nullableCustomerValue(email)
	}
	if req.Phone != nil {
		updates["phone"] = nullableCustomerValue(normalizeOptionalCustomerField(req.Phone))
	}
	if req.Address != nil {
		updates["address"] = nullableCustomerValue(normalizeOptionalCustomerField(req.Address))
	}
	if req.Notes != nil {
		updates["notes"] = nullableCustomerValue(normalizeOptionalCustomerField(req.Notes))
	}

	if len(updates) == 0 {
		respondError(c, http.StatusBadRequest, "No fields provided for updating")
		return
	}

	if err := initiallizers.DB.Model(&customer).Updates(updates).Error; err != nil {
		respondError(c, http.StatusInternalServerError, "Failed to update customer")
		return
	}

	if err := initiallizers.DB.Where("id = ? AND tenant_id = ?", customerID, tenantID).First(&customer).Error; err != nil {
		respondError(c, http.StatusInternalServerError, "Failed to reload customer")
		return
	}

	changed := make([]string, 0, len(updates))
	for key := range updates {
		changed = append(changed, key)
	}
	audit.LogFromContext(c, initiallizers.DB, tenantID, user.ID, "customer.updated", "customer", &customer.ID, map[string]any{
		"name":           customer.Name,
		"updated_fields": changed,
	})

	c.JSON(http.StatusOK, CustomerResponse{
		Success: true,
		Message: "Customer updated successfully.",
		Data:    toCustomerResponse(customer),
	})
}

func nullableCustomerValue(value *string) interface{} {
	if value == nil {
		return nil
	}
	return *value
}

// ArchiveCustomer godoc
// @Summary Archive a tenant customer
// @Description Archives a customer instead of deleting it so historical orders keep their reference. This is idempotent.
// @Description The authenticated user must be an active owner, admin or manager.
// @Tags Customers
// @Produce json
// @Security CookieAuth
// @Param tenantID path int true "Tenant ID"
// @Param customerID path int true "Customer ID"
// @Success 200 {object} CustomerResponse
// @Failure 400 {object} initiallizers.ErrorResponse
// @Failure 401 {object} initiallizers.ErrorResponse
// @Failure 403 {object} initiallizers.ErrorResponse
// @Failure 404 {object} initiallizers.ErrorResponse
// @Failure 500 {object} initiallizers.ErrorResponse
// @Router /tenants/{tenantID}/customers/{customerID} [delete]
func ArchiveCustomer(c *gin.Context) {
	user, tenantID, ok := requireCustomerWriter(c)
	if !ok {
		return
	}
	customerID, ok := parseCustomerID(c)
	if !ok {
		return
	}

	var customer models.Customer
	if err := initiallizers.DB.Where("id = ? AND tenant_id = ?", customerID, tenantID).First(&customer).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			respondError(c, http.StatusNotFound, "Customer not found")
		} else {
			respondError(c, http.StatusInternalServerError, "Failed to fetch customer")
		}
		return
	}

	wasArchived := customer.ArchivedAt != nil
	if !wasArchived {
		now := time.Now()
		if err := initiallizers.DB.Model(&customer).Update("archived_at", &now).Error; err != nil {
			respondError(c, http.StatusInternalServerError, "Failed to archive customer")
			return
		}
		if err := initiallizers.DB.Where("id = ? AND tenant_id = ?", customerID, tenantID).First(&customer).Error; err != nil {
			respondError(c, http.StatusInternalServerError, "Failed to reload customer")
			return
		}
		audit.LogFromContext(c, initiallizers.DB, tenantID, user.ID, "customer.archived", "customer", &customer.ID, map[string]any{
			"name": customer.Name,
		})
	}

	c.JSON(http.StatusOK, CustomerResponse{
		Success: true,
		Message: "Customer archived successfully.",
		Data:    toCustomerResponse(customer),
	})
}

// RestoreCustomer godoc
// @Summary Restore a tenant customer
// @Description Clears the archive timestamp so the customer can be used on new orders again. This is idempotent.
// @Description The authenticated user must be an active owner, admin or manager.
// @Tags Customers
// @Produce json
// @Security CookieAuth
// @Param tenantID path int true "Tenant ID"
// @Param customerID path int true "Customer ID"
// @Success 200 {object} CustomerResponse
// @Failure 400 {object} initiallizers.ErrorResponse
// @Failure 401 {object} initiallizers.ErrorResponse
// @Failure 403 {object} initiallizers.ErrorResponse
// @Failure 404 {object} initiallizers.ErrorResponse
// @Failure 500 {object} initiallizers.ErrorResponse
// @Router /tenants/{tenantID}/customers/{customerID}/restore [post]
func RestoreCustomer(c *gin.Context) {
	user, tenantID, ok := requireCustomerWriter(c)
	if !ok {
		return
	}
	customerID, ok := parseCustomerID(c)
	if !ok {
		return
	}

	var customer models.Customer
	if err := initiallizers.DB.Where("id = ? AND tenant_id = ?", customerID, tenantID).First(&customer).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			respondError(c, http.StatusNotFound, "Customer not found")
		} else {
			respondError(c, http.StatusInternalServerError, "Failed to fetch customer")
		}
		return
	}

	if customer.ArchivedAt != nil {
		if err := initiallizers.DB.Model(&customer).Updates(map[string]interface{}{"archived_at": nil}).Error; err != nil {
			respondError(c, http.StatusInternalServerError, "Failed to restore customer")
			return
		}
		if err := initiallizers.DB.Where("id = ? AND tenant_id = ?", customerID, tenantID).First(&customer).Error; err != nil {
			respondError(c, http.StatusInternalServerError, "Failed to reload customer")
			return
		}
		audit.LogFromContext(c, initiallizers.DB, tenantID, user.ID, "customer.restored", "customer", &customer.ID, map[string]any{
			"name": customer.Name,
		})
	}

	c.JSON(http.StatusOK, CustomerResponse{
		Success: true,
		Message: "Customer restored successfully.",
		Data:    toCustomerResponse(customer),
	})
}

// ListCustomerOrders godoc
// @Summary List a customer's order history
// @Description Returns paginated orders placed by a tenant customer.
// @Description The authenticated user must be an active member.
// @Tags Customers
// @Produce json
// @Security CookieAuth
// @Param tenantID path int true "Tenant ID"
// @Param customerID path int true "Customer ID"
// @Param page query int false "Page number (default 20)"
// @Param limit query int false "Page size (default 20, max 100)"
// @Success 200 {object} OrderListResponse
// @Failure 400 {object} initiallizers.ErrorResponse
// @Failure 401 {object} initiallizers.ErrorResponse
// @Failure 404 {object} initiallizers.ErrorResponse
// @Failure 500 {object} initiallizers.ErrorResponse
// @Router /tenants/{tenantID}/customers/{customerID}/orders [get]
func ListCustomerOrders(c *gin.Context) {
	_, tenantID, ok := requireCustomerReader(c)
	if !ok {
		return
	}
	customerID, ok := parseCustomerID(c)
	if !ok {
		return
	}

	var customer models.Customer
	if err := initiallizers.DB.Select("id").Where("id = ? AND tenant_id = ?", customerID, tenantID).First(&customer).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			respondError(c, http.StatusNotFound, "Customer not found")
		} else {
			respondError(c, http.StatusInternalServerError, "Failed to fetch customer")
		}
		return
	}

	page, limit, ok := ParsePagination(c, 20, 100)
	if !ok {
		respondError(c, http.StatusBadRequest, "Invalid pagination parameters")
		return
	}

	query := initiallizers.DB.Model(&models.Order{}).
		Where("tenant_id = ? AND customer_id = ?", tenantID, customerID)

	var total int64
	if err := query.Count(&total).Error; err != nil {
		respondError(c, http.StatusInternalServerError, "Failed to count customer orders")
		return
	}

	var orders []models.Order
	if err := preloadOrderItems(query, tenantID).
		Order("created_at DESC").
		Order("id DESC").
		Offset((page - 1) * limit).
		Limit(limit).
		Find(&orders).Error; err != nil {
		respondError(c, http.StatusInternalServerError, "Failed to fetch customer orders")
		return
	}

	c.JSON(http.StatusOK, OrderListResponse{
		Success: true,
		Message: "Customer orders fetched successfully.",
		Data:    orderResponsesWithCustomers(tenantID, orders, false),
		Meta:    PaginationMeta(page, limit, total),
	})
}
