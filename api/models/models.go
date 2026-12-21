package models

import (
	"encoding/json"
	"time"
)

// ENUMS / CUSTOM TYPES

type TenantStatus string
type MemberRole string
type MemberStatus string
type InvitationStatus string
type ProductStatus string
type OrderStatus string
type PaymentStatus string
type StockMovementType string
type ReservationStatus string

const (
	TenantActive    TenantStatus = "active"
	TenantSuspended TenantStatus = "suspended"

	RoleOwner   MemberRole = "owner"
	RoleAdmin   MemberRole = "admin"
	RoleManager MemberRole = "manager"
	RoleStaff   MemberRole = "staff"

	MemberActive  MemberStatus = "active"
	MemberPending MemberStatus = "pending"
	MemberRemoved MemberStatus = "removed"

	InvitationPending  InvitationStatus = "pending"
	InvitationAccepted InvitationStatus = "accepted"
	InvitationExpired  InvitationStatus = "expired"
	InvitationRevoked  InvitationStatus = "revoked"

	ProductActive   ProductStatus = "active"
	ProductDraft    ProductStatus = "draft"
	ProductArchived ProductStatus = "archived"

	OrderPending    OrderStatus = "pending"
	OrderConfirmed  OrderStatus = "confirmed"
	OrderProcessing OrderStatus = "processing"
	OrderCompleted  OrderStatus = "completed"
	OrderCancelled  OrderStatus = "cancelled"

	PaymentUnpaid   PaymentStatus = "unpaid"
	PaymentPaid     PaymentStatus = "paid"
	PaymentPartial  PaymentStatus = "partial"
	PaymentRefunded PaymentStatus = "refunded"

	MovementStockIn    StockMovementType = "stock_in"
	MovementStockOut   StockMovementType = "stock_out"
	MovementAdjustment StockMovementType = "adjustment"
	MovementReturn     StockMovementType = "return"

	ReservationActive    ReservationStatus = "active"
	ReservationReleased  ReservationStatus = "released"
	ReservationFulfilled ReservationStatus = "fulfilled"
)

//authentication models//

type User struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	Name      string         `json:"name"`
	Email     string         `gorm:"uniqueIndex" json:"email"`
	Password  string         `json:"-"`
	Image     *string        `json:"image"`
	CreatedAt time.Time      `json:"createdAt"`
	UpdatedAt time.Time      `json:"updatedAt"`
	Sessions  []Session      `gorm:"foreignKey:UserID" json:"-"`
	Tenants   []TenantMember `gorm:"foreignKey:UserID" json:"tenants"`
}

type Session struct {
	ID         uint       `gorm:"primaryKey" json:"id"`
	UserID     uint       `gorm:"not null;index" json:"user_id"`
	TokenHash  string     `gorm:"not null;uniqueIndex" json:"-"`
	ExpiresAt  time.Time  `gorm:"not null;index" json:"expires_at"`
	LastSeenAt *time.Time `json:"last_seen_at"`
	RevokedAt  *time.Time `json:"revoked_at"`
	UserAgent  *string    `json:"user_agent"`
	IPAddress  *string    `json:"ip_address"`
	CreatedAt  time.Time  `json:"created_at"`
	User       User       `gorm:"foreignKey:UserID" json:"-"`
}

// TENANTS / BUSINESSES / MEMBERSHIPS

type Tenant struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	Name      string         `json:"name"`
	Slug      string         `gorm:"not null;uniqueIndex" json:"slug"`
	Status    TenantStatus   `json:"status"`
	Currency  string         `json:"currency"`
	Timezone  string         `json:"timezone"`
	CreatedBy string         `json:"created_by"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	Members   []TenantMember `gorm:"foreignKey:TenantID" json:"members"`
}

type TenantMember struct {
	ID        uint         `gorm:"primaryKey" json:"id"`
	TenantID  uint         `gorm:"not null;uniqueIndex:idx_tenant_user" json:"tenant_id"`
	UserID    uint         `gorm:"not null;uniqueIndex:idx_tenant_user" json:"user_id"`
	Role      MemberRole   `json:"role"`
	Status    MemberStatus `json:"status"`
	Tenant    Tenant       `gorm:"foreignKey:TenantID" json:"tenant"`
	User      User         `gorm:"foreignKey:UserID" json:"user"`
	JoinedAt  *time.Time   `json:"joined_at"`
	CreatedAt time.Time    `json:"created_at"`
	UpdatedAt time.Time    `json:"updated_at"`
}

type Invitation struct {
	ID         uint             `gorm:"primaryKey" json:"id"`
	TenantID   uint             `gorm:"not null;index" json:"tenant_id"`
	Email      string           `gorm:"not null;index" json:"email"`
	Role       MemberRole       `json:"role"`
	TokenHash  string           `gorm:"not null;uniqueIndex" json:"-"`
	Status     InvitationStatus `gorm:"not null;index" json:"status"`
	InvitedBy  string           `json:"invited_by"`
	ExpiresAt  time.Time        `gorm:"not null;index" json:"expires_at"`
	AcceptedAt *time.Time       `json:"accepted_at"`
	CreatedAt  time.Time        `json:"created_at"`
}

// PRODUCT CATEGORIES

type Category struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	TenantID    uint      `gorm:"not null;uniqueIndex:idx_tenant_category_name" json:"tenant_id"`
	Name        string    `gorm:"not null;uniqueIndex:idx_tenant_category_name" json:"name"`
	Description *string   `json:"description"`
	ParentID    *uint     `gorm:"index" json:"parent_id"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// PRODUCTS

