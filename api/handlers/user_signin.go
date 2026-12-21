package handlers

import (
	"net/http"
	"strings"
	"time"

	"github/johnelipse/orderflow/auth"
	"github/johnelipse/orderflow/config"
	"github/johnelipse/orderflow/initiallizers"
	modeltypes "github/johnelipse/orderflow/modelTypes"
	"github/johnelipse/orderflow/models"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

type SignInResponse struct {
	Success bool                    `json:"success" example:"true"`
	Message string                  `json:"message" example:"Signed in successfully."`
	Data    modeltypes.UserResponse `json:"data"`
}

// LoginWithToken godoc
// @Summary Login to your user account
// @Description Verifies the email and password and starts a server-side session.
// @Description The raw session token is sent only as an HttpOnly cookie.
// @Tags auth
// @Accept json
// @Produce json
// @Param request body modeltypes.LoginUserRequest true "User login details"
// @Success 200 {object} SignInResponse
// @Failure 400 {object} initiallizers.ErrorResponse
// @Failure 401 {object} initiallizers.ErrorResponse
// @Failure 500 {object} initiallizers.ErrorResponse
// @Router /auth/login [post]
func LoginWithToken(c *gin.Context) {
	cfg, err := config.Load()
	if err != nil {
		c.JSON(http.StatusInternalServerError, initiallizers.ErrorResponse{
			Success: false,
			Error:   "Authentication is unavailable",
		})
		return
	}

	var req modeltypes.LoginUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, initiallizers.ErrorResponse{
			Success: false,
			Error:   "Invalid input: " + err.Error(),
		})
		return
	}

	var user models.User
	result := initiallizers.DB.
		Where("LOWER(email) = ?", strings.ToLower(strings.TrimSpace(req.Email))).
		First(&user)
	if result.Error != nil {
		c.JSON(http.StatusUnauthorized, initiallizers.ErrorResponse{
			Success: false,
			Error:   "Invalid email or password",
		})
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		c.JSON(http.StatusUnauthorized, initiallizers.ErrorResponse{
			Success: false,
			Error:   "Invalid email or password",
		})
		return
	}

	// Auto-accept pending invitations so invited users land in their workspace by default.
	_ = autoAcceptPendingInvitations(user)

	now := time.Now()
	auth.CleanupExpiredSessions(initiallizers.DB, user.ID, now)

	userAgent := c.Request.UserAgent()
	ipAddress := c.ClientIP()
	_, token, err := auth.CreateSession(
		initiallizers.DB,
		user.ID,
		cfg.SessionTTL,
		&userAgent,
		&ipAddress,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, initiallizers.ErrorResponse{
			Success: false,
			Error:   "Failed to create session",
		})
		return
	}

	auth.SetSessionCookie(c, auth.CookieConfig{
		Name:     cfg.SessionCookieName,
		Secure:   cfg.CookieSecure,
		Domain:   cfg.CookieDomain,
		SameSite: cfg.CookieSameSite,
	}, token, cfg.SessionTTL)

	c.JSON(http.StatusOK, initiallizers.SuccessResponse{
		Success: true,
		Message: "Login successful.",
		Data:    toUserResponse(user),
	})
}
