package middlewares

import (
	"errors"
	"net/http"
	"time"

	"github/johnelipse/orderflow/auth"
	"github/johnelipse/orderflow/config"
	"github/johnelipse/orderflow/initiallizers"
	"github/johnelipse/orderflow/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

const (
	contextUserKey    = "user"
	contextSessionKey = "session"
)

// RequireSession validates the opaque session cookie and loads the current
// user and session into the request context.
func RequireSession(c *gin.Context) {
	cfg, err := config.Load()
	if err != nil {
		c.AbortWithStatusJSON(http.StatusInternalServerError, initiallizers.ErrorResponse{
			Success: false,
			Error:   "Authentication is unavailable",
		})
		return
	}

	cookieCfg := auth.CookieConfig{
		Name:     cfg.SessionCookieName,
		Secure:   cfg.CookieSecure,
		Domain:   cfg.CookieDomain,
		SameSite: cfg.CookieSameSite,
	}

	token, err := c.Cookie(cfg.SessionCookieName)
	if err != nil || token == "" {
		auth.ClearSessionCookie(c, cookieCfg)
		c.AbortWithStatusJSON(http.StatusUnauthorized, initiallizers.ErrorResponse{
			Success: false,
			Error:   "Unauthorized - no active session",
		})
		return
	}

	now := time.Now()
	session, err := auth.FindActiveSession(initiallizers.DB, token, now)
	if err != nil {
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			c.AbortWithStatusJSON(http.StatusInternalServerError, initiallizers.ErrorResponse{
				Success: false,
				Error:   "Could not validate the session",
			})
			return
		}

		auth.ClearSessionCookie(c, cookieCfg)
		c.AbortWithStatusJSON(http.StatusUnauthorized, initiallizers.ErrorResponse{
			Success: false,
			Error:   "Unauthorized - session expired or revoked",
		})
		return
	}

	var user models.User
	if err := initiallizers.DB.First(&user, "id = ?", session.UserID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			auth.ClearSessionCookie(c, cookieCfg)
			c.AbortWithStatusJSON(http.StatusUnauthorized, initiallizers.ErrorResponse{
				Success: false,
				Error:   "Unauthorized - user no longer exists",
			})
			return
		}

		c.AbortWithStatusJSON(http.StatusInternalServerError, initiallizers.ErrorResponse{
			Success: false,
			Error:   "Could not load the current user",
		})
		return
	}

	// Avoid a database write on every request while still keeping a useful
	// last-seen timestamp.
	if session.LastSeenAt == nil || now.Sub(*session.LastSeenAt) >= 5*time.Minute {
		initiallizers.DB.Model(&models.Session{}).
			Where("id = ?", session.ID).
			Update("last_seen_at", now)
	}

	c.Set(contextUserKey, user)
	c.Set(contextSessionKey, *session)
	c.Next()
}

// CurrentUser returns the authenticated user set by RequireSession.
func CurrentUser(c *gin.Context) (models.User, bool) {
	value, exists := c.Get(contextUserKey)
	if !exists {
		return models.User{}, false
	}
	user, ok := value.(models.User)
	return user, ok
}

// CurrentSession returns the authenticated session set by RequireSession.
func CurrentSession(c *gin.Context) (models.Session, bool) {
	value, exists := c.Get(contextSessionKey)
	if !exists {
		return models.Session{}, false
	}
	session, ok := value.(models.Session)
	return session, ok
}
