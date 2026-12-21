package handlers

import (
	"net/http"
	"time"

	"github/johnelipse/orderflow/auth"
	"github/johnelipse/orderflow/config"
	"github/johnelipse/orderflow/initiallizers"
	modeltypes "github/johnelipse/orderflow/modelTypes"

	"github/johnelipse/orderflow/midlewares"

	"github.com/gin-gonic/gin"
)

type MeResponse struct {
	Success bool                    `json:"success" example:"true"`
	Data    modeltypes.UserResponse `json:"data"`
	Message string                  `json:"message" example:"Current user fetched successfully."`
}

// Me godoc
// @Summary Get the current user
// @Description Returns the account attached to the current session cookie.
// @Tags auth
// @Produce json
// @Security CookieAuth
// @Success 200 {object} MeResponse
// @Failure 401 {object} initiallizers.ErrorResponse
// @Failure 500 {object} initiallizers.ErrorResponse
// @Router /auth/me [get]
func Me(c *gin.Context) {
	user, ok := middlewares.CurrentUser(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, initiallizers.ErrorResponse{
			Success: false,
			Error:   "Unauthorized",
		})
		return
	}

	c.JSON(http.StatusOK, initiallizers.SuccessResponse{
		Success: true,
		Message: "Current user fetched successfully.",
		Data:    toUserResponse(user),
	})
}

// Logout godoc
// @Summary Log out the current session
// @Description Revokes the current server-side session and clears the session cookie.
// @Tags auth
// @Produce json
// @Security CookieAuth
// @Success 200 {object} initiallizers.SuccessResponse
// @Failure 500 {object} initiallizers.ErrorResponse
// @Router /auth/logout [post]
func Logout(c *gin.Context) {
	cfg, err := config.Load()
	if err != nil {
		c.JSON(http.StatusInternalServerError, initiallizers.ErrorResponse{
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

	if token, err := c.Cookie(cfg.SessionCookieName); err == nil {
		if err := auth.RevokeSession(initiallizers.DB, token, time.Now()); err != nil {
			c.JSON(http.StatusInternalServerError, initiallizers.ErrorResponse{
				Success: false,
				Error:   "Failed to revoke the session",
			})
			return
		}
	}

	auth.ClearSessionCookie(c, cookieCfg)
	c.JSON(http.StatusOK, initiallizers.SuccessResponse{
		Success: true,
		Message: "Logged out successfully.",
	})
}
