package service

import (
	"context"
	"errors"
	"testing"

	"github.com/ecommerce/backend/internal/cart/model"
	"github.com/ecommerce/backend/internal/cart/persistence"
	inventoryModel "github.com/ecommerce/backend/internal/inventory/model"
	inventoryPersistence "github.com/ecommerce/backend/internal/inventory/persistence"
	productModel "github.com/ecommerce/backend/internal/products/model"
	productPersistence "github.com/ecommerce/backend/internal/products/persistence"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

func setupCartSvc(ctrl *gomock.Controller) (CartService, *persistence.MockCartRepository, *productPersistence.MockProductRepository, *inventoryPersistence.MockInventoryRepository) {
	mockRepo := persistence.NewMockCartRepository(ctrl)
	mockProdRepo := productPersistence.NewMockProductRepository(ctrl)
	mockInvRepo := inventoryPersistence.NewMockInventoryRepository(ctrl)
	svc := NewCartService(mockRepo, mockProdRepo, mockInvRepo, zap.NewNop())
	return svc, mockRepo, mockProdRepo, mockInvRepo
}

func TestCartService_AddItem(t *testing.T) {
	t.Run("add new item to cart", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		svc, mockRepo, mockProdRepo, mockInvRepo := setupCartSvc(ctrl)

		userID := uint(1)
		productID := uint(101)

		cart := &model.Cart{ID: 1, UserID: userID, Items: []model.CartItem{}}
		product := &productModel.Product{ID: productID, Name: "Test Product", Price: 50.0, IsActive: true}
		inventory := &inventoryModel.Inventory{ProductID: productID, QuantityOnHand: 10}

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

	t.Run("product not found", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		svc, _, mockProdRepo, _ := setupCartSvc(ctrl)

		userID := uint(2)
		productID := uint(999)

		mockProdRepo.EXPECT().GetByID(gomock.Any(), productID).Return(nil, gorm.ErrRecordNotFound)

		resp, err := svc.AddItem(context.Background(), userID, model.AddToCartRequest{
			ProductID: productID,
			Quantity:  1,
		})

		assert.Error(t, err)
		assert.Nil(t, resp)
	})

	t.Run("insufficient stock", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		svc, mockRepo, mockProdRepo, mockInvRepo := setupCartSvc(ctrl)

		userID := uint(3)
		productID := uint(102)

		cart := &model.Cart{ID: 3, UserID: userID, Items: []model.CartItem{}}
		product := &productModel.Product{ID: productID, Price: 50.0, IsActive: true}
		inventory := &inventoryModel.Inventory{ProductID: productID, QuantityOnHand: 1}

		mockRepo.EXPECT().FindByUserID(gomock.Any(), userID).Return(cart, nil)
		mockProdRepo.EXPECT().GetByID(gomock.Any(), productID).Return(product, nil)
		mockInvRepo.EXPECT().FindByProductID(gomock.Any(), productID).Return(inventory, nil)
		mockRepo.EXPECT().GetItem(gomock.Any(), cart.ID, productID).Return(nil, gorm.ErrRecordNotFound)

		resp, err := svc.AddItem(context.Background(), userID, model.AddToCartRequest{
			ProductID: productID,
			Quantity:  10, // more than available (1)
		})

		assert.Error(t, err)
		assert.Nil(t, resp)
	})

	t.Run("inactive product", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		svc, _, mockProdRepo, _ := setupCartSvc(ctrl)

		userID := uint(4)
		productID := uint(103)

		product := &productModel.Product{ID: productID, IsActive: false}

		mockProdRepo.EXPECT().GetByID(gomock.Any(), productID).Return(product, nil)

		resp, err := svc.AddItem(context.Background(), userID, model.AddToCartRequest{
			ProductID: productID,
			Quantity:  1,
		})

		assert.Error(t, err)
		assert.Nil(t, resp)
	})
}

func TestCartService_RemoveItem(t *testing.T) {
	t.Run("successful remove", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		svc, mockRepo, _, _ := setupCartSvc(ctrl)

		userID := uint(1)
		productID := uint(101)

		cart := &model.Cart{
			ID:     1,
			UserID: userID,
			Items: []model.CartItem{
				{CartID: 1, ProductID: productID, Quantity: 2},
			},
		}

		mockRepo.EXPECT().FindByUserID(gomock.Any(), userID).Return(cart, nil).Times(2)
		mockRepo.EXPECT().DeleteItem(gomock.Any(), cart.ID, productID).Return(nil)

		resp, err := svc.RemoveItem(context.Background(), userID, productID)

		assert.NoError(t, err)
		assert.NotNil(t, resp)
	})

	t.Run("cart not found", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		svc, mockRepo, _, _ := setupCartSvc(ctrl)

		userID := uint(99)
		mockRepo.EXPECT().FindByUserID(gomock.Any(), userID).Return(nil, errors.New("not found"))

		resp, err := svc.RemoveItem(context.Background(), userID, 1)

		assert.Error(t, err)
		assert.Nil(t, resp)
	})
}
