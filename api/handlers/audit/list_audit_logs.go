package audit

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github/johnelipse/orderflow/handlers/tenants"
	"github/johnelipse/orderflow/initiallizers"
	modeltypes "github/johnelipse/orderflow/modelTypes"
	"github/johnelipse/orderflow/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type AuditActorResponse struct {
	ID    uint   `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

type AuditLogResponse struct {
	ID         uint            `json:"id"`
	TenantID   uint            `json:"tenant_id"`
	UserID     *uint           `json:"user_id,omitempty"`
	Actor      *AuditActorResponse `json:"actor,omitempty"`
	Action     string          `json:"action"`
	EntityType string          `json:"entity_type"`
	EntityID   *uint           `json:"entity_id,omitempty"`
	Metadata   json.RawMessage `json:"metadata,omitempty"`
	IPAddress  *string         `json:"ip_address,omitempty"`
	CreatedAt  string          `json:"created_at"`
}

type AuditListResponse struct {
	Success bool                    `json:"success"`
	Data    []AuditLogResponse      `json:"data"`
	Meta    modeltypes.PaginationMeta `json:"meta"`
	Message string                  `json:"message"`
}

func GetAuditLogs(c *gin.Context) {
	user, ok := tenants.CurrentUser(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, initiallizers.ErrorResponse{Success: false, Error: "Unauthorized"})
		return
	}
	tenantID, valid := tenants.ParseResourceID(c.Param("tenantID"))
	if !valid {
		c.JSON(http.StatusBadRequest, initiallizers.ErrorResponse{Success: false, Error: "Invalid tenant ID"})
		return
	}
	membership, err := tenants.FindActiveTenantMembership(user.ID, tenantID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, initiallizers.ErrorResponse{Success: false, Error: "Tenant not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, initiallizers.ErrorResponse{Success: false, Error: "Failed to check tenant access"})
		return
	}
	if membership.Role != models.RoleOwner && membership.Role != models.RoleAdmin && membership.Role != models.RoleManager {
		c.JSON(http.StatusForbidden, initiallizers.ErrorResponse{Success: false, Error: "You do not have permission to view audit logs"})
		return
	}

	page := 1
	limit := 20
	if raw := strings.TrimSpace(c.Query("page")); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil || v < 1 {
			c.JSON(http.StatusBadRequest, initiallizers.ErrorResponse{Success: false, Error: "Invalid page"})
			return
		}
		page = v
	}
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

	query := initiallizers.DB.Model(&models.AuditLog{}).Where("tenant_id = ?", tenantID)
	if action := strings.TrimSpace(c.Query("action")); action != "" {
		query = query.Where("action = ?", action)
	}
	if entityType := strings.TrimSpace(c.Query("entity_type")); entityType != "" {
		query = query.Where("entity_type = ?", entityType)
	}
	if entityIDRaw := strings.TrimSpace(c.Query("entity_id")); entityIDRaw != "" {
		entityID, err := strconv.ParseUint(entityIDRaw, 10, 64)
		if err != nil || entityID == 0 {
			c.JSON(http.StatusBadRequest, initiallizers.ErrorResponse{Success: false, Error: "Invalid entity_id"})
			return
		}
		query = query.Where("entity_id = ?", entityID)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		c.JSON(http.StatusInternalServerError, initiallizers.ErrorResponse{Success: false, Error: "Failed to count audit logs"})
		return
	}

	var logs []models.AuditLog
	if err := query.Preload("User").Order("created_at DESC").Order("id DESC").Offset((page - 1) * limit).Limit(limit).Find(&logs).Error; err != nil {
		c.JSON(http.StatusInternalServerError, initiallizers.ErrorResponse{Success: false, Error: "Failed to fetch audit logs"})
		return
	}

	data := make([]AuditLogResponse, 0, len(logs))
	for _, l := range logs {
		item := AuditLogResponse{
			ID:         l.ID,
			TenantID:   l.TenantID,
			UserID:     l.UserID,
			Action:     l.Action,
			EntityType: l.EntityType,
			EntityID:   l.EntityID,
			Metadata:   l.Metadata,
			IPAddress:  l.IPAddress,
			CreatedAt:  l.CreatedAt.UTC().Format("2006-01-02T15:04:05Z07:00"),
		}
		if l.User != nil {
			item.Actor = &AuditActorResponse{ID: l.User.ID, Name: l.User.Name, Email: l.User.Email}
		}
		data = append(data, item)
	}

	c.JSON(http.StatusOK, AuditListResponse{
		Success: true,
		Message: "Audit logs fetched successfully.",
		Data:    data,
		Meta:    modeltypes.PaginationMeta{Page: page, Limit: limit, Total: total},
	})
}
