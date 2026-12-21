package tenants

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github/johnelipse/orderflow/initiallizers"
	modeltypes "github/johnelipse/orderflow/modelTypes"
	"github/johnelipse/orderflow/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type TenantMembersResponse struct {
	Success bool                              `json:"success" example:"true"`
	Data    []modeltypes.TenantMemberResponse `json:"data"`
	Meta    modeltypes.PaginationMeta         `json:"meta"`
	Message string                            `json:"message" example:"Members fetched successfully."`
}

// GetTenantMembers godoc
// @Summary List tenant members
// @Description Returns members of a tenant. The authenticated user must be an active member.
// @Tags Tenants
// @Produce json
// @Security CookieAuth
// @Param tenantID path int true "Tenant ID"
// @Param page query int false "Page number (default 1)"
// @Param limit query int false "Page size (default 20, max 100)"
// @Param status query string false "Filter by member status (active, pending, removed). Defaults to active."
// @Success 200 {object} TenantMembersResponse
// @Failure 400 {object} initiallizers.ErrorResponse
// @Failure 401 {object} initiallizers.ErrorResponse
// @Failure 404 {object} initiallizers.ErrorResponse
// @Failure 500 {object} initiallizers.ErrorResponse
// @Router /tenants/{tenantID}/members [get]
func GetTenantMembers(c *gin.Context) {
	user, ok := authenticatedUser(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, initiallizers.ErrorResponse{Success: false, Error: "Unauthorized"})
		return
	}

	tenantID, valid := parseTenantID(c.Param("tenantID"))
	if !valid {
		c.JSON(http.StatusBadRequest, initiallizers.ErrorResponse{Success: false, Error: "Invalid tenant ID"})
		return
	}

	if _, err := findActiveMembership(user.ID, tenantID); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, initiallizers.ErrorResponse{Success: false, Error: "Tenant not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, initiallizers.ErrorResponse{Success: false, Error: "Failed to check tenant access"})
		return
	}

	page := 1
	if raw := strings.TrimSpace(c.Query("page")); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil || v < 1 {
			c.JSON(http.StatusBadRequest, initiallizers.ErrorResponse{Success: false, Error: "Invalid page"})
			return
		}
		page = v
	}
	limit := 20
	if raw := strings.TrimSpace(c.Query("limit")); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil || v < 1 {
			c.JSON(http.StatusBadRequest, initiallizers.ErrorResponse{Success: false, Error: "Invalid limit"})
			return
		}
		if v > 100 {
			v = 100
		}
		limit = v
	}

	status := strings.ToLower(strings.TrimSpace(c.DefaultQuery("status", "active")))
	switch status {
	case "active", "pending", "removed", "all":
	default:
		c.JSON(http.StatusBadRequest, initiallizers.ErrorResponse{Success: false, Error: "Invalid status filter"})
		return
	}

	base := initiallizers.DB.Model(&models.TenantMember{}).Where("tenant_id = ?", tenantID)
	if status != "all" {
		base = base.Where("status = ?", status)
	}

	var total int64
	if err := base.Count(&total).Error; err != nil {
		c.JSON(http.StatusInternalServerError, initiallizers.ErrorResponse{Success: false, Error: "Failed to count members"})
		return
	}

	var members []models.TenantMember
	q := initiallizers.DB.Preload("User").Where("tenant_id = ?", tenantID)
	if status != "all" {
		q = q.Where("status = ?", status)
	}
	if err := q.Order("tenant_members.created_at ASC").Offset((page - 1) * limit).Limit(limit).Find(&members).Error; err != nil {
		c.JSON(http.StatusInternalServerError, initiallizers.ErrorResponse{Success: false, Error: "Failed to fetch members"})
		return
	}

	data := make([]modeltypes.TenantMemberResponse, 0, len(members))
	for _, member := range members {
		if member.User.ID == 0 {
			continue
		}
		data = append(data, toTenantMemberResponse(member))
	}

	c.JSON(http.StatusOK, TenantMembersResponse{
		Success: true,
		Message: "Members fetched successfully.",
		Data:    data,
		Meta:    modeltypes.PaginationMeta{Page: page, Limit: limit, Total: total},
	})
}
