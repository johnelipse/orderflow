package tenants

import (
	"errors"
	"net/http"

	"github/johnelipse/orderflow/initiallizers"
	modeltypes "github/johnelipse/orderflow/modelTypes"
	"github/johnelipse/orderflow/models"
	"github/johnelipse/orderflow/services/audit"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type UpdateMemberResponse struct {
	Success bool                            `json:"success" example:"true"`
	Data    modeltypes.TenantMemberResponse `json:"data"`
	Message string                          `json:"message" example:"Member updated successfully."`
}

// UpdateTenantMember godoc
// @Summary Change a tenant member's role
// @Description Changes a member's role. Actors must be an active owner or admin. Owners may manage any role; admins may manage manager and staff only.
// @Description You cannot change your own role.
// @Tags Tenants
// @Accept json
// @Produce json
// @Security CookieAuth
// @Param tenantID path int true "Tenant ID"
// @Param memberID path int true "Membership ID"
// @Param request body modeltypes.UpdateMemberRequest true "New role"
// @Success 200 {object} UpdateMemberResponse
// @Failure 400 {object} initiallizers.ErrorResponse
// @Failure 401 {object} initiallizers.ErrorResponse
// @Failure 403 {object} initiallizers.ErrorResponse
// @Failure 404 {object} initiallizers.ErrorResponse
// @Failure 409 {object} initiallizers.ErrorResponse
// @Failure 500 {object} initiallizers.ErrorResponse
// @Router /tenants/{tenantID}/members/{memberID} [patch]
func UpdateTenantMember(c *gin.Context) {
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

	if !canManageTenant(actor.Role) {
		c.JSON(http.StatusForbidden, initiallizers.ErrorResponse{
			Success: false,
			Error:   "You do not have permission to manage members",
		})
		return
	}

	var req modeltypes.UpdateMemberRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, initiallizers.ErrorResponse{
			Success: false,
			Error:   "Invalid input: " + err.Error(),
		})
		return
	}

	newRole := models.MemberRole(req.Role)
	if !canAssignRole(actor.Role, newRole) {
		c.JSON(http.StatusForbidden, initiallizers.ErrorResponse{
			Success: false,
			Error:   "You do not have permission to assign this role",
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

	if target.UserID == actor.UserID {
		c.JSON(http.StatusBadRequest, initiallizers.ErrorResponse{
			Success: false,
			Error:   "You cannot change your own role",
		})
		return
	}

	if target.Role == models.RoleOwner && newRole != models.RoleOwner {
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

	oldRole := target.Role
	if err := initiallizers.DB.Model(&models.TenantMember{}).
		Where("id = ?", target.ID).
		Update("role", newRole).Error; err != nil {
		c.JSON(http.StatusInternalServerError, initiallizers.ErrorResponse{
			Success: false,
			Error:   "Failed to update member",
		})
		return
	}

	target.Role = newRole
	audit.LogFromContext(c, initiallizers.DB, tenantID, user.ID, "member.role_changed", "member", &target.ID, map[string]any{
		"member_user_id": target.UserID,
		"old_role":       oldRole,
		"new_role":       newRole,
	})

	c.JSON(http.StatusOK, initiallizers.SuccessResponse{
		Success: true,
		Message: "Member updated successfully.",
		Data:    toTenantMemberResponse(*target),
	})
}
