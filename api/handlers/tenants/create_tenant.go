package tenants

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github/johnelipse/orderflow/initiallizers"
	modeltypes "github/johnelipse/orderflow/modelTypes"
	"github/johnelipse/orderflow/models"

	"github.com/gin-gonic/gin"
	"github.com/gosimple/slug"
	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"
)

var errSlugTaken = errors.New("tenant slug already exists")

func GenerateSlug(name string) string {
	return slug.Make(name)
}

type TenantResponse struct {
	Success bool                            `json:"success" example:"true"`
	Data    modeltypes.CreateTenantResponse `json:"data"`
	Message string                          `json:"message" example:"Tenant created successfully."`
}

// CreateTenant godoc
// @Summary Create a tenant
// @Description Creates a tenant for the authenticated user and makes them its owner.
// @Tags Tenants
// @Accept json
// @Produce json
// @Security CookieAuth
// @Param request body modeltypes.CreateTenantRequest true "Tenant details"
// @Success 201 {object} TenantResponse
// @Failure 400 {object} initiallizers.ErrorResponse
// @Failure 401 {object} initiallizers.ErrorResponse
// @Failure 409 {object} initiallizers.ErrorResponse
// @Failure 500 {object} initiallizers.ErrorResponse
// @Router /tenants [post]
func CreateTenant(c *gin.Context) {
	user, ok := authenticatedUser(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, initiallizers.ErrorResponse{
			Success: false,
			Error:   "Unauthorized",
		})
		return
	}

	var req modeltypes.CreateTenantRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, initiallizers.ErrorResponse{
			Success: false,
			Error:   "Invalid input: " + err.Error(),
		})
		return
	}

	name := strings.TrimSpace(req.Name)
	if len(name) < 2 || len(name) > 100 {
		c.JSON(http.StatusBadRequest, initiallizers.ErrorResponse{
			Success: false,
			Error:   "Tenant name must be between 2 and 100 characters",
		})
		return
	}

	currencyInput := req.Currency
	if strings.TrimSpace(currencyInput) == "" {
		currencyInput = defaultCurrency
	}
	currency, err := normalizeCurrency(currencyInput)
	if err != nil {
		c.JSON(http.StatusBadRequest, initiallizers.ErrorResponse{
			Success: false,
			Error:   err.Error(),
		})
		return
	}

	timezoneInput := req.Timezone
	if strings.TrimSpace(timezoneInput) == "" {
		timezoneInput = defaultTimezone
	}
	timezone, err := normalizeTimezone(timezoneInput)
	if err != nil {
		c.JSON(http.StatusBadRequest, initiallizers.ErrorResponse{
			Success: false,
			Error:   err.Error(),
		})
		return
	}

	var tenant models.Tenant
	err = initiallizers.DB.Transaction(func(tx *gorm.DB) error {
		var existing int64
		if err := tx.Model(&models.Tenant{}).
			Where("slug = ?", GenerateSlug(strings.TrimSpace(req.Name))).
			Count(&existing).Error; err != nil {
			return err
		}
		if existing > 0 {
			return errSlugTaken
		}

		tenant = models.Tenant{
			Name:      name,
			Slug:      GenerateSlug(strings.TrimSpace(req.Name)),
			Status:    models.TenantActive,
			Currency:  currency,
			Timezone:  timezone,
			CreatedBy: strconv.FormatUint(uint64(user.ID), 10),
		}
		if err := tx.Create(&tenant).Error; err != nil {
			return err
		}

		joinedAt := time.Now()
		membership := models.TenantMember{
			TenantID: tenant.ID,
			UserID:   user.ID,
			Role:     models.RoleOwner,
			Status:   models.MemberActive,
			JoinedAt: &joinedAt,
		}
		return tx.Create(&membership).Error
	})
	if err != nil {
		if errors.Is(err, errSlugTaken) || isUniqueViolation(err) {
			c.JSON(http.StatusConflict, initiallizers.ErrorResponse{
				Success: false,
				Error:   "A tenant with this slug already exists",
			})
			return
		}
		c.JSON(http.StatusInternalServerError, initiallizers.ErrorResponse{
			Success: false,
			Error:   "Failed to create tenant",
		})
		return
	}

	c.JSON(http.StatusCreated, initiallizers.SuccessResponse{
		Success: true,
		Message: "Tenant created successfully.",
		Data: modeltypes.CreateTenantResponse{
			TenantID: tenant.ID,
			Name:     tenant.Name,
			Slug:     tenant.Slug,
			Currency: tenant.Currency,
			Timezone: tenant.Timezone,
			Status:   modeltypes.TenantStatus(tenant.Status),
			Role:     modeltypes.RoleOwner,
		},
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
