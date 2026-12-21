package catalog

import (
	"errors"
	"net/http"

	"github/johnelipse/orderflow/handlers/tenants"
	"github/johnelipse/orderflow/initiallizers"
	"github/johnelipse/orderflow/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// requireMembership authenticates the request and confirms the user is an
// active member of the tenant in the path. It writes the error response itself.
func requireMembership(c *gin.Context) (models.User, uint, *models.TenantMember, bool) {
	user, ok := tenants.CurrentUser(c)
	if !ok {
		respondError(c, http.StatusUnauthorized, "Unauthorized")
		return models.User{}, 0, nil, false
	}

	tenantID, valid := tenants.ParseResourceID(c.Param("tenantID"))
	if !valid {
		respondError(c, http.StatusBadRequest, "Invalid tenant ID")
		return models.User{}, 0, nil, false
	}

	membership, err := tenants.FindActiveTenantMembership(user.ID, tenantID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			respondError(c, http.StatusNotFound, "Tenant not found")
			return models.User{}, 0, nil, false
		}
		respondError(c, http.StatusInternalServerError, "Failed to check tenant access")
		return models.User{}, 0, nil, false
	}

	return user, tenantID, membership, true
}

// requireCatalogWriter confirms the user may change catalog data.
// Staff are read-only; owners, admins and managers may write.
func requireCatalogWriter(c *gin.Context) (models.User, uint, *models.TenantMember, bool) {
	user, tenantID, membership, ok := requireMembership(c)
	if !ok {
		return models.User{}, 0, nil, false
	}
	if !canManageCatalog(membership.Role) {
		respondError(c, http.StatusForbidden, "You do not have permission to manage the catalog")
		return models.User{}, 0, nil, false
	}
	return user, tenantID, membership, true
}

func canManageCatalog(role models.MemberRole) bool {
	return role == models.RoleOwner || role == models.RoleAdmin || role == models.RoleManager
}

func respondError(c *gin.Context, status int, message string) {
	c.JSON(status, initiallizers.ErrorResponse{
		Success: false,
		Error:   message,
	})
}
