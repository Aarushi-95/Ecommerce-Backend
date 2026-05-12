package persistence

import (
	"context"

	"github.com/ecommerce/backend/internal/categories/model"
	"github.com/ecommerce/backend/internal/common/persistence/repository"
	"github.com/ecommerce/backend/internal/common/types"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

//go:generate mockgen -source=category_repository.go -destination=category_repository_mock.go -package=persistence

type CategoryRepository interface {
	repository.Repository[model.Category]
	FindBySlug(ctx context.Context, slug string) (*model.Category, error)
	FindByParentID(ctx context.Context, parentID *uint) ([]model.Category, error)
	ListCategories(ctx context.Context, filter string, pageSize *int, cursorIDs []int64, sortBy types.SortBy) ([]model.Category, types.PaginationInfo, error)
}

type categoryRepositoryImpl struct {
	*repository.RepositoryImpl[model.Category]
	db     *gorm.DB
	logger *zap.Logger
}

func NewCategoryRepository(db *gorm.DB, logger *zap.Logger) CategoryRepository {
	return &categoryRepositoryImpl{
		RepositoryImpl: repository.NewRepository[model.Category](db, logger),
		db:             db,
		logger:         logger,
	}
}

func (r *categoryRepositoryImpl) FindBySlug(ctx context.Context, slug string) (*model.Category, error) {
	var cat model.Category
	err := r.GetDB(ctx).WithContext(ctx).Where("slug = ?", slug).First(&cat).Error
	if err != nil {
		return nil, err
	}
	return &cat, nil
}

func (r *categoryRepositoryImpl) FindByParentID(ctx context.Context, parentID *uint) ([]model.Category, error) {
	var cats []model.Category
	q := r.GetDB(ctx).WithContext(ctx)
	if parentID == nil {
		q = q.Where("parent_id IS NULL")
	} else {
		q = q.Where("parent_id = ?", *parentID)
	}
	err := q.Preload("Children").Find(&cats).Error
	return cats, err
}

func (r *categoryRepositoryImpl) ListCategories(ctx context.Context, filter string, pageSize *int, cursorIDs []int64, sortBy types.SortBy) ([]model.Category, types.PaginationInfo, error) {
	return r.ListWithPagination(ctx, filter, pageSize, cursorIDs, sortBy, "Children")
}
