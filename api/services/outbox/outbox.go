package outbox

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"sync"
	"time"

	"github/johnelipse/orderflow/models"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const (
	StatusPending    = "pending"
	StatusProcessing = "processing"
	StatusDone       = "done"
	StatusFailed     = "failed"
)

type Handler func(ctx context.Context, db *gorm.DB, event models.OutboxEvent) error

type Config struct {
	PollInterval time.Duration
	BatchSize    int
	MaxAttempts  int
	StaleAfter   time.Duration
}

func (c Config) withDefaults() Config {
	if c.PollInterval <= 0 {
		c.PollInterval = 2 * time.Second
	}
	if c.BatchSize <= 0 {
		c.BatchSize = 20
	}
	if c.MaxAttempts <= 0 {
		c.MaxAttempts = 5
	}
	if c.StaleAfter <= 0 {
		c.StaleAfter = 5 * time.Minute
	}
	return c
}

func Enqueue(db *gorm.DB, tenantID *uint, eventType string, payload any) error {
	if db == nil || eventType == "" {
		return nil
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	now := time.Now().UTC()
	event := models.OutboxEvent{
		TenantID:      tenantID,
		EventType:     eventType,
		Payload:       body,
		Status:        StatusPending,
		NextAttemptAt: now,
		CreatedAt:     now,
		UpdatedAt:     now,
	}
	return db.Create(&event).Error
}

type Worker struct {
	db       *gorm.DB
	cfg      Config
	handlers map[string]Handler
	mu       sync.RWMutex
}

func NewWorker(db *gorm.DB, cfg Config) *Worker {
	return &Worker{
		db:       db,
		cfg:      cfg.withDefaults(),
		handlers: make(map[string]Handler),
	}
}

func (w *Worker) Register(eventType string, handler Handler) {
	if eventType == "" || handler == nil {
		return
	}
	w.mu.Lock()
	w.handlers[eventType] = handler
	w.mu.Unlock()
}

func (w *Worker) Run(ctx context.Context) error {
	w.recoverStale(ctx)
	w.processBatch(ctx)

	ticker := time.NewTicker(w.cfg.PollInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
			w.processBatch(ctx)
		}
	}
}

func (w *Worker) recoverStale(ctx context.Context) {
	now := time.Now().UTC()
	cutoff := now.Add(-w.cfg.StaleAfter)
	err := w.db.WithContext(ctx).
		Model(&models.OutboxEvent{}).
		Where("status = ? AND updated_at < ?", StatusProcessing, cutoff).
		Updates(map[string]any{
			"status":          StatusPending,
			"next_attempt_at": now,
			"updated_at":      now,
		}).Error
	if err != nil {
		log.Printf("outbox: failed to recover stale events: %v", err)
	}
}

func (w *Worker) processBatch(ctx context.Context) {
	if ctx.Err() != nil {
		return
	}
	batchCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	var events []models.OutboxEvent
	err := w.db.WithContext(batchCtx).Transaction(func(tx *gorm.DB) error {
		query := tx.Clauses(clause.Locking{Strength: "UPDATE", Options: "SKIP LOCKED"}).
			Where("status IN ? AND next_attempt_at <= ?", []string{StatusPending, StatusFailed}, time.Now().UTC()).
			Order("next_attempt_at ASC").
			Limit(w.cfg.BatchSize)
		if err := query.Find(&events).Error; err != nil {
			return err
		}
		now := time.Now().UTC()
		for i := range events {
			attempts := events[i].Attempts + 1
			if err := tx.Model(&models.OutboxEvent{}).
				Where("id = ?", events[i].ID).
				Updates(map[string]any{
					"status":          StatusProcessing,
					"attempts":        attempts,
					"updated_at":      now,
					"next_attempt_at": now,
				}).Error; err != nil {
				return err
			}
			events[i].Attempts = attempts
		}
		return nil
	})
	if err != nil {
		log.Printf("outbox: failed to claim events: %v", err)
		return
	}

	for i := range events {
		if batchCtx.Err() != nil {
			return
		}
		w.processEvent(batchCtx, &events[i])
	}
}

func (w *Worker) processEvent(ctx context.Context, event *models.OutboxEvent) {
	w.mu.RLock()
	handler := w.handlers[event.EventType]
	w.mu.RUnlock()

	var processErr error
	if handler == nil {
		processErr = fmt.Errorf("no handler registered for event type %q", event.EventType)
	} else {
		processErr = handler(ctx, w.db.WithContext(ctx), *event)
	}

	now := time.Now().UTC()
	updates := map[string]any{"updated_at": now}
	if processErr == nil {
		updates["status"] = StatusDone
		updates["processed_at"] = now
		updates["last_error"] = nil
	} else {
		message := processErr.Error()
		updates["last_error"] = message
		if event.Attempts >= w.cfg.MaxAttempts {
			updates["status"] = StatusFailed
			log.Printf("outbox: event %d (%s) failed after %d attempts: %s", event.ID, event.EventType, event.Attempts, message)
		} else {
			updates["status"] = StatusPending
			updates["next_attempt_at"] = now.Add(backoff(event.Attempts))
			log.Printf("outbox: event %d (%s) attempt %d failed: %s", event.ID, event.EventType, event.Attempts, message)
		}
	}
	if err := w.db.WithContext(ctx).Model(&models.OutboxEvent{}).Where("id = ?", event.ID).Updates(updates).Error; err != nil {
		log.Printf("outbox: failed to update event %d: %v", event.ID, err)
	}
}

func backoff(attempt int) time.Duration {
	d := time.Second
	for i := 1; i < attempt; i++ {
		d *= 2
		if d >= 30*time.Second {
			return 30 * time.Second
		}
	}
	return d
}
