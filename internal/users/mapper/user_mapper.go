package mapper

import (
	"github.com/ecommerce/backend/internal/users/model"
	"github.com/ecommerce/backend/internal/users/server"
	openapi_types "github.com/oapi-codegen/runtime/types"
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

// ToUserResponseObject maps domain DTO to OpenAPI response object.
func ToUserResponseObject(u *model.UserResponse) server.UserResponse {
	var avatar *string
	if u.Avatar != "" {
		avatar = &u.Avatar
	}
	var phone *string
	if u.Phone != "" {
		phone = &u.Phone
	}

	return server.UserResponse{
		Id:        int64(u.ID),
		FirstName: u.FirstName,
		LastName:  u.LastName,
		Email:     openapi_types.Email(u.Email),
		Phone:     phone,
		Role:      server.UserResponseRole(u.Role),
		IsActive:  u.IsActive,
		Avatar:    avatar,
		CreatedAt: u.CreatedAt,
		UpdatedAt: u.UpdatedAt,
	}
}

// ToUserListResponse maps a slice of domain DTOs to OpenAPI response objects.
func ToUserListResponse(users []model.UserResponse) *[]server.UserResponse {
	res := make([]server.UserResponse, len(users))
	for i, u := range users {
		res[i] = ToUserResponseObject(&u)
	}
	return &res
}
