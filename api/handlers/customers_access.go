package handlers

import (
	"errors"
	"net/http"

	"github/johnelipse/orderflow/handlers/tenants"
	"github/johnelipse/orderflow/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func parseCustomerID(c *gin.Context) (uint, bool) {
	id, valid := tenants.ParseResourceID(c.Param("customerID"))
	if !valid {
		respondError(c, http.StatusBadRequest, "Invalid customer ID")
		return 0, false
	}
	return id, true
}

func requireCustomerReader(c *gin.Context) (models.User, uint, bool) {
	user, ok := tenants.CurrentUser(c)
	if !ok {
		respondError(c, http.StatusUnauthorized, "Unauthorized")
		return models.User{}, 0, false
	}
	tenantID, ok := orderTenantID(c)
	if !ok {
		return models.User{}, 0, false
	}
	if _, err := tenants.FindActiveTenantMembership(user.ID, tenantID); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			respondError(c, http.StatusNotFound, "Tenant not found")
		} else {
			respondError(c, http.StatusInternalServerError, "Failed to check tenant access")
		}
		return models.User{}, 0, false
	}
	return user, tenantID, true
}

func requireCustomerWriter(c *gin.Context) (models.User, uint, bool) {
	user, ok := tenants.CurrentUser(c)
	if !ok {
		respondError(c, http.StatusUnauthorized, "Unauthorized")
		return models.User{}, 0, false
	}
	tenantID, ok := orderTenantID(c)
	if !ok {
		return models.User{}, 0, false
	}
	membership, err := tenants.FindActiveTenantMembership(user.ID, tenantID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			respondError(c, http.StatusNotFound, "Tenant not found")
		} else {
			respondError(c, http.StatusInternalServerError, "Failed to check tenant access")
		}
		return models.User{}, 0, false
	}
	if membership.Role != models.RoleOwner && membership.Role != models.RoleAdmin && membership.Role != models.RoleManager {
		respondError(c, http.StatusForbidden, "Only owners, admins and managers can manage customers")
		return models.User{}, 0, false
	}
	return user, tenantID, true
}
