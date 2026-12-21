package tenants

import (
	"errors"
	"net/http"

	"github/johnelipse/orderflow/initiallizers"
	"github/johnelipse/orderflow/models"
	"github/johnelipse/orderflow/services/audit"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// RemoveTenantMember godoc
// @Summary Remove a tenant member
// @Description Removes an active membership. Owners may remove any member; admins may remove manager and staff only.
// @Description A tenant must always keep at least one owner. Members may remove themselves unless they are the last owner.
// @Tags Tenants
// @Produce json
// @Security CookieAuth
// @Param tenantID path int true "Tenant ID"
// @Param memberID path int true "Membership ID"
// @Success 200 {object} initiallizers.SuccessResponse
// @Failure 400 {object} initiallizers.ErrorResponse
// @Failure 401 {object} initiallizers.ErrorResponse
// @Failure 403 {object} initiallizers.ErrorResponse
// @Failure 404 {object} initiallizers.ErrorResponse
// @Failure 409 {object} initiallizers.ErrorResponse
// @Failure 500 {object} initiallizers.ErrorResponse
// @Router /tenants/{tenantID}/members/{memberID} [delete]
func RemoveTenantMember(c *gin.Context) {
	user, ok := authenticatedUser(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, initiallizers.ErrorResponse{
			Success: false,
			Error:   "Unauthorized",
		})
		return
	}

	tenantID, valid := parseTenantID(c.Param("tenantID"))
	if !valid {
		c.JSON(http.StatusBadRequest, initiallizers.ErrorResponse{
			Success: false,
			Error:   "Invalid tenant ID",
		})
		return
	}

	memberID, valid := parseMemberID(c.Param("memberID"))
	if !valid {
		c.JSON(http.StatusBadRequest, initiallizers.ErrorResponse{
			Success: false,
			Error:   "Invalid member ID",
		})
		return
	}

	actor, err := findActiveMembership(user.ID, tenantID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, initiallizers.ErrorResponse{
				Success: false,
				Error:   "Tenant not found",
			})
			return
		}
		c.JSON(http.StatusInternalServerError, initiallizers.ErrorResponse{
			Success: false,
			Error:   "Failed to check tenant access",
		})
		return
	}

	target, err := loadTargetMember(tenantID, memberID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, initiallizers.ErrorResponse{
				Success: false,
				Error:   "Member not found",
			})
			return
		}
		c.JSON(http.StatusInternalServerError, initiallizers.ErrorResponse{
			Success: false,
			Error:   "Failed to fetch member",
		})
		return
	}

	if target.UserID != actor.UserID {
		if !canManageTenant(actor.Role) {
			c.JSON(http.StatusForbidden, initiallizers.ErrorResponse{
				Success: false,
				Error:   "You do not have permission to remove members",
			})
			return
		}
		if !canAssignRole(actor.Role, target.Role) {
			c.JSON(http.StatusForbidden, initiallizers.ErrorResponse{
				Success: false,
				Error:   "You do not have permission to remove this member",
			})
			return
		}
	}

	if target.Role == models.RoleOwner {
		owners, err := countActiveOwners(tenantID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, initiallizers.ErrorResponse{
				Success: false,
				Error:   "Failed to check tenant owners",
			})
			return
		}
		if owners <= 1 {
			c.JSON(http.StatusConflict, initiallizers.ErrorResponse{
				Success: false,
				Error:   "A tenant must keep at least one owner",
			})
			return
		}
	}

	if err := initiallizers.DB.Where("id = ?", target.ID).Delete(&models.TenantMember{}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, initiallizers.ErrorResponse{
			Success: false,
			Error:   "Failed to remove member",
		})
		return
	}

	audit.LogFromContext(c, initiallizers.DB, tenantID, user.ID, "member.removed", "member", &target.ID, map[string]any{
		"member_user_id": target.UserID,
		"role":           target.Role,
	})

	c.JSON(http.StatusOK, initiallizers.SuccessResponse{
		Success: true,
		Message: "Member removed successfully.",
	})
}
