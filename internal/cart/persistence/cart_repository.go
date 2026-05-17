package persistence

import (
	"context"

	"github.com/ecommerce/backend/internal/cart/model"
	"github.com/ecommerce/backend/internal/common/persistence/repository"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

//go:generate mockgen -source=cart_repository.go -destination=cart_repository_mock.go -package=persistence

type CartRepository interface {
	repository.Repository[model.Cart]
	FindByUserID(ctx context.Context, userID uint) (*model.Cart, error)
	GetItem(ctx context.Context, cartID, productID uint) (*model.CartItem, error)
	AddItem(ctx context.Context, item *model.CartItem) error
	UpdateItem(ctx context.Context, item *model.CartItem) error
	DeleteItem(ctx context.Context, cartID, productID uint) error
	ClearCart(ctx context.Context, cartID uint) error
}

type cartRepositoryImpl struct {
	*repository.RepositoryImpl[model.Cart]
	db     *gorm.DB
	logger *zap.Logger
}

func NewCartRepository(db *gorm.DB, logger *zap.Logger) CartRepository {
	return &cartRepositoryImpl{
		RepositoryImpl: repository.NewRepository[model.Cart](db, logger),
		db:             db,
		logger:         logger,
	}
}

func (r *cartRepositoryImpl) FindByUserID(ctx context.Context, userID uint) (*model.Cart, error) {
	var cart model.Cart
	err := r.GetDB(ctx).WithContext(ctx).Preload("Items").Preload("Items.Product").Where("user_id = ?", userID).First(&cart).Error
	if err != nil {
		return nil, err
	}
	return &cart, nil
}

func (r *cartRepositoryImpl) GetItem(ctx context.Context, cartID, productID uint) (*model.CartItem, error) {
	var item model.CartItem
	err := r.GetDB(ctx).WithContext(ctx).Where("cart_id = ? AND product_id = ?", cartID, productID).First(&item).Error
	if err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *cartRepositoryImpl) AddItem(ctx context.Context, item *model.CartItem) error {
	return r.GetDB(ctx).WithContext(ctx).Create(item).Error
}

func (r *cartRepositoryImpl) UpdateItem(ctx context.Context, item *model.CartItem) error {
	return r.GetDB(ctx).WithContext(ctx).Save(item).Error
}

func (r *cartRepositoryImpl) DeleteItem(ctx context.Context, cartID, productID uint) error {
	return r.GetDB(ctx).WithContext(ctx).Where("cart_id = ? AND product_id = ?", cartID, productID).Delete(&model.CartItem{}).Error
}

func (r *cartRepositoryImpl) ClearCart(ctx context.Context, cartID uint) error {
	return r.GetDB(ctx).WithContext(ctx).Where("cart_id = ?", cartID).Delete(&model.CartItem{}).Error
}
