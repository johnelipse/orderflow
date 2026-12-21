package tenants

import (
	"errors"

	"github/johnelipse/orderflow/initiallizers"
	modeltypes "github/johnelipse/orderflow/modelTypes"
	"github/johnelipse/orderflow/models"

	"gorm.io/gorm"
)

var (
	errAlreadyMember           = errors.New("user is already a member")
	errPendingInvitation       = errors.New("a pending invitation already exists")
	errInvitationInvalid       = errors.New("invitation is invalid")
	errInvitationExpired       = errors.New("invitation has expired")
	errInvitationEmailMismatch = errors.New("invitation email does not match")
	errTenantNotActive         = errors.New("tenant is not active")
	errLastOwner               = errors.New("tenant must keep at least one owner")
)

// canAssignRole reports whether actor may grant or revoke targetRole.
// Owners can manage every role; admins can only manage manager and staff.
func canAssignRole(actor, target models.MemberRole) bool {
	if actor == models.RoleOwner {
		return true
	}
	if actor == models.RoleAdmin {
		return target == models.RoleManager || target == models.RoleStaff
	}
	return false
}

func countActiveOwners(tenantID uint) (int64, error) {
	var count int64
	err := initiallizers.DB.Model(&models.TenantMember{}).
		Where("tenant_id = ? AND role = ? AND status = ?", tenantID, models.RoleOwner, models.MemberActive).
		Count(&count).Error
	return count, err
}

func toTenantMemberResponse(member models.TenantMember) modeltypes.TenantMemberResponse {
	return modeltypes.TenantMemberResponse{
		ID:        member.ID,
		TenantID:  member.TenantID,
		UserID:    member.UserID,
		Name:      member.User.Name,
		Email:     member.User.Email,
		Role:      modeltypes.MemberRole(member.Role),
		Status:    modeltypes.MemberStatus(member.Status),
		JoinedAt:  member.JoinedAt,
		CreatedAt: member.CreatedAt,
	}
}

func loadTargetMember(tenantID, memberID uint) (*models.TenantMember, error) {
	var member models.TenantMember
	err := initiallizers.DB.
		Preload("User").
		Where("id = ? AND tenant_id = ?", memberID, tenantID).
		First(&member).Error
	if err != nil {
		return nil, err
	}
	if member.Status != models.MemberActive {
		return nil, gorm.ErrRecordNotFound
	}
	return &member, nil
}
