package notifications

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github/johnelipse/orderflow/handlers/tenants"
	"github/johnelipse/orderflow/initiallizers"
	modeltypes "github/johnelipse/orderflow/modelTypes"
	"github/johnelipse/orderflow/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type NotificationResponse struct {
	ID         uint            `json:"id"`
	TenantID   uint            `json:"tenant_id"`
	Type       string          `json:"type"`
	Title      string          `json:"title"`
	Body       string          `json:"body"`
	EntityType *string         `json:"entity_type,omitempty"`
	EntityID   *uint           `json:"entity_id,omitempty"`
	Metadata   json.RawMessage `json:"metadata,omitempty"`
	ReadAt     *string         `json:"read_at,omitempty"`
	CreatedAt  string          `json:"created_at"`
}

type ListNotificationsResponse struct {
	Success     bool                     `json:"success"`
	Data        []NotificationResponse   `json:"data"`
	Meta        modeltypes.PaginationMeta `json:"meta"`
	UnreadCount int64                    `json:"unread_count"`
	Message     string                   `json:"message"`
}

func GetNotifications(c *gin.Context) {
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
	if _, err := tenants.FindActiveTenantMembership(user.ID, tenantID); err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, initiallizers.ErrorResponse{Success: false, Error: "Tenant not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, initiallizers.ErrorResponse{Success: false, Error: "Failed to check tenant access"})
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

	base := initiallizers.DB.Model(&models.Notification{}).Where("tenant_id = ? AND user_id = ?", tenantID, user.ID)
	query := base
	if strings.EqualFold(strings.TrimSpace(c.Query("unread_only")), "true") {
		query = query.Where("read_at IS NULL")
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		c.JSON(http.StatusInternalServerError, initiallizers.ErrorResponse{Success: false, Error: "Failed to count notifications"})
		return
	}
	var unreadCount int64
	if err := initiallizers.DB.Model(&models.Notification{}).Where("tenant_id = ? AND user_id = ? AND read_at IS NULL", tenantID, user.ID).Count(&unreadCount).Error; err != nil {
		c.JSON(http.StatusInternalServerError, initiallizers.ErrorResponse{Success: false, Error: "Failed to count unread notifications"})
		return
	}

	var rows []models.Notification
	if err := query.Order("created_at DESC").Order("id DESC").Offset((page - 1) * limit).Limit(limit).Find(&rows).Error; err != nil {
		c.JSON(http.StatusInternalServerError, initiallizers.ErrorResponse{Success: false, Error: "Failed to fetch notifications"})
		return
	}

	data := make([]NotificationResponse, 0, len(rows))
	for _, n := range rows {
		var readAt *string
		if n.ReadAt != nil {
			s := n.ReadAt.UTC().Format(time.RFC3339)
			readAt = &s
		}
		data = append(data, NotificationResponse{
			ID:         n.ID,
			TenantID:   n.TenantID,
			Type:       n.Type,
			Title:      n.Title,
			Body:       n.Body,
			EntityType: n.EntityType,
			EntityID:   n.EntityID,
			Metadata:   n.Metadata,
			ReadAt:     readAt,
			CreatedAt:  n.CreatedAt.UTC().Format(time.RFC3339),
		})
	}

	c.JSON(http.StatusOK, ListNotificationsResponse{
		Success:     true,
		Message:     "Notifications fetched successfully.",
		Data:        data,
		Meta:        modeltypes.PaginationMeta{Page: page, Limit: limit, Total: total},
		UnreadCount: unreadCount,
	})
}

func MarkNotificationRead(c *gin.Context) {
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
	if _, err := tenants.FindActiveTenantMembership(user.ID, tenantID); err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, initiallizers.ErrorResponse{Success: false, Error: "Tenant not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, initiallizers.ErrorResponse{Success: false, Error: "Failed to check tenant access"})
		return
	}
	notificationID, valid := tenants.ParseResourceID(c.Param("notificationID"))
	if !valid {
		c.JSON(http.StatusBadRequest, initiallizers.ErrorResponse{Success: false, Error: "Invalid notification ID"})
		return
	}

	now := time.Now()
	res := initiallizers.DB.Model(&models.Notification{}).
		Where("id = ? AND tenant_id = ? AND user_id = ? AND read_at IS NULL", notificationID, tenantID, user.ID).
		Update("read_at", now)
	if res.Error != nil {
		c.JSON(http.StatusInternalServerError, initiallizers.ErrorResponse{Success: false, Error: "Failed to mark notification as read"})
		return
	}
	// If it wasn't unread, ensure it exists for this user.
	if res.RowsAffected == 0 {
		var count int64
		if err := initiallizers.DB.Model(&models.Notification{}).Where("id = ? AND tenant_id = ? AND user_id = ?", notificationID, tenantID, user.ID).Count(&count).Error; err != nil || count == 0 {
			c.JSON(http.StatusNotFound, initiallizers.ErrorResponse{Success: false, Error: "Notification not found"})
			return
		}
	}

	c.JSON(http.StatusOK, initiallizers.SuccessResponse{Success: true, Message: "Notification marked as read."})
}

func MarkAllNotificationsRead(c *gin.Context) {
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
	if _, err := tenants.FindActiveTenantMembership(user.ID, tenantID); err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, initiallizers.ErrorResponse{Success: false, Error: "Tenant not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, initiallizers.ErrorResponse{Success: false, Error: "Failed to check tenant access"})
		return
	}

	now := time.Now()
	if err := initiallizers.DB.Model(&models.Notification{}).
		Where("tenant_id = ? AND user_id = ? AND read_at IS NULL", tenantID, user.ID).
		Update("read_at", now).Error; err != nil {
		c.JSON(http.StatusInternalServerError, initiallizers.ErrorResponse{Success: false, Error: "Failed to mark notifications as read"})
		return
	}

	c.JSON(http.StatusOK, initiallizers.SuccessResponse{Success: true, Message: "All notifications marked as read."})
}

func GetUnreadCount(c *gin.Context) {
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
	if _, err := tenants.FindActiveTenantMembership(user.ID, tenantID); err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, initiallizers.ErrorResponse{Success: false, Error: "Tenant not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, initiallizers.ErrorResponse{Success: false, Error: "Failed to check tenant access"})
		return
	}
	var unreadCount int64
	if err := initiallizers.DB.Model(&models.Notification{}).Where("tenant_id = ? AND user_id = ? AND read_at IS NULL", tenantID, user.ID).Count(&unreadCount).Error; err != nil {
		c.JSON(http.StatusInternalServerError, initiallizers.ErrorResponse{Success: false, Error: "Failed to count unread notifications"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Unread count fetched successfully.", "data": gin.H{"unread_count": unreadCount}})
}
