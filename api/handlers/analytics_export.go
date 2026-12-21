package handlers

import (
	"encoding/csv"
	"fmt"
	"log"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"github/johnelipse/orderflow/handlers/tenants"
	"github/johnelipse/orderflow/initiallizers"
	"github/johnelipse/orderflow/models"
	"github/johnelipse/orderflow/services/audit"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type analyticsReportRange struct {
	startDate string
	endDate   string
	start     time.Time
	end       time.Time
	hasStart  bool
	hasEnd    bool
}

func parseAnalyticsReportRange(c *gin.Context) (analyticsReportRange, bool) {
	r := analyticsReportRange{
		startDate: strings.TrimSpace(c.Query("start_date")),
		endDate:   strings.TrimSpace(c.Query("end_date")),
	}
	if r.startDate != "" {
		parsed, err := time.Parse("2006-01-02", r.startDate)
		if err != nil {
			respondError(c, http.StatusBadRequest, "Invalid start_date; expected YYYY-MM-DD")
			return r, false
		}
		r.start = parsed
		r.hasStart = true
	}
	if r.endDate != "" {
		parsed, err := time.Parse("2006-01-02", r.endDate)
		if err != nil {
			respondError(c, http.StatusBadRequest, "Invalid end_date; expected YYYY-MM-DD")
			return r, false
		}
		r.end = parsed
		r.hasEnd = true
	}
	if r.hasStart && r.hasEnd && r.end.Before(r.start) {
		respondError(c, http.StatusBadRequest, "end_date must be on or after start_date")
		return r, false
	}
	return r, true
}

func (r analyticsReportRange) applyToOrders(query *gorm.DB, column string) *gorm.DB {
	if r.hasStart {
		query = query.Where(column+" >= ?", r.start)
	}
	if r.hasEnd {
		query = query.Where(column+" < ?", r.end.AddDate(0, 0, 1))
	}
	return query
}

func (r analyticsReportRange) metadata(report string) map[string]any {
	meta := map[string]any{"report": report}
	if r.startDate != "" {
		meta["start_date"] = r.startDate
	}
	if r.endDate != "" {
		meta["end_date"] = r.endDate
	}
	return meta
}

func loadExportTenant(tenantID uint) (models.Tenant, error) {
	var tenant models.Tenant
	err := initiallizers.DB.Where("id = ?", tenantID).First(&tenant).Error
	return tenant, err
}

func exportFileSlug(slug string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(strings.TrimSpace(slug)) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' || r == '_' {
			b.WriteRune(r)
		}
	}
	if b.Len() == 0 {
		return "workspace"
	}
	return b.String()
}

func exportFilename(tenant models.Tenant, kind string, r analyticsReportRange) string {
	parts := []string{"orderflow", exportFileSlug(tenant.Slug), kind}
	if r.startDate != "" {
		parts = append(parts, "from-"+r.startDate)
	}
	if r.endDate != "" {
		parts = append(parts, "to-"+r.endDate)
	}
	return strings.Join(parts, "-") + ".csv"
}

func openCSVExport(c *gin.Context, tenant models.Tenant, kind string, r analyticsReportRange, header []string) *csv.Writer {
	c.Header("Content-Type", "text/csv; charset=utf-8")
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", exportFilename(tenant, kind, r)))
	c.Header("Cache-Control", "no-store")
	c.Header("X-Content-Type-Options", "nosniff")
	c.Status(http.StatusOK)
	// UTF-8 BOM keeps non-ASCII names readable when opened directly in Excel.
	_, _ = c.Writer.Write([]byte{0xEF, 0xBB, 0xBF})
	writer := csv.NewWriter(c.Writer)
	_ = writer.Write(header)
	return writer
}

func finishCSVExport(writer *csv.Writer) {
	writer.Flush()
}

// csvText guards text cells against spreadsheet formula injection.
func csvText(value string) string {
	if value == "" {
		return value
	}
	switch value[0] {
	case '=', '+', '-', '@', '\t', '\r':
		return "'" + value
	}
	return value
}

