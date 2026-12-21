package tenants

import (
	"strconv"
	"strings"

	"github/johnelipse/orderflow/initiallizers"
	"github/johnelipse/orderflow/midlewares"
	"github/johnelipse/orderflow/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func authenticatedUser(c *gin.Context) (models.User, bool) {
	return middlewares.CurrentUser(c)
}

func parseTenantID(raw string) (uint, bool) {
	id, err := strconv.ParseUint(strings.TrimSpace(raw), 10, 64)
	if err != nil || id == 0 {
		return 0, false
	}
	return uint(id), true
}

func parseMemberID(raw string) (uint, bool) {
	return parseTenantID(raw)
}

func findMembership(userID, tenantID uint) (*models.TenantMember, error) {
	var member models.TenantMember
	err := initiallizers.DB.
		Where("tenant_id = ? AND user_id = ?", tenantID, userID).
		First(&member).Error
	if err != nil {
		return nil, err
	}
	return &member, nil
}

func findActiveMembership(userID, tenantID uint) (*models.TenantMember, error) {
	member, err := findMembership(userID, tenantID)
	if err != nil {
		return nil, err
	}
	if member.Status != models.MemberActive {
		return nil, gorm.ErrRecordNotFound
	}
	return member, nil
}

func canManageTenant(role models.MemberRole) bool {
	return role == models.RoleOwner || role == models.RoleAdmin
}

// CurrentUser exposes the authenticated user to sibling handler packages.
func CurrentUser(c *gin.Context) (models.User, bool) {
	return authenticatedUser(c)
}

// ParseResourceID parses a positive numeric path identifier.
func ParseResourceID(raw string) (uint, bool) {
	return parseTenantID(raw)
}

// FindActiveTenantMembership returns a membership only when it is active.
func FindActiveTenantMembership(userID, tenantID uint) (*models.TenantMember, error) {
	return findActiveMembership(userID, tenantID)
}
