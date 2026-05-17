package persistence

import (
	"context"

	"github.com/ecommerce/backend/internal/common/persistence/repository"
	"github.com/ecommerce/backend/internal/common/types"
	"github.com/ecommerce/backend/internal/orders/model"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

//go:generate mockgen -source=order_repository.go -destination=order_repository_mock.go -package=persistence

type OrderRepository interface {
	repository.Repository[model.Order]
	ListOrders(ctx context.Context, filter string, pageSize *int, cursorIDs []int64, sortBy types.SortBy) ([]model.Order, types.PaginationInfo, error)
	GetOrderWithDetails(ctx context.Context, id uint) (*model.Order, error)
	AddStatusHistory(ctx context.Context, h *model.OrderStatusHistory) error
	GetStatusHistory(ctx context.Context, orderID uint) ([]model.OrderStatusHistory, error)
}

type orderRepositoryImpl struct {
	*repository.RepositoryImpl[model.Order]
	db     *gorm.DB
	logger *zap.Logger
}

func NewOrderRepository(db *gorm.DB, logger *zap.Logger) OrderRepository {
	return &orderRepositoryImpl{
		RepositoryImpl: repository.NewRepository[model.Order](db, logger),
		db:             db,
		logger:         logger,
	}
}

func (r *orderRepositoryImpl) ListOrders(ctx context.Context, filter string, pageSize *int, cursorIDs []int64, sortBy types.SortBy) ([]model.Order, types.PaginationInfo, error) {
	return r.ListWithPagination(ctx, filter, pageSize, cursorIDs, sortBy, "Items")
}

func (r *orderRepositoryImpl) GetOrderWithDetails(ctx context.Context, id uint) (*model.Order, error) {
	var order model.Order
	err := r.GetDB(ctx).WithContext(ctx).
		Preload("Items").
		Preload("StatusHistory").
		Where("id = ?", id).
		First(&order).Error
	if err != nil {
		return nil, err
	}
	return &order, nil
}

func (r *orderRepositoryImpl) AddStatusHistory(ctx context.Context, h *model.OrderStatusHistory) error {
	return r.GetDB(ctx).WithContext(ctx).Create(h).Error
}

func (r *orderRepositoryImpl) GetStatusHistory(ctx context.Context, orderID uint) ([]model.OrderStatusHistory, error) {
	var history []model.OrderStatusHistory
	err := r.GetDB(ctx).WithContext(ctx).
		Where("order_id = ?", orderID).
		Order("created_at ASC").
		Find(&history).Error
	return history, err
}