func logReportExport(c *gin.Context, tenantID uint, report string, r analyticsReportRange, extra map[string]any) {
	meta := r.metadata(report)
	for key, value := range extra {
		meta[key] = value
	}
	user, _ := tenants.CurrentUser(c)
	var userID uint
	if user.ID > 0 {
		userID = user.ID
	}
	audit.LogFromContext(c, initiallizers.DB, tenantID, userID, "report.exported", "report", nil, meta)
}

// ExportSalesCSV godoc
// @Summary Export completed sales summary as CSV
// @Description Downloads daily sales aggregated by date and currency for completed orders.
// @Description Monetary columns are integer minor units. gross_sales_minor is order subtotal before discounts, discounts_minor is the order-level discount, tax_minor is order tax, net_sales_minor is the stored order total, and average_order_value_minor is net_sales_minor divided by completed_orders.
// @Tags Analytics
// @Produce text/csv
// @Security CookieAuth
// @Param tenantID path int true "Tenant ID"
// @Param start_date query string false "Start date (YYYY-MM-DD, UTC)"
// @Param end_date query string false "End date (YYYY-MM-DD, UTC, inclusive)"
// @Success 200 {file} file
// @Failure 400 {object} initiallizers.ErrorResponse
// @Failure 401 {object} initiallizers.ErrorResponse
// @Failure 403 {object} initiallizers.ErrorResponse
// @Failure 404 {object} initiallizers.ErrorResponse
// @Router /tenants/{tenantID}/analytics/export/sales [get]
func ExportSalesCSV(c *gin.Context) {
	tenantID, ok := analyticsReader(c)
	if !ok {
		return
	}
	r, ok := parseAnalyticsReportRange(c)
	if !ok {
		return
	}
	tenant, err := loadExportTenant(tenantID)
	if err != nil {
		respondError(c, http.StatusNotFound, "Tenant not found")
		return
	}

	type salesKey struct {
		day      string
		currency string
	}
	type salesAgg struct {
		orders    int64
		gross     int64
		discounts int64
		tax       int64
		net       int64
	}
	aggregates := make(map[salesKey]*salesAgg)

	query := initiallizers.DB.Model(&models.Order{}).
		Where("tenant_id = ? AND status = ?", tenantID, models.OrderCompleted)
	query = r.applyToOrders(query, "created_at")
	rows, err := query.
		Select("created_at, currency, subtotal, discount_amount, tax_amount, total_amount").
		Order("created_at ASC").
		Rows()
	if err != nil {
		respondError(c, http.StatusInternalServerError, "Failed to fetch sales report")
		return
	}
	for rows.Next() {
		var createdAt time.Time
		var currency string
		var subtotal, discount, tax, total int64
		if err := rows.Scan(&createdAt, &currency, &subtotal, &discount, &tax, &total); err != nil {
			_ = rows.Close()
			respondError(c, http.StatusInternalServerError, "Failed to read sales report")
			return
		}
		key := salesKey{day: createdAt.Format("2006-01-02"), currency: currency}
		agg, exists := aggregates[key]
		if !exists {
			agg = &salesAgg{}
			aggregates[key] = agg
		}
		agg.orders++
		agg.gross += subtotal
		agg.discounts += discount
		agg.tax += tax
		agg.net += total
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		respondError(c, http.StatusInternalServerError, "Failed to read sales report")
		return
	}
	_ = rows.Close()

	keys := make([]salesKey, 0, len(aggregates))
	for key := range aggregates {
		keys = append(keys, key)
	}
	sort.Slice(keys, func(i, j int) bool {
		if keys[i].day == keys[j].day {
			return keys[i].currency < keys[j].currency
		}
		return keys[i].day < keys[j].day
	})

	logReportExport(c, tenantID, "sales", r, nil)

	writer := openCSVExport(c, tenant, "sales", r, []string{
		"date", "currency", "completed_orders", "gross_sales_minor", "discounts_minor", "tax_minor", "net_sales_minor", "average_order_value_minor",
	})
	for _, key := range keys {
		agg := aggregates[key]
		avg := "0.00"
		if agg.orders > 0 {
			avg = strconv.FormatFloat(float64(agg.net)/float64(agg.orders), 'f', 2, 64)
		}
		_ = writer.Write([]string{
			key.day,
			csvText(key.currency),
			strconv.FormatInt(agg.orders, 10),
			strconv.FormatInt(agg.gross, 10),
			strconv.FormatInt(agg.discounts, 10),
			strconv.FormatInt(agg.tax, 10),
			strconv.FormatInt(agg.net, 10),
			avg,
		})
	}
	finishCSVExport(writer)
}

