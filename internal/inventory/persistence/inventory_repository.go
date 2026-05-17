package persistence

import (
	"context"

	"github.com/ecommerce/backend/internal/common/persistence/repository"
	"github.com/ecommerce/backend/internal/common/types"
	"github.com/ecommerce/backend/internal/inventory/model"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

//go:generate mockgen -source=inventory_repository.go -destination=inventory_repository_mock.go -package=persistence

type InventoryRepository interface {
	repository.Repository[model.Inventory]
	FindByProductID(ctx context.Context, productID uint) (*model.Inventory, error)
	ListInventory(ctx context.Context, filter string, pageSize *int, cursorIDs []int64, sortBy types.SortBy) ([]model.Inventory, types.PaginationInfo, error)
	AddLog(ctx context.Context, log *model.InventoryLog) error
	DeleteByProductID(ctx context.Context, productID uint) error
}

type inventoryRepositoryImpl struct {
	*repository.RepositoryImpl[model.Inventory]
	db     *gorm.DB
	logger *zap.Logger
}

func NewInventoryRepository(db *gorm.DB, logger *zap.Logger) InventoryRepository {
	return &inventoryRepositoryImpl{
		RepositoryImpl: repository.NewRepository[model.Inventory](db, logger),
		db: db, logger: logger,
	}
}

func (r *inventoryRepositoryImpl) FindByProductID(ctx context.Context, productID uint) (*model.Inventory, error) {
	var inv model.Inventory
	err := r.GetDB(ctx).WithContext(ctx).Where("product_id = ?", productID).First(&inv).Error
	if err != nil {
		return nil, err
	}
	return &inv, nil
}

func (r *inventoryRepositoryImpl) ListInventory(ctx context.Context, filter string, pageSize *int, cursorIDs []int64, sortBy types.SortBy) ([]model.Inventory, types.PaginationInfo, error) {
	return r.ListWithPagination(ctx, filter, pageSize, cursorIDs, sortBy)
}

func (r *inventoryRepositoryImpl) AddLog(ctx context.Context, log *model.InventoryLog) error {
	return r.GetDB(ctx).WithContext(ctx).Create(log).Error
}

func (r *inventoryRepositoryImpl) DeleteByProductID(ctx context.Context, productID uint) error {
	return r.GetDB(ctx).WithContext(ctx).Where("product_id = ?", productID).Delete(&model.Inventory{}).Error
}
