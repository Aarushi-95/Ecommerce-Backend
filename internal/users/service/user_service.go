// Package service contains the business logic for the users module.
package service

import (
	"context"
	"fmt"

	"github.com/ecommerce/backend/internal/common/apperror"
	"github.com/ecommerce/backend/internal/common/filters"
	"github.com/ecommerce/backend/internal/common/pagination"
	"github.com/ecommerce/backend/internal/common/sorting"
	"github.com/ecommerce/backend/internal/common/types"
	"github.com/ecommerce/backend/internal/users/mapper"
	"github.com/ecommerce/backend/internal/users/model"
	"github.com/ecommerce/backend/internal/users/persistence"
	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

//go:generate mockgen -source=user_service.go -destination=user_service_mock.go -package=service

// UserService defines every user-related business operation.
type UserService interface {
	CreateUser(ctx context.Context, req model.CreateUserRequest) (*model.UserResponse, error)
	GetUserByID(ctx context.Context, id uint) (*model.UserResponse, error)
	GetUserByEmail(ctx context.Context, email string) (*model.User, error)
	UpdateUser(ctx context.Context, id uint, req model.UpdateUserRequest) (*model.UserResponse, error)
	UpdateUserRole(ctx context.Context, id uint, req model.UpdateUserRoleRequest) (*model.UserResponse, error)
	DeleteUser(ctx context.Context, id uint) error
	ListUsers(ctx context.Context, query model.ListUsersQuery) ([]model.UserResponse, types.PaginationInfo, error)
	ChangePassword(ctx context.Context, id uint, oldPassword, newPassword string) error
}

// userServiceImpl is the concrete implementation.
type userServiceImpl struct {
	repo   persistence.UserRepository
	logger *zap.Logger
}

// NewUserService constructs a UserService.
func NewUserService(repo persistence.UserRepository, logger *zap.Logger) UserService {
	return &userServiceImpl{repo: repo, logger: logger}
}

func (s *userServiceImpl) CreateUser(ctx context.Context, req model.CreateUserRequest) (*model.UserResponse, error) {
	// Enforce unique email
	existing, err := s.repo.FindByEmail(ctx, req.Email)
	if err != nil && err != gorm.ErrRecordNotFound {
		s.logger.Error("create user: check email", zap.Error(err))
		return nil, err
	}
	if existing != nil {
		return nil, apperror.NewConflictError(fmt.Sprintf("email %s is already registered", req.Email))
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("create user: hash password: %w", err)
	}

	role := req.Role
	if role == "" {
		role = string(types.UserRoleCustomer)
	}

	user := &model.User{
		FirstName: req.FirstName,
		LastName:  req.LastName,
		Email:     req.Email,
		Password:  string(hashed),
		Phone:     req.Phone,
		Role:      role,
		IsActive:  true,
	}

	if err := s.repo.Create(ctx, user); err != nil {
		s.logger.Error("create user: persist", zap.Error(err))
		return nil, err
	}

	resp := mapper.ToUserResponse(*user)
	return &resp, nil
}

func (s *userServiceImpl) GetUserByID(ctx context.Context, id uint) (*model.UserResponse, error) {
	user, err := s.repo.GetByID(ctx, id, "Addresses")
	if err != nil {
		return nil, apperror.MapGORMErrorWithMessage(err, fmt.Sprintf("user %d not found", id))
	}
	resp := mapper.ToUserResponse(*user)
	return &resp, nil
}

func (s *userServiceImpl) GetUserByEmail(ctx context.Context, email string) (*model.User, error) {
	user, err := s.repo.FindByEmail(ctx, email)
	if err != nil {
		return nil, apperror.MapGORMErrorWithMessage(err, fmt.Sprintf("user with email %s not found", email))
	}
	return user, nil
}

func (s *userServiceImpl) UpdateUser(ctx context.Context, id uint, req model.UpdateUserRequest) (*model.UserResponse, error) {
	user, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, apperror.MapGORMErrorWithMessage(err, fmt.Sprintf("user %d not found", id))
	}

	if req.FirstName != "" {
		user.FirstName = req.FirstName
	}
	if req.LastName != "" {
		user.LastName = req.LastName
	}
	if req.Phone != "" {
		user.Phone = req.Phone
	}
	if req.Avatar != "" {
		user.Avatar = req.Avatar
	}

	if err := s.repo.Save(ctx, user); err != nil {
		s.logger.Error("update user: persist", zap.Error(err))
		return nil, err
	}

	resp := mapper.ToUserResponse(*user)
	return &resp, nil
}

func (s *userServiceImpl) UpdateUserRole(ctx context.Context, id uint, req model.UpdateUserRoleRequest) (*model.UserResponse, error) {
	user, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, apperror.MapGORMErrorWithMessage(err, "user not found")
	}

	user.Role = req.Role
	if err := s.repo.Save(ctx, user); err != nil {
		return nil, apperror.MapGORMError(err)
	}

	resp := mapper.ToUserResponse(*user)
	return &resp, nil
}

func (s *userServiceImpl) DeleteUser(ctx context.Context, id uint) error {
	_, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return apperror.MapGORMErrorWithMessage(err, fmt.Sprintf("user %d not found", id))
	}
	return s.repo.SoftDelete(ctx, id)
}

func (s *userServiceImpl) ListUsers(ctx context.Context, query model.ListUsersQuery) ([]model.UserResponse, types.PaginationInfo, error) {
	// Build filter SQL
	filterTypes := s.buildFilters(query)
	fc := &filters.FilterContext{}
	filterClause := ""
	if len(filterTypes) > 0 {
		clause, err := fc.ApplyFilters(filterTypes)
		if err != nil {
			return nil, types.PaginationInfo{}, apperror.NewBadRequestError(fmt.Sprintf("invalid filter: %v", err))
		}
		filterClause = *clause
	}

	// Parse pagination
	cursorIDs, pageSize, err := pagination.ParsePagination(query.PageToken, query.PageSize)
	if err != nil {
		return nil, types.PaginationInfo{}, apperror.NewBadRequestError(err.Error())
	}

	sortBy := sorting.ParseSortBy(query.SortField, query.SortOrder)

	users, pageInfo, err := s.repo.ListUsers(ctx, filterClause, pageSize, *cursorIDs, sortBy)
	if err != nil {
		s.logger.Error("list users", zap.Error(err))
		return nil, pageInfo, err
	}
	return mapper.ToUserResponses(users), pageInfo, nil
}

func (s *userServiceImpl) ChangePassword(ctx context.Context, id uint, oldPassword, newPassword string) error {
	user, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return apperror.MapGORMErrorWithMessage(err, fmt.Sprintf("user %d not found", id))
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(oldPassword)); err != nil {
		return apperror.NewBadRequestError("current password is incorrect")
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("change password: hash: %w", err)
	}
	user.Password = string(hashed)

	return s.repo.Save(ctx, user)
}

// buildFilters converts ListUsersQuery fields to []types.FilterType.
func (s *userServiceImpl) buildFilters(q model.ListUsersQuery) []types.FilterType {
	var filterTypes []types.FilterType

	if q.Role != nil {
		filterTypes = append(filterTypes, types.FilterType{Field: "role", Type: "is", Value: []interface{}{*q.Role}})
	}
	if q.IsActive != nil {
		filterTypes = append(filterTypes, types.FilterType{Field: "is_active", Type: "is", Value: []interface{}{*q.IsActive}})
	}
	if q.Search != nil && *q.Search != "" {
		filterTypes = append(filterTypes, types.FilterType{Field: "email", Type: "contains", Value: *q.Search})
	}

	return filterTypes
}