// ExportOrdersCSV godoc
// @Summary Export orders as CSV
// @Description Downloads one row per order in the date range. Monetary columns are integer minor units. gross_sales_minor is the order subtotal before discounts, discounts_minor is the order-level discount, tax_minor is order tax and net_sales_minor is the stored order total.
// @Tags Analytics
// @Produce text/csv
// @Security CookieAuth
// @Param tenantID path int true "Tenant ID"
// @Param start_date query string false "Start date (YYYY-MM-DD, UTC)"
// @Param end_date query string false "End date (YYYY-MM-DD, UTC, inclusive)"
// @Param status query string false "Optional order status filter"
// @Success 200 {file} file
// @Failure 400 {object} initiallizers.ErrorResponse
// @Failure 401 {object} initiallizers.ErrorResponse
// @Failure 403 {object} initiallizers.ErrorResponse
// @Failure 404 {object} initiallizers.ErrorResponse
// @Router /tenants/{tenantID}/analytics/export/orders [get]
func ExportOrdersCSV(c *gin.Context) {
	tenantID, ok := analyticsReader(c)
	if !ok {
		return
	}
	r, ok := parseAnalyticsReportRange(c)
	if !ok {
		return
	}
	status := strings.ToLower(strings.TrimSpace(c.Query("status")))
	if status != "" {
		switch models.OrderStatus(status) {
		case models.OrderPending, models.OrderConfirmed, models.OrderProcessing, models.OrderCompleted, models.OrderCancelled:
		default:
			respondError(c, http.StatusBadRequest, "Invalid status filter")
			return
		}
	}
	tenant, err := loadExportTenant(tenantID)
	if err != nil {
		respondError(c, http.StatusNotFound, "Tenant not found")
		return
	}

	query := initiallizers.DB.Table("orders AS o").
		Select("o.order_number, o.created_at, COALESCE(c.name, '') AS customer_name, o.status, o.payment_status, o.currency, o.subtotal, o.discount_amount, o.tax_amount, o.total_amount, COALESCE(o.notes, '') AS notes").
		Joins("LEFT JOIN customers c ON c.id = o.customer_id AND c.tenant_id = o.tenant_id").
		Where("o.tenant_id = ?", tenantID)
	if r.hasStart {
		query = query.Where("o.created_at >= ?", r.start)
	}
	if r.hasEnd {
		query = query.Where("o.created_at < ?", r.end.AddDate(0, 0, 1))
	}
	if status != "" {
		query = query.Where("o.status = ?", status)
	}
	rows, err := query.Order("o.created_at ASC, o.id ASC").Rows()
	if err != nil {
		respondError(c, http.StatusInternalServerError, "Failed to fetch orders report")
		return
	}
	defer rows.Close()

	extra := map[string]any{}
	if status != "" {
		extra["status"] = status
	}
	logReportExport(c, tenantID, "orders", r, extra)

	writer := openCSVExport(c, tenant, "orders", r, []string{
		"order_number", "created_at_utc", "customer", "status", "payment_status", "currency", "gross_sales_minor", "discounts_minor", "tax_minor", "net_sales_minor", "notes",
	})
	for rows.Next() {
		var orderNumber, customerName, orderStatus, paymentStatus, currency, notes string
		var createdAt time.Time
		var subtotal, discount, tax, total int64
		if err := rows.Scan(&orderNumber, &createdAt, &customerName, &orderStatus, &paymentStatus, &currency, &subtotal, &discount, &tax, &total, &notes); err != nil {
			log.Printf("orders csv export scan error: %v", err)
			c.Abort()
			return
		}
		_ = writer.Write([]string{
			csvText(orderNumber),
			createdAt.UTC().Format(time.RFC3339),
			csvText(customerName),
			csvText(orderStatus),
			csvText(paymentStatus),
			csvText(currency),
			strconv.FormatInt(subtotal, 10),
			strconv.FormatInt(discount, 10),
			strconv.FormatInt(tax, 10),
			strconv.FormatInt(total, 10),
			csvText(notes),
		})
	}
	if err := rows.Err(); err != nil {
		log.Printf("orders csv export rows error: %v", err)
		c.Abort()
		return
	}
	finishCSVExport(writer)
}

