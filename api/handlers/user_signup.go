package handlers

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github/johnelipse/orderflow/auth"
	"github/johnelipse/orderflow/config"
	"github/johnelipse/orderflow/initiallizers"
	modeltypes "github/johnelipse/orderflow/modelTypes"
	"github/johnelipse/orderflow/models"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgconn"
	"golang.org/x/crypto/bcrypt"
)

type SignUpResponse struct {
	Success bool                    `json:"success" example:"true"`
	Data    modeltypes.UserResponse `json:"data"`
	Message string                  `json:"message" example:"Account created successfully."`
}

// SignUpWithToken godoc
// @Summary Create a new user account
// @Description Registers a new user account. The password is hashed with bcrypt.
// @Tags auth
// @Accept json
// @Produce json
// @Param request body modeltypes.CreateUserRequest true "User registration details"
// @Success 201 {object} SignUpResponse
// @Failure 400 {object} initiallizers.ErrorResponse
// @Failure 409 {object} initiallizers.ErrorResponse
// @Failure 500 {object} initiallizers.ErrorResponse
// @Router /auth/register [post]
func SignUpWithToken(c *gin.Context) {
	cfg, err := config.Load()
	if err != nil {
		c.JSON(http.StatusInternalServerError, initiallizers.ErrorResponse{
			Success: false,
			Error:   "Authentication is unavailable",
		})
		return
	}

	var request modeltypes.CreateUserRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, initiallizers.ErrorResponse{
			Success: false,
			Error:   "Invalid input: " + err.Error(),
		})
		return
	}

	hashPassword, err := bcrypt.GenerateFromPassword([]byte(request.Password), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusBadRequest, initiallizers.ErrorResponse{
			Success: false,
			Error:   "Failed to hash the password",
		})
		return
	}

	user := models.User{
		Name:     strings.TrimSpace(request.Name),
		Email:    strings.ToLower(strings.TrimSpace(request.Email)),
		Password: string(hashPassword),
		Image:    request.Image,
	}

	if err := initiallizers.DB.Create(&user).Error; err != nil {
		if isUniqueViolation(err) {
			c.JSON(http.StatusConflict, initiallizers.ErrorResponse{
				Success: false,
				Error:   "User with this email already exists",
			})
			return
		}
		c.JSON(http.StatusInternalServerError, initiallizers.ErrorResponse{
			Success: false,
			Error:   "Failed to create user",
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

	c.JSON(http.StatusCreated, initiallizers.SuccessResponse{
		Success: true,
		Message: "Account created successfully.",
		Data:    toUserResponse(user),
	})
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		return pgErr.Code == "23505"
	}

	message := strings.ToLower(err.Error())
	return strings.Contains(message, "duplicate") || strings.Contains(message, "unique")
}
