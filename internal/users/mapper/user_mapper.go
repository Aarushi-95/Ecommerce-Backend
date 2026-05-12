// Package mapper provides DTO ↔ domain-model conversions for the users module.
package mapper

import (
	"github.com/ecommerce/backend/internal/users/model"
)

// ToUserResponse converts a domain User to the outbound UserResponse DTO.
func ToUserResponse(u model.User) model.UserResponse {
	return model.UserResponse{
		ID:        u.ID,
		FirstName: u.FirstName,
		LastName:  u.LastName,
		Email:     u.Email,
		Phone:     u.Phone,
		Role:      u.Role,
		IsActive:  u.IsActive,
		Avatar:    u.Avatar,
		CreatedAt: u.CreatedAt,
		UpdatedAt: u.UpdatedAt,
	}
}

// ToUserResponses batch-converts a slice of domain Users.
func ToUserResponses(users []model.User) []model.UserResponse {
	result := make([]model.UserResponse, 0, len(users))
	for _, u := range users {
		result = append(result, ToUserResponse(u))
	}
	return result
}
