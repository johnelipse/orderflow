package modeltypes

import "time"

type InvitationStatus string

const (
	InvitationPending  InvitationStatus = "pending"
	InvitationAccepted InvitationStatus = "accepted"
	InvitationExpired  InvitationStatus = "expired"
	InvitationRevoked  InvitationStatus = "revoked"
)

type TenantMemberResponse struct {
	ID        uint         `json:"id"`
	TenantID  uint         `json:"tenant_id"`
	UserID    uint         `json:"user_id"`
	Name      string       `json:"name"`
	Email     string       `json:"email"`
	Role      MemberRole   `json:"role"`
	Status    MemberStatus `json:"status"`
	JoinedAt  *time.Time   `json:"joined_at"`
	CreatedAt time.Time    `json:"created_at"`
}

type InviteMemberRequest struct {
	Email string     `json:"email" binding:"required,email"`
	Role  MemberRole `json:"role" binding:"required,oneof=owner admin manager staff"`
}

type InviteMemberResponse struct {
	InvitationID uint             `json:"invitation_id"`
	TenantID     uint             `json:"tenant_id"`
	Email        string           `json:"email"`
	Role         MemberRole       `json:"role"`
	Status       InvitationStatus `json:"status"`
	ExpiresAt    time.Time        `json:"expires_at"`
	// Token is only returned outside production until email delivery is wired up.
	Token string `json:"token,omitempty"`
}

type AcceptInvitationRequest struct {
	Token string `json:"token" binding:"required"`
}

type AcceptInvitationResponse struct {
	TenantID uint         `json:"tenant_id"`
	Name     string       `json:"name"`
	Slug     string       `json:"slug"`
	Role     MemberRole   `json:"role"`
	Status   MemberStatus `json:"status"`
}

type UpdateMemberRequest struct {
	Role MemberRole `json:"role" binding:"required,oneof=owner admin manager staff"`
}
