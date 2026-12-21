package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"net/http"
	"strings"
	"time"

	"github/johnelipse/orderflow/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

const tokenByteLength = 32

// CookieConfig describes the browser cookie used to carry a session token.
type CookieConfig struct {
	Name     string
	Secure   bool
	Domain   string
	SameSite string
}

func (cfg CookieConfig) sameSite() http.SameSite {
	switch strings.ToLower(strings.TrimSpace(cfg.SameSite)) {
	case "strict":
		return http.SameSiteStrictMode
	case "none":
		return http.SameSiteNoneMode
	default:
		return http.SameSiteLaxMode
	}
}

// GenerateToken returns a cryptographically random, URL-safe session token.
// The raw token is sent to the browser once; only its hash is stored in the DB.
func GenerateToken() (string, error) {
	raw := make([]byte, tokenByteLength)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(raw), nil
}

// HashToken hashes a raw session token for storage and lookup.
// Session tokens use SHA-256 rather than bcrypt: they are high-entropy random
// values, so a fast one-way hash is appropriate and avoids bcrypt's per-request
// cost. Passwords continue to use bcrypt.
func HashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

// CreateSession creates a new server-side session and returns the raw token.
func CreateSession(db *gorm.DB, userID uint, ttl time.Duration, userAgent, ipAddress *string) (*models.Session, string, error) {
	token, err := GenerateToken()
	if err != nil {
		return nil, "", err
	}

	now := time.Now()
	session := models.Session{
		UserID:    userID,
		TokenHash: HashToken(token),
		ExpiresAt: now.Add(ttl),
		UserAgent: userAgent,
		IPAddress: ipAddress,
		CreatedAt: now,
	}
	if err := db.Create(&session).Error; err != nil {
		return nil, "", err
	}

	return &session, token, nil
}

// FindActiveSession returns a session only when it exists, is not revoked, and
// has not expired.
func FindActiveSession(db *gorm.DB, token string, now time.Time) (*models.Session, error) {
	if strings.TrimSpace(token) == "" {
		return nil, gorm.ErrRecordNotFound
	}

	var session models.Session
	err := db.Where(
		"token_hash = ? AND revoked_at IS NULL AND expires_at > ?",
		HashToken(token),
		now,
	).First(&session).Error
	if err != nil {
		return nil, err
	}
	return &session, nil
}

// RevokeSession marks a session as revoked. It is safe to call when the token
// is missing or already revoked.
func RevokeSession(db *gorm.DB, token string, now time.Time) error {
	if strings.TrimSpace(token) == "" {
		return nil
	}
	return db.Model(&models.Session{}).
		Where("token_hash = ? AND revoked_at IS NULL", HashToken(token)).
		Update("revoked_at", now).Error
}

// CleanupExpiredSessions removes old session rows for one user.
func CleanupExpiredSessions(db *gorm.DB, userID uint, now time.Time) {
	db.Where("user_id = ? AND expires_at <= ?", userID, now).Delete(&models.Session{})
}

// SetSessionCookie writes the raw token into an HttpOnly cookie.
func SetSessionCookie(c *gin.Context, cfg CookieConfig, token string, ttl time.Duration) {
	http.SetCookie(c.Writer, &http.Cookie{
		Name:     cfg.Name,
		Value:    token,
		Path:     "/",
		Domain:   cfg.Domain,
		MaxAge:   int(ttl.Seconds()),
		Expires:  time.Now().Add(ttl),
		HttpOnly: true,
		Secure:   cfg.Secure,
		SameSite: cfg.sameSite(),
	})
}

// ClearSessionCookie removes the session cookie from the browser.
func ClearSessionCookie(c *gin.Context, cfg CookieConfig) {
	http.SetCookie(c.Writer, &http.Cookie{
		Name:     cfg.Name,
		Value:    "",
		Path:     "/",
		Domain:   cfg.Domain,
		MaxAge:   -1,
		Expires:  time.Unix(1, 0),
		HttpOnly: true,
		Secure:   cfg.Secure,
		SameSite: cfg.sameSite(),
	})
}
