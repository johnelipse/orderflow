package audit

import (
	"encoding/json"
	"strings"

	"github/johnelipse/orderflow/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func Log(db *gorm.DB, tenantID uint, userID uint, action, entityType string, entityID *uint, metadata any, ip string) error {
	var metaBytes []byte
	if metadata != nil {
		b, err := json.Marshal(metadata)
		if err == nil {
			metaBytes = b
		}
	}

	var uid *uint
	if userID > 0 {
		uid = &userID
	}
	var ipPtr *string
	ip = strings.TrimSpace(ip)
	if ip != "" {
		ipPtr = &ip
	}

	entry := models.AuditLog{
		TenantID:   tenantID,
		UserID:     uid,
		Action:     action,
		EntityType: entityType,
		EntityID:   entityID,
		Metadata:   metaBytes,
		IPAddress:  ipPtr,
	}
	return db.Create(&entry).Error
}

func LogFromContext(c *gin.Context, db *gorm.DB, tenantID uint, userID uint, action, entityType string, entityID *uint, metadata any) {
	_ = Log(db, tenantID, userID, action, entityType, entityID, metadata, c.ClientIP())
}
