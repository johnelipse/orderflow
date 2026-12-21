package notifications

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github/johnelipse/orderflow/models"
	"github/johnelipse/orderflow/services/outbox"

	"gorm.io/gorm"
)

type CreateInput struct {
	TenantID      uint   `json:"tenant_id"`
	UserID        uint   `json:"user_id"`
	ActorID       *uint  `json:"actor_id,omitempty"`
	Type          string `json:"type"`
	Title         string `json:"title"`
	Body          string `json:"body"`
	EntityType    string `json:"entity_type,omitempty"`
	EntityID      *uint  `json:"entity_id,omitempty"`
	Metadata      any    `json:"metadata,omitempty"`
	OutboxEventID *uint  `json:"outbox_event_id,omitempty"`
}

type roleNotificationPayload struct {
	TenantID      uint                `json:"tenant_id"`
	Roles         []models.MemberRole `json:"roles"`
	ExcludeUserID uint                `json:"exclude_user_id"`
	Notification  CreateInput         `json:"notification"`
}

type userNotificationPayload struct {
	TenantID      uint        `json:"tenant_id"`
	ExcludeUserID uint        `json:"exclude_user_id"`
	Notification  CreateInput `json:"notification"`
}

type dedupedNotificationPayload struct {
	Notification CreateInput   `json:"notification"`
	Window       time.Duration `json:"window"`
}

type lowStockPayload struct {
	TenantID   uint   `json:"tenant_id"`
	ActorID    *uint  `json:"actor_id,omitempty"`
	ProductIDs []uint `json:"product_ids"`
}

func normalizeEntityType(value string) string {
	return strings.TrimSpace(value)
}

func applyEntityFilters(query *gorm.DB, entityType string, entityID *uint) *gorm.DB {
	entityType = normalizeEntityType(entityType)
	if entityType == "" {
		query = query.Where("entity_type IS NULL")
	} else {
		query = query.Where("entity_type = ?", entityType)
	}
	if entityID == nil {
		query = query.Where("entity_id IS NULL")
	} else {
		query = query.Where("entity_id = ?", *entityID)
	}
	return query
}

func marshalMetadata(metadata any) []byte {
	if metadata == nil {
		return nil
	}
	body, err := json.Marshal(metadata)
	if err != nil {
		return nil
	}
	return body
}

func ensureDeliveryLog(db *gorm.DB, in CreateInput, metadata []byte) error {
	if in.OutboxEventID == nil || in.UserID == 0 {
		return nil
	}
	query := db.Model(&models.NotificationLog{}).
		Where("outbox_event_id = ? AND user_id = ? AND channel = ?", *in.OutboxEventID, in.UserID, "in_app")
	query = applyEntityFilters(query, in.EntityType, in.EntityID)
	var count int64
	if err := query.Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return nil
	}
	now := time.Now().UTC()
	entityType := normalizeEntityType(in.EntityType)
	var entityTypePtr *string
	if entityType != "" {
		entityTypePtr = &entityType
	}
	entry := models.NotificationLog{
		OutboxEventID: in.OutboxEventID,
		TenantID:      in.TenantID,
		UserID:        in.UserID,
		Channel:       "in_app",
		EntityType:    entityTypePtr,
		EntityID:      in.EntityID,
		Recipient:     strconv.FormatUint(uint64(in.UserID), 10),
		Status:        "sent",
		Metadata:      metadata,
		SentAt:        &now,
	}
	return db.Create(&entry).Error
}

