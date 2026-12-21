package modeltypes

type TenantStatus string
type MemberRole string
type MemberStatus string

const (
	TenantActive    TenantStatus = "active"
	TenantSuspended TenantStatus = "suspended"

	RoleOwner   MemberRole = "owner"
	RoleAdmin   MemberRole = "admin"
	RoleManager MemberRole = "manager"
	RoleStaff   MemberRole = "staff"

	MemberActive  MemberStatus = "active"
	MemberPending MemberStatus = "pending"
	MemberRemoved MemberStatus = "removed"
)

type CreateTenantRequest struct {
	Name     string `json:"name" binding:"required,min=2,max=100"`
	Currency string `json:"currency" binding:"omitempty,len=3"`
	Timezone string `json:"timezone" binding:"omitempty,max=64"`
}

type UpdateTenantRequest struct {
	Name     *string `json:"name" binding:"omitempty,min=2,max=100"`
	Currency *string `json:"currency" binding:"omitempty,len=3"`
	Timezone *string `json:"timezone" binding:"omitempty,max=64"`
}

type CreateTenantResponse struct {
	TenantID uint         `json:"tenant_id"`
	Name     string       `json:"name"`
	Slug     string       `json:"slug"`
	Currency string       `json:"currency"`
	Timezone string       `json:"timezone"`
	Status   TenantStatus `json:"status"`
	Role     MemberRole   `json:"role"`
}

type UpdateTenantResponse struct {
	TenantID uint         `json:"tenant_id"`
	Name     string       `json:"name"`
	Slug     string       `json:"slug"`
	Currency string       `json:"currency"`
	Timezone string       `json:"timezone"`
	Status   TenantStatus `json:"status"`
}

type UserTenantResponse struct {
	ID       uint         `json:"id"`
	Name     string       `json:"name"`
	Slug     string       `json:"slug"`
	Currency string       `json:"currency"`
	Timezone string       `json:"timezone"`
	Status   TenantStatus `json:"status"`
	Role     MemberRole   `json:"role"`
}
