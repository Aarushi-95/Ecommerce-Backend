package service

import (
	"context"
	"testing"

	"github.com/ecommerce/backend/internal/cart/model"
	"github.com/ecommerce/backend/internal/cart/persistence"
	productModel "github.com/ecommerce/backend/internal/products/model"
	productPersistence "github.com/ecommerce/backend/internal/products/persistence"
	inventoryPersistence "github.com/ecommerce/backend/internal/inventory/persistence"
	inventoryModel "github.com/ecommerce/backend/internal/inventory/model"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

func TestCartService_AddItem(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := persistence.NewMockCartRepository(ctrl)
	mockProdRepo := productPersistence.NewMockProductRepository(ctrl)
	mockInvRepo := inventoryPersistence.NewMockInventoryRepository(ctrl)
	logger := zap.NewNop()

	svc := NewCartService(mockRepo, mockProdRepo, mockInvRepo, logger)

	t.Run("add new item to cart", func(t *testing.T) {
		userID := uint(1)
		productID := uint(101)
		
		cart := &model.Cart{
			ID:     1,
			UserID: userID,
			Items:  []model.CartItem{},
		}

		product := &productModel.Product{
			ID:       productID,
			Name:     "Test Product",
			Price:    50.0,
			IsActive: true,
		}

		inventory := &inventoryModel.Inventory{
			ProductID:      productID,
			QuantityOnHand: 10,
		}

		mockRepo.EXPECT().FindByUserID(gomock.Any(), userID).Return(cart, nil).Times(2)
		mockProdRepo.EXPECT().GetByID(gomock.Any(), productID).Return(product, nil)
		mockInvRepo.EXPECT().FindByProductID(gomock.Any(), productID).Return(inventory, nil)
		mockRepo.EXPECT().GetItem(gomock.Any(), cart.ID, productID).Return(nil, gorm.ErrRecordNotFound)
		mockRepo.EXPECT().AddItem(gomock.Any(), gomock.Any()).Return(nil)

		resp, err := svc.AddItem(context.Background(), userID, model.AddToCartRequest{
			ProductID: productID,
			Quantity:  2,
		})

		assert.NoError(t, err)
		assert.NotNil(t, resp)
	})
}
