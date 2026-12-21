package handlers

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github/johnelipse/orderflow/initiallizers"
	modeltypes "github/johnelipse/orderflow/modelTypes"
	"github/johnelipse/orderflow/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

const idempotencyKeyTTL = 24 * time.Hour

var idempotencyKeyPattern = regexp.MustCompile(`^[A-Za-z0-9._:-]{8,255}$`)

func parseIdempotencyKey(c *gin.Context) (string, bool) {
	key := strings.TrimSpace(c.GetHeader("Idempotency-Key"))
	if key == "" {
		respondError(c, http.StatusBadRequest, "Idempotency-Key header is required")
		return "", false
	}
	if !idempotencyKeyPattern.MatchString(key) {
		respondError(c, http.StatusBadRequest, "Invalid Idempotency-Key header")
		return "", false
	}
	return key, true
}

func hashOrderRequest(req modeltypes.CreateOrderRequest) (string, error) {
	body, err := json.Marshal(req)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(body)
	return hex.EncodeToString(sum[:]), nil
}

func loadIdempotencyRecord(tenantID uint, key string) (*models.IdempotencyKey, error) {
	var record models.IdempotencyKey
	err := initiallizers.DB.Where("tenant_id = ? AND key = ?", tenantID, key).First(&record).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &record, nil
}

func deleteIdempotencyRecord(tenantID uint, key string) error {
	return initiallizers.DB.Where("tenant_id = ? AND key = ?", tenantID, key).Delete(&models.IdempotencyKey{}).Error
}

func isDuplicateKeyError(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return true
	}
	return strings.Contains(strings.ToLower(err.Error()), "duplicate key")
}

func replayIdempotencyResponse(c *gin.Context, record *models.IdempotencyKey) bool {
	if record.StatusCode > 0 && len(record.Response) > 0 {
		c.Data(record.StatusCode, "application/json", record.Response)
		return true
	}
	respondError(c, http.StatusConflict, "A request with this Idempotency-Key is still being processed. Retry shortly.")
	return true
}

// claimOrderIdempotency validates and reserves an idempotency key before any order side effects.
// It writes a replayed or conflict response itself and returns false when the caller should stop.
func claimOrderIdempotency(c *gin.Context, tenantID uint, userID uint, req modeltypes.CreateOrderRequest) (*models.IdempotencyKey, bool) {
	key, ok := parseIdempotencyKey(c)
	if !ok {
		return nil, false
	}
	requestHash, err := hashOrderRequest(req)
	if err != nil {
		respondError(c, http.StatusInternalServerError, "Failed to process idempotency key")
		return nil, false
	}

	existing, err := loadIdempotencyRecord(tenantID, key)
	if err != nil {
		respondError(c, http.StatusInternalServerError, "Failed to check idempotency key")
		return nil, false
	}
	if existing != nil {
		if time.Now().After(existing.ExpiresAt) {
			if err := deleteIdempotencyRecord(tenantID, key); err != nil {
				respondError(c, http.StatusInternalServerError, "Failed to refresh idempotency key")
				return nil, false
			}
		} else {
			if existing.RequestHash != requestHash {
				respondError(c, http.StatusConflict, "Idempotency-Key was used with a different request payload")
				return nil, false
			}
			replayIdempotencyResponse(c, existing)
			return nil, false
		}
	}

	record := &models.IdempotencyKey{
		TenantID:    tenantID,
		UserID:      userID,
		Key:         key,
		RequestHash: requestHash,
		ExpiresAt:   time.Now().Add(idempotencyKeyTTL),
	}
	if err := initiallizers.DB.Create(record).Error; err != nil {
		if isDuplicateKeyError(err) {
			// Another request claimed the key first. Replay its result if it is the same request.
			existing, loadErr := loadIdempotencyRecord(tenantID, key)
			if loadErr != nil {
				respondError(c, http.StatusInternalServerError, "Failed to check idempotency key")
				return nil, false
			}
			if existing == nil || existing.RequestHash != requestHash {
				respondError(c, http.StatusConflict, "Idempotency-Key was used with a different request payload")
				return nil, false
			}
			replayIdempotencyResponse(c, existing)
			return nil, false
		}
		respondError(c, http.StatusInternalServerError, "Failed to reserve idempotency key")
		return nil, false
	}
	return record, true
}

func storeIdempotencyResponse(record *models.IdempotencyKey, status int, payload any) {
	body, err := json.Marshal(payload)
	if err != nil {
		return
	}
	_ = initiallizers.DB.Model(&models.IdempotencyKey{}).Where("id = ?", record.ID).Updates(map[string]any{
		"status_code": status,
		"response":    body,
	}).Error
}