// ExportProductsCSV godoc
// @Summary Export product performance as CSV
// @Description Downloads units sold and item revenue for products sold on completed orders in the date range, grouped by product and order currency.
// @Description Units and revenue are aggregated from order item snapshots. item_revenue_minor is the sum of line totals after line-level discounts, in integer minor units.
// @Tags Analytics
// @Produce text/csv
// @Security CookieAuth
// @Param tenantID path int true "Tenant ID"
// @Param start_date query string false "Start date (YYYY-MM-DD, UTC)"
// @Param end_date query string false "End date (YYYY-MM-DD, UTC, inclusive)"
// @Success 200 {file} file
// @Failure 400 {object} initiallizers.ErrorResponse
// @Failure 401 {object} initiallizers.ErrorResponse
// @Failure 403 {object} initiallizers.ErrorResponse
// @Failure 404 {object} initiallizers.ErrorResponse
// @Router /tenants/{tenantID}/analytics/export/products [get]
func ExportProductsCSV(c *gin.Context) {
	tenantID, ok := analyticsReader(c)
	if !ok {
		return
	}
	r, ok := parseAnalyticsReportRange(c)
	if !ok {
		return
	}
	tenant, err := loadExportTenant(tenantID)
	if err != nil {
		respondError(c, http.StatusNotFound, "Tenant not found")
		return
	}

	type productRow struct {
		ProductName string `gorm:"column:product_name"`
		SKU         string `gorm:"column:sku"`
		Currency    string `gorm:"column:currency"`
		UnitsSold   int64  `gorm:"column:units_sold"`
		Revenue     int64  `gorm:"column:revenue"`
	}
	query := initiallizers.DB.Table("order_items AS oi").
		Select("COALESCE(p.name, MAX(oi.product_name)) AS product_name, COALESCE(p.sku, MAX(oi.sku)) AS sku, o.currency AS currency, SUM(oi.quantity) AS units_sold, SUM(oi.total_price) AS revenue").
		Joins("JOIN orders AS o ON o.id = oi.order_id AND o.tenant_id = oi.tenant_id").
		Joins("LEFT JOIN products AS p ON p.id = oi.product_id AND p.tenant_id = oi.tenant_id").
		Where("oi.tenant_id = ? AND o.status = ? AND oi.product_id IS NOT NULL", tenantID, models.OrderCompleted)
	if r.hasStart {
		query = query.Where("o.created_at >= ?", r.start)
	}
	if r.hasEnd {
		query = query.Where("o.created_at < ?", r.end.AddDate(0, 0, 1))
	}

	var results []productRow
	if err := query.
		Group("oi.product_id, p.name, p.sku, o.currency").
		Order("units_sold DESC, product_name ASC, o.currency ASC").
		Scan(&results).Error; err != nil {
		respondError(c, http.StatusInternalServerError, "Failed to fetch products report")
		return
	}

	logReportExport(c, tenantID, "products", r, nil)

	writer := openCSVExport(c, tenant, "products", r, []string{
		"product_name", "sku", "currency", "units_sold", "item_revenue_minor",
	})
	for _, row := range results {
		_ = writer.Write([]string{
			csvText(row.ProductName),
			csvText(row.SKU),
			csvText(row.Currency),
			strconv.FormatInt(row.UnitsSold, 10),
			strconv.FormatInt(row.Revenue, 10),
		})
	}
	finishCSVExport(writer)
}