type Product struct {
	ID                uint          `gorm:"primaryKey" json:"id"`
	TenantID          uint          `gorm:"not null;uniqueIndex:idx_tenant_sku" json:"tenant_id"`
	CategoryID        *uint         `gorm:"index" json:"category_id"`
	Name              string        `gorm:"not null" json:"name"`
	Description       *string       `json:"description"`
	SKU               string        `gorm:"not null;uniqueIndex:idx_tenant_sku" json:"sku"`
	PriceMinor        int64         `gorm:"not null" json:"price_minor"`
	CostPriceMinor    *int64        `json:"cost_price_minor"`
	TrackInventory    bool          `gorm:"not null" json:"track_inventory"`
	LowStockThreshold int64         `gorm:"not null" json:"low_stock_threshold"`
	Quantity          int64         `gorm:"not null;default:0" json:"quantity"`
	Reserved          int64         `gorm:"default:0" json:"reserved"`
	Status            ProductStatus `gorm:"not null;default:active" json:"status"`
	CreatedAt         time.Time     `json:"created_at"`
	UpdatedAt         time.Time     `json:"updated_at"`
}

type ProductVariant struct {
	ID         uint            `gorm:"primaryKey" json:"id"`
	TenantID   string          `json:"tenant_id"`
	ProductID  string          `json:"product_id"`
	Name       string          `json:"name"`
	SKU        string          `json:"sku"`
	Barcode    *string         `json:"barcode"`
	Price      *int64          `json:"price"`
	Attributes json.RawMessage `json:"attributes"`
	CreatedAt  time.Time       `json:"created_at"`
	UpdatedAt  time.Time       `json:"updated_at"`
}

type ProductImage struct {
	ID        uint      ` gorm:"primaryKey" json:"id"`
	TenantID  string    `json:"tenant_id"`
	ProductID string    `json:"product_id"`
	ImageURL  string    `json:"image_url"`
	AltText   *string   `json:"alt_text"`
	Position  int       `json:"position"`
	CreatedAt time.Time `json:"created_at"`
}

// INVENTORY / STOCK MANAGEMENT

type Inventory struct {
	ID                uint      `gorm:"primaryKey" json:"id"`
	TenantID          uint      `gorm:"not null;index" json:"tenant_id"`
	ProductID         *uint     `gorm:"index" json:"product_id"`
	VariantID         *string   `json:"variant_id"`
	Quantity          int64     `gorm:"not null;default:0" json:"quantity"`
	Reserved          int64     `gorm:"default:0" json:"reserved"`
	ReorderLevel      int64     `gorm:"default:0" json:"reorder_level"`
	TrackInventory    bool      `gorm:"not null;default:true" json:"track_inventory"`
	LowStockThreshold int64     `gorm:"not null;default:5" json:"low_stock_threshold"`
	UpdatedAt         time.Time `json:"updated_at"`
}

type StockMovement struct {
	ID          uint              `gorm:"primaryKey" json:"id"`
	TenantID    uint              `gorm:"not null;index" json:"tenant_id"`
	ProductID   *uint             `gorm:"index" json:"product_id"`
	VariantID   *string           `json:"variant_id"`
	Type        StockMovementType `json:"type"`
	Quantity    int64             `json:"quantity"`
	ReferenceID *string           `json:"reference_id"`
	Reason      *string           `json:"reason"`
	CreatedBy   string            `json:"created_by"`
	CreatedAt   time.Time         `json:"created_at"`
}