// Create writes an in-app notification directly. When OutboxEventID is set it
// is idempotent per event, recipient and entity, which makes worker retries safe.
func Create(db *gorm.DB, in CreateInput) error {
	if in.TenantID == 0 || in.UserID == 0 || strings.TrimSpace(in.Type) == "" || strings.TrimSpace(in.Title) == "" {
		return nil
	}
	metadata := marshalMetadata(in.Metadata)
	if in.OutboxEventID != nil {
		query := db.Model(&models.Notification{}).
			Where("outbox_event_id = ? AND user_id = ?", *in.OutboxEventID, in.UserID)
		query = applyEntityFilters(query, in.EntityType, in.EntityID)
		var count int64
		if err := query.Count(&count).Error; err != nil {
			return err
		}
		if count > 0 {
			return ensureDeliveryLog(db, in, metadata)
		}
	}
	var entityType *string
	if value := normalizeEntityType(in.EntityType); value != "" {
		entityType = &value
	}
	n := models.Notification{
		TenantID:      in.TenantID,
		UserID:        in.UserID,
		OutboxEventID: in.OutboxEventID,
		ActorID:       in.ActorID,
		Type:          strings.TrimSpace(in.Type),
		Title:         strings.TrimSpace(in.Title),
		Body:          strings.TrimSpace(in.Body),
		EntityType:    entityType,
		EntityID:      in.EntityID,
		Metadata:      metadata,
	}
	if err := db.Create(&n).Error; err != nil {
		return err
	}
	return ensureDeliveryLog(db, in, metadata)
}

func CreateIfNoRecentDuplicate(db *gorm.DB, in CreateInput, window time.Duration) error {
	if in.TenantID == 0 || in.UserID == 0 || strings.TrimSpace(in.Type) == "" {
		return nil
	}
	query := db.Model(&models.Notification{}).
		Where("tenant_id = ? AND user_id = ? AND type = ? AND created_at > ?", in.TenantID, in.UserID, strings.TrimSpace(in.Type), time.Now().Add(-window))
	query = applyEntityFilters(query, in.EntityType, in.EntityID)
	var count int64
	if err := query.Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return ensureDeliveryLog(db, in, marshalMetadata(in.Metadata))
	}
	return Create(db, in)
}

func RecordDeliveryFailure(db *gorm.DB, in CreateInput, failure string) error {
	if in.OutboxEventID == nil || in.UserID == 0 {
		return nil
	}
	query := db.Model(&models.NotificationLog{}).
		Where("outbox_event_id = ? AND user_id = ? AND channel = ?", *in.OutboxEventID, in.UserID, "in_app")
	query = applyEntityFilters(query, in.EntityType, in.EntityID)
	var existing models.NotificationLog
	err := query.First(&existing).Error
	message := failure
	if len(message) > 1000 {
		message = message[:1000]
	}
	if err == nil {
		return db.Model(&models.NotificationLog{}).Where("id = ?", existing.ID).Updates(map[string]any{
			"status":  "failed",
			"error":   message,
			"sent_at": nil,
		}).Error
	}
	if err != gorm.ErrRecordNotFound {
		return err
	}
	entityType := normalizeEntityType(in.EntityType)
	var entityTypePtr *string
	if entityType != "" {
		entityTypePtr = &entityType
	}
	entry := models.NotificationLog{
		OutboxEventID: in.OutboxEventID,
		TenantID:      in.TenantID,
		UserID:        in.UserID,
		Channel:       "in_app",
		EntityType:    entityTypePtr,
		EntityID:      in.EntityID,
		Recipient:     strconv.FormatUint(uint64(in.UserID), 10),
		Status:        "failed",
		Error:         &message,
		Metadata:      marshalMetadata(in.Metadata),
	}
	return db.Create(&entry).Error
}

func tenantReference(tenantID uint) *uint {
	if tenantID == 0 {
		return nil
	}
	id := tenantID
	return &id
}

func EnqueueCreate(db *gorm.DB, in CreateInput) error {
	return outbox.Enqueue(db, tenantReference(in.TenantID), "notification.create", in)
}

func EnqueueCreateIfNoRecentDuplicate(db *gorm.DB, in CreateInput, window time.Duration) error {
	return outbox.Enqueue(db, tenantReference(in.TenantID), "notification.create_deduped", dedupedNotificationPayload{
		Notification: in,
		Window:       window,
	})
}

