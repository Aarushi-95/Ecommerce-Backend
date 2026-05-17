package persistence

import (
	"context"

	"github.com/ecommerce/backend/internal/common/persistence/repository"
	"github.com/ecommerce/backend/internal/common/types"
	"github.com/ecommerce/backend/internal/products/model"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

//go:generate mockgen -source=product_repository.go -destination=product_repository_mock.go -package=persistence

type ProductRepository interface {
	repository.Repository[model.Product]
	FindBySKU(ctx context.Context, sku string) (*model.Product, error)
	FindBySlug(ctx context.Context, slug string) (*model.Product, error)
	ListProducts(ctx context.Context, filter string, pageSize *int, cursorIDs []int64, sortBy types.SortBy) ([]model.Product, types.PaginationInfo, error)
}

type productRepositoryImpl struct {
	*repository.RepositoryImpl[model.Product]
	db     *gorm.DB
	logger *zap.Logger
}

func NewProductRepository(db *gorm.DB, logger *zap.Logger) ProductRepository {
	return &productRepositoryImpl{
		RepositoryImpl: repository.NewRepository[model.Product](db, logger),
		db:             db,
		logger:         logger,
	}
}

func (r *productRepositoryImpl) FindBySKU(ctx context.Context, sku string) (*model.Product, error) {
	var p model.Product
	err := r.GetDB(ctx).WithContext(ctx).Where("sku = ?", sku).First(&p).Error
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *productRepositoryImpl) FindBySlug(ctx context.Context, slug string) (*model.Product, error) {
	var p model.Product
	err := r.GetDB(ctx).WithContext(ctx).Where("slug = ?", slug).First(&p).Error
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *productRepositoryImpl) ListProducts(ctx context.Context, filter string, pageSize *int, cursorIDs []int64, sortBy types.SortBy) ([]model.Product, types.PaginationInfo, error) {
	return r.ListWithPagination(ctx, filter, pageSize, cursorIDs, sortBy)
}