type StockReservation struct {
	ID        uint              `gorm:"primaryKey" json:"id"`
	TenantID  string            `json:"tenant_id"`
	OrderID   string            `json:"order_id"`
	ProductID string            `json:"product_id"`
	VariantID *string           `json:"variant_id"`
	Quantity  int64             `json:"quantity"`
	Status    ReservationStatus `json:"status"`
	ExpiresAt *time.Time        `json:"expires_at"`
	CreatedAt time.Time         `json:"created_at"`
	UpdatedAt time.Time         `json:"updated_at"`
}

// CUSTOMERS

type Customer struct {
	ID         uint       `gorm:"primaryKey" json:"id"`
	TenantID   uint       `gorm:"not null;index;index:idx_customers_tenant_name,priority:1" json:"tenant_id"`
	Name       string     `gorm:"not null;index:idx_customers_tenant_name,priority:2" json:"name"`
	Email      *string    `gorm:"index" json:"email"`
	Phone      *string    `gorm:"index" json:"phone"`
	Address    *string    `json:"address"`
	Notes      *string    `json:"notes"`
	ArchivedAt *time.Time `gorm:"index" json:"archived_at"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
}

// ORDERS

type Order struct {
	ID             uint                 `gorm:"primaryKey" json:"id"`
	TenantID       uint                 `gorm:"not null;index;uniqueIndex:idx_tenant_order_number" json:"tenant_id"`
	CustomerID     *uint                `json:"customer_id"`
	OrderNumber    string               `gorm:"not null;uniqueIndex:idx_tenant_order_number" json:"order_number"`
	Status         OrderStatus          `json:"status"`
	PaymentStatus  PaymentStatus        `json:"payment_status"`
	Currency       string               `json:"currency"`
	Subtotal       int64                `json:"subtotal"`
	DiscountAmount int64                `json:"discount_amount"`
	TaxAmount      int64                `json:"tax_amount"`
	TotalAmount    int64                `json:"total_amount"`
	Notes          *string              `json:"notes"`
	CreatedBy      uint                 `json:"created_by"`
	CreatedAt      time.Time            `json:"created_at"`
	UpdatedAt      time.Time            `json:"updated_at"`
	Items          []OrderItem          `gorm:"foreignKey:OrderID" json:"-"`
	History        []OrderStatusHistory `gorm:"foreignKey:OrderID" json:"-"`
}

type OrderItem struct {
	ID             uint      `gorm:"primaryKey" json:"id"`
	TenantID       uint      `gorm:"not null;index" json:"tenant_id"`
	OrderID        uint      `gorm:"not null;index" json:"order_id"`
	ProductID      *uint     `gorm:"index" json:"product_id"`
	VariantID      *string   `json:"variant_id"`
	ProductName    string    `json:"product_name"`
	SKU            string    `json:"sku"`
	Quantity       int64     `json:"quantity"`
	UnitPrice      int64     `json:"unit_price"`
	DiscountAmount int64     `json:"discount_amount"`
	TotalPrice     int64     `json:"total_price"`
	CreatedAt      time.Time `json:"created_at"`
}

type OrderStatusHistory struct {
	ID        uint         `gorm:"primaryKey" json:"id"`
	TenantID  uint         `gorm:"not null;index" json:"tenant_id"`
	OrderID   uint         `gorm:"not null;index" json:"order_id"`
	OldStatus *OrderStatus `json:"old_status"`
	NewStatus OrderStatus  `json:"new_status"`
	ChangedBy uint         `json:"changed_by"`
	Comment   *string      `json:"comment"`
	CreatedAt time.Time    `json:"created_at"`
}

// AUDIT LOGS

type AuditLog struct {
	ID         uint            `gorm:"primaryKey" json:"id"`
	TenantID   uint            `gorm:"not null;index" json:"tenant_id"`
	UserID     *uint           `gorm:"index" json:"user_id"`
	Action     string          `gorm:"not null;index;size:100" json:"action"`
	EntityType string          `gorm:"not null;index;size:50" json:"entity_type"`
	EntityID   *uint           `gorm:"index" json:"entity_id"`
	Metadata   json.RawMessage `gorm:"type:jsonb" json:"metadata,omitempty"`
	IPAddress  *string         `gorm:"size:64" json:"ip_address,omitempty"`
	CreatedAt  time.Time       `gorm:"index" json:"created_at"`
	User       *User           `gorm:"foreignKey:UserID" json:"user,omitempty"`
}

// OUTBOX EVENTS / BACKGROUND PROCESSING

type OutboxEvent struct {
	ID            uint            `gorm:"primaryKey" json:"id"`
	TenantID      *uint           `gorm:"index" json:"tenant_id,omitempty"`
	EventType     string          `gorm:"not null;index;size:120" json:"event_type"`
	Payload       json.RawMessage `gorm:"type:jsonb;not null" json:"payload"`
	Status        string          `gorm:"not null;index;size:20" json:"status"`
	Attempts      int             `gorm:"not null;default:0" json:"attempts"`
	NextAttemptAt time.Time       `gorm:"not null;index" json:"next_attempt_at"`
	ProcessedAt   *time.Time      `json:"processed_at,omitempty"`
	LastError     *string         `gorm:"type:text" json:"last_error,omitempty"`
	CreatedAt     time.Time       `json:"created_at"`
	UpdatedAt     time.Time       `json:"updated_at"`
}

type Notification struct {
	ID            uint            `gorm:"primaryKey" json:"id"`
	TenantID      uint            `gorm:"not null;index" json:"tenant_id"`
	UserID        uint            `gorm:"not null;index;uniqueIndex:idx_notifications_outbox_delivery,priority:2" json:"user_id"`
	OutboxEventID *uint           `gorm:"index;uniqueIndex:idx_notifications_outbox_delivery,priority:1" json:"outbox_event_id,omitempty"`
	ActorID       *uint           `gorm:"index" json:"actor_id,omitempty"`
	Type          string          `gorm:"not null;index;size:80" json:"type"`
	Title         string          `gorm:"not null;size:200" json:"title"`
	Body          string          `gorm:"not null;size:500" json:"body"`
	EntityType    *string         `gorm:"size:50;uniqueIndex:idx_notifications_outbox_delivery,priority:3" json:"entity_type,omitempty"`
	EntityID      *uint           `gorm:"uniqueIndex:idx_notifications_outbox_delivery,priority:4" json:"entity_id,omitempty"`
	Metadata      json.RawMessage `gorm:"type:jsonb" json:"metadata,omitempty"`
	ReadAt        *time.Time      `gorm:"index" json:"read_at,omitempty"`
	CreatedAt     time.Time       `gorm:"index" json:"created_at"`
}

type NotificationLog struct {
	ID            uint            `gorm:"primaryKey" json:"id"`
	OutboxEventID *uint           `gorm:"index;uniqueIndex:idx_notification_log_delivery,priority:1" json:"outbox_event_id,omitempty"`
	TenantID      uint            `gorm:"not null;index" json:"tenant_id"`
	UserID        uint            `gorm:"not null;index;uniqueIndex:idx_notification_log_delivery,priority:2" json:"user_id"`
	Channel       string          `gorm:"not null;size:30;uniqueIndex:idx_notification_log_delivery,priority:3" json:"channel"`
	EntityType    *string         `gorm:"size:50;uniqueIndex:idx_notification_log_delivery,priority:4" json:"entity_type,omitempty"`
	EntityID      *uint           `gorm:"uniqueIndex:idx_notification_log_delivery,priority:5" json:"entity_id,omitempty"`
	Recipient     string          `gorm:"size:255" json:"recipient"`
	Status        string          `gorm:"not null;size:30" json:"status"`
	Error         *string         `gorm:"type:text" json:"error,omitempty"`
	Metadata      json.RawMessage `gorm:"type:jsonb" json:"metadata,omitempty"`
	SentAt        *time.Time      `json:"sent_at,omitempty"`
	CreatedAt     time.Time       `gorm:"index" json:"created_at"`
}

// IDEMPOTENCY

type IdempotencyKey struct {
	ID          uint            `gorm:"primaryKey" json:"id"`
	TenantID    uint            `gorm:"not null;index;uniqueIndex:idx_idempotency_tenant_key,priority:1" json:"tenant_id"`
	UserID      uint            `gorm:"not null;index" json:"user_id"`
	Key         string          `gorm:"not null;size:255;uniqueIndex:idx_idempotency_tenant_key,priority:2" json:"key"`
	RequestHash string          `gorm:"not null;size:64" json:"request_hash"`
	Response    json.RawMessage `json:"response"`
	StatusCode  int             `json:"status_code"`
	ExpiresAt   time.Time       `gorm:"not null;index" json:"expires_at"`
	CreatedAt   time.Time       `json:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at"`
}