func EnqueueNotifyTenantRoles(db *gorm.DB, tenantID uint, roles []models.MemberRole, excludeUserID uint, in CreateInput) error {
	return outbox.Enqueue(db, tenantReference(tenantID), "notification.roles", roleNotificationPayload{
		TenantID:      tenantID,
		Roles:         roles,
		ExcludeUserID: excludeUserID,
		Notification:  in,
	})
}

func EnqueueNotifyTenantUsers(db *gorm.DB, tenantID uint, excludeUserID uint, in CreateInput) error {
	return outbox.Enqueue(db, tenantReference(tenantID), "notification.users", userNotificationPayload{
		TenantID:      tenantID,
		ExcludeUserID: excludeUserID,
		Notification:  in,
	})
}

func EnqueueCheckAndNotifyLowStock(db *gorm.DB, tenantID uint, actorID *uint, productIDs []uint) error {
	return outbox.Enqueue(db, tenantReference(tenantID), "inventory.low_stock", lowStockPayload{
		TenantID:   tenantID,
		ActorID:    actorID,
		ProductIDs: productIDs,
	})
}

// NotifyTenantRoles keeps the original fire-and-forget API by enqueueing a
// durable job instead of writing notifications inline.
func NotifyTenantRoles(db *gorm.DB, tenantID uint, roles []models.MemberRole, excludeUserID uint, in CreateInput) {
	_ = EnqueueNotifyTenantRoles(db, tenantID, roles, excludeUserID, in)
}

func NotifyTenantUsers(db *gorm.DB, tenantID uint, excludeUserID uint, in CreateInput) {
	_ = EnqueueNotifyTenantUsers(db, tenantID, excludeUserID, in)
}

func CheckAndNotifyLowStock(db *gorm.DB, tenantID uint, actorID *uint, productIDs []uint) {
	_ = EnqueueCheckAndNotifyLowStock(db, tenantID, actorID, productIDs)
}

func decodePayload(event models.OutboxEvent, target any) error {
	if err := json.Unmarshal(event.Payload, target); err != nil {
		return fmt.Errorf("decode %s payload: %w", event.EventType, err)
	}
	return nil
}

func ProcessCreateEvent(ctx context.Context, db *gorm.DB, event models.OutboxEvent) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	var in CreateInput
	if err := decodePayload(event, &in); err != nil {
		return err
	}
	in.OutboxEventID = &event.ID
	return Create(db.WithContext(ctx), in)
}

func ProcessDedupedCreateEvent(ctx context.Context, db *gorm.DB, event models.OutboxEvent) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	var payload dedupedNotificationPayload
	if err := decodePayload(event, &payload); err != nil {
		return err
	}
	payload.Notification.OutboxEventID = &event.ID
	return CreateIfNoRecentDuplicate(db.WithContext(ctx), payload.Notification, payload.Window)
}

