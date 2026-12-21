package modeltypes

import "time"

type CreateCustomerRequest struct {
	Name    string  `json:"name" binding:"required,min=2,max=150"`
	Email   *string `json:"email" binding:"omitempty,max=254"`
	Phone   *string `json:"phone" binding:"omitempty,max=50"`
	Address *string `json:"address" binding:"omitempty,max=500"`
	Notes   *string `json:"notes" binding:"omitempty,max=2000"`
}

type UpdateCustomerRequest struct {
	Name    *string `json:"name" binding:"omitempty,min=2,max=150"`
	Email   *string `json:"email" binding:"omitempty,max=254"`
	Phone   *string `json:"phone" binding:"omitempty,max=50"`
	Address *string `json:"address" binding:"omitempty,max=500"`
	Notes   *string `json:"notes" binding:"omitempty,max=2000"`
}

type CustomerResponse struct {
	ID         uint       `json:"id"`
	TenantID   uint       `json:"tenant_id"`
	Name       string     `json:"name"`
	Email      *string    `json:"email"`
	Phone      *string    `json:"phone"`
	Address    *string    `json:"address"`
	Notes      *string    `json:"notes"`
	ArchivedAt *time.Time `json:"archived_at"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
}
