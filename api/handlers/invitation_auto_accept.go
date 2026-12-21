package handlers

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github/johnelipse/orderflow/initiallizers"
	"github/johnelipse/orderflow/models"
	"github/johnelipse/orderflow/services/audit"
	"github/johnelipse/orderflow/services/notifications"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// autoAcceptPendingInvitations accepts pending, unexpired invitations that match
// the user's email. It is used so invited users land in their workspace by default.
func autoAcceptPendingInvitations(user models.User) error {
	email := strings.ToLower(strings.TrimSpace(user.Email))
	if email == "" {
		return nil
	}

	return initiallizers.DB.Transaction(func(tx *gorm.DB) error {
		now := time.Now()

		var invitations []models.Invitation
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("LOWER(email) = ? AND status = ? AND expires_at > ?", email, models.InvitationPending, now).
			Find(&invitations).Error; err != nil {
			return err
		}

		for _, invitation := range invitations {
			var tenant models.Tenant
			if err := tx.First(&tenant, invitation.TenantID).Error; err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					_ = tx.Model(&invitation).Update("status", models.InvitationRevoked).Error
					continue
				}
				return err
			}
			if tenant.Status != models.TenantActive {
				continue
			}

			var existing models.TenantMember
			findErr := tx.Where("tenant_id = ? AND user_id = ?", tenant.ID, user.ID).First(&existing).Error
			if findErr == nil {
				// Already a member; mark invitation accepted to avoid stale pending rows.
				_ = tx.Model(&invitation).Updates(map[string]interface{}{
					"status":      models.InvitationAccepted,
					"accepted_at": now,
				}).Error
				continue
			}
			if !errors.Is(findErr, gorm.ErrRecordNotFound) {
				return findErr
			}

			joinedAt := now
			member := models.TenantMember{
				TenantID: tenant.ID,
				UserID:   user.ID,
				Role:     invitation.Role,
				Status:   models.MemberActive,
				JoinedAt: &joinedAt,
			}
			if err := tx.Create(&member).Error; err != nil {
				// If a concurrent create happened, treat as already-member.
				if isUniqueViolation(err) {
					_ = tx.Model(&invitation).Updates(map[string]interface{}{
						"status":      models.InvitationAccepted,
						"accepted_at": now,
					}).Error
					continue
				}
				return err
			}

			if err := tx.Model(&invitation).Updates(map[string]interface{}{
				"status":      models.InvitationAccepted,
				"accepted_at": now,
			}).Error; err != nil {
				return err
			}

			actorID := user.ID
			_ = audit.Log(tx, tenant.ID, user.ID, "invitation.accepted", "invitation", &invitation.ID, map[string]any{
				"email": user.Email,
				"role":  invitation.Role,
				"mode":  "auto",
			}, "")
			_ = notifications.EnqueueNotifyTenantRoles(tx, tenant.ID, []models.MemberRole{models.RoleOwner, models.RoleAdmin}, user.ID, notifications.CreateInput{
				ActorID:    &actorID,
				Type:       "invitation.accepted",
				Title:      "Invitation accepted",
				Body:       fmt.Sprintf("%s joined %s as %s.", user.Name, tenant.Name, invitation.Role),
				EntityType: "member",
				EntityID:   &member.ID,
				Metadata:   map[string]any{"email": user.Email, "role": invitation.Role},
			})
			if inviterID, err := strconv.ParseUint(strings.TrimSpace(invitation.InvitedBy), 10, 64); err == nil && inviterID > 0 && uint(inviterID) != user.ID {
				_ = notifications.EnqueueCreate(tx, notifications.CreateInput{
					TenantID:   tenant.ID,
					UserID:     uint(inviterID),
					ActorID:    &actorID,
					Type:       "invitation.accepted",
					Title:      "Your invite was accepted",
					Body:       fmt.Sprintf("%s accepted your invitation to %s.", user.Name, tenant.Name),
					EntityType: "invitation",
					EntityID:   &invitation.ID,
					Metadata:   map[string]any{"email": user.Email, "role": invitation.Role},
				})
			}
		}

		return nil
	})
}
