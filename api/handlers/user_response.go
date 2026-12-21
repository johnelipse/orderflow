package handlers

import (
	modeltypes "github/johnelipse/orderflow/modelTypes"
	"github/johnelipse/orderflow/models"
)

func toUserResponse(user models.User) modeltypes.UserResponse {
	return modeltypes.UserResponse{
		ID:        user.ID,
		Name:      user.Name,
		Email:     user.Email,
		Image:     user.Image,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
	}
}