func notifyRolesNow(ctx context.Context, db *gorm.DB, tenantID uint, roles []models.MemberRole, excludeUserID uint, in CreateInput, eventID uint) error {
	if tenantID == 0 || len(roles) == 0 {
		return nil
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	roleVals := make([]string, 0, len(roles))
	for _, role := range roles {
		roleVals = append(roleVals, string(role))
	}
	var members []models.TenantMember
	query := db.WithContext(ctx).Where("tenant_id = ? AND status = ? AND role IN ?", tenantID, models.MemberActive, roleVals)
	if excludeUserID > 0 {
		query = query.Where("user_id <> ?", excludeUserID)
	}
	if err := query.Find(&members).Error; err != nil {
		return err
	}
	for _, member := range members {
		delivery := in
		delivery.TenantID = tenantID
		delivery.UserID = member.UserID
		delivery.OutboxEventID = &eventID
		if err := Create(db.WithContext(ctx), delivery); err != nil {
			_ = RecordDeliveryFailure(db.WithContext(ctx), delivery, err.Error())
			return err
		}
	}
	return nil
}

func ProcessRoleEvent(ctx context.Context, db *gorm.DB, event models.OutboxEvent) error {
	var payload roleNotificationPayload
	if err := decodePayload(event, &payload); err != nil {
		return err
	}
	return notifyRolesNow(ctx, db, payload.TenantID, payload.Roles, payload.ExcludeUserID, payload.Notification, event.ID)
}

func notifyUsersNow(ctx context.Context, db *gorm.DB, tenantID uint, excludeUserID uint, in CreateInput, eventID uint) error {
	if tenantID == 0 {
		return nil
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	var members []models.TenantMember
	query := db.WithContext(ctx).Where("tenant_id = ? AND status = ?", tenantID, models.MemberActive)
	if excludeUserID > 0 {
		query = query.Where("user_id <> ?", excludeUserID)
	}
	if err := query.Find(&members).Error; err != nil {
		return err
	}
	for _, member := range members {
		delivery := in
		delivery.TenantID = tenantID
		delivery.UserID = member.UserID
		delivery.OutboxEventID = &eventID
		if err := Create(db.WithContext(ctx), delivery); err != nil {
			_ = RecordDeliveryFailure(db.WithContext(ctx), delivery, err.Error())
			return err
		}
	}
	return nil
}

func ProcessUsersEvent(ctx context.Context, db *gorm.DB, event models.OutboxEvent) error {
	var payload userNotificationPayload
	if err := decodePayload(event, &payload); err != nil {
		return err
	}
	return notifyUsersNow(ctx, db, payload.TenantID, payload.ExcludeUserID, payload.Notification, event.ID)
}

func ProcessLowStockEvent(ctx context.Context, db *gorm.DB, event models.OutboxEvent) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	var payload lowStockPayload
	if err := decodePayload(event, &payload); err != nil {
		return err
	}
	if payload.TenantID == 0 || len(payload.ProductIDs) == 0 {
		return nil
	}
	seen := make(map[uint]struct{}, len(payload.ProductIDs))
	ids := make([]uint, 0, len(payload.ProductIDs))
	for _, id := range payload.ProductIDs {
		if id == 0 {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		ids = append(ids, id)
	}
	if len(ids) == 0 {
		return nil
	}

	var products []models.Product
	if err := db.WithContext(ctx).Where("tenant_id = ? AND id IN ?", payload.TenantID, ids).Find(&products).Error; err != nil {
		return err
	}
	var recipients []models.TenantMember
	err := db.WithContext(ctx).
		Where("tenant_id = ? AND status = ? AND role IN ?", payload.TenantID, models.MemberActive, []string{string(models.RoleOwner), string(models.RoleAdmin), string(models.RoleManager)}).
		Find(&recipients).Error
	if err != nil {
		return err
	}

	for _, product := range products {
		if !product.TrackInventory || product.LowStockThreshold <= 0 {
			continue
		}
		available := product.Quantity - product.Reserved
		if available > product.LowStockThreshold {
			continue
		}
		for _, member := range recipients {
			delivery := CreateInput{
				TenantID:      payload.TenantID,
				UserID:        member.UserID,
				ActorID:       payload.ActorID,
				Type:          "inventory.low_stock",
				Title:         "Low stock alert",
				Body:          fmt.Sprintf("%s (%s) is low on stock (%d available).", product.Name, product.SKU, available),
				EntityType:    "product",
				EntityID:      &product.ID,
				Metadata:      map[string]any{"sku": product.SKU, "available": available, "threshold": product.LowStockThreshold},
				OutboxEventID: &event.ID,
			}
			if err := CreateIfNoRecentDuplicate(db.WithContext(ctx), delivery, 6*time.Hour); err != nil {
				_ = RecordDeliveryFailure(db.WithContext(ctx), delivery, err.Error())
				return err
			}
		}
	}
	return nil
}
