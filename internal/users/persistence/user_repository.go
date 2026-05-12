// Package persistence provides the data-access layer for the users module.
package persistence

import (
	"context"

	"github.com/ecommerce/backend/internal/common/persistence/repository"
	"github.com/ecommerce/backend/internal/common/types"
	"github.com/ecommerce/backend/internal/users/model"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

//go:generate mockgen -source=user_repository.go -destination=user_repository_mock.go -package=persistence

// UserRepository extends the generic Repository with user-specific queries.
type UserRepository interface {
	repository.Repository[model.User]
	FindByEmail(ctx context.Context, email string) (*model.User, error)
	ListUsers(ctx context.Context, filter string, pageSize *int, cursorIDs []int64, sortBy types.SortBy) ([]model.User, types.PaginationInfo, error)
}

// userRepositoryImpl is the concrete PostgreSQL implementation.
type userRepositoryImpl struct {
	*repository.RepositoryImpl[model.User]
	db     *gorm.DB
	logger *zap.Logger
}

// NewUserRepository constructs a UserRepository.
func NewUserRepository(db *gorm.DB, logger *zap.Logger) UserRepository {
	return &userRepositoryImpl{
		RepositoryImpl: repository.NewRepository[model.User](db, logger),
		db:             db,
		logger:         logger,
	}
}

// FindByEmail performs a case-insensitive email lookup.
func (r *userRepositoryImpl) FindByEmail(ctx context.Context, email string) (*model.User, error) {
	var user model.User
	err := r.GetDB(ctx).WithContext(ctx).
		Where("LOWER(email) = LOWER(?)", email).
		First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// ListUsers delegates to the generic paginated list with the given filter clause.
func (r *userRepositoryImpl) ListUsers(
	ctx context.Context,
	filter string,
	pageSize *int,
	cursorIDs []int64,
	sortBy types.SortBy,
) ([]model.User, types.PaginationInfo, error) {
	return r.ListWithPagination(ctx, filter, pageSize, cursorIDs, sortBy)
}
