package service

import (
	"context"
	"errors"
	"testing"

	"github.com/ecommerce/backend/internal/common/persistence/repository"
	"github.com/ecommerce/backend/internal/inventory/model"
	"github.com/ecommerce/backend/internal/inventory/persistence"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

func setupInventorySvc(ctrl *gomock.Controller) (InventoryService, *persistence.MockInventoryRepository, *repository.MockTxManager) {
	mockRepo := persistence.NewMockInventoryRepository(ctrl)
	mockTxMgr := repository.NewMockTxManager(ctrl)
	svc := NewInventoryService(mockRepo, mockTxMgr, zap.NewNop())
	return svc, mockRepo, mockTxMgr
}

func TestInventoryService_AdjustStock(t *testing.T) {
	t.Run("successful positive adjustment", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		svc, mockRepo, mockTxMgr := setupInventorySvc(ctrl)

		productID := uint(1)
		inv := &model.Inventory{ProductID: productID, QuantityOnHand: 10}

		mockTxMgr.EXPECT().WithTransaction(gomock.Any(), gomock.Any()).DoAndReturn(
			func(ctx context.Context, fn func(ctx context.Context) error) error {
				return fn(ctx)
			})

		mockRepo.EXPECT().FindByProductID(gomock.Any(), productID).Return(inv, nil)
		mockRepo.EXPECT().Save(gomock.Any(), gomock.Any()).Return(nil)
		mockRepo.EXPECT().AddLog(gomock.Any(), gomock.Any()).Return(nil)

		resp, err := svc.AdjustStock(context.Background(), productID, model.AdjustStockRequest{
			Change: 5,
			Reason: "Restock",
		})

		assert.NoError(t, err)
		assert.Equal(t, 15, resp.QuantityOnHand)
	})

	t.Run("insufficient stock for negative adjustment", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		svc, mockRepo, mockTxMgr := setupInventorySvc(ctrl)

		productID := uint(1)
		inv := &model.Inventory{ProductID: productID, QuantityOnHand: 2}

		mockTxMgr.EXPECT().WithTransaction(gomock.Any(), gomock.Any()).DoAndReturn(
			func(ctx context.Context, fn func(ctx context.Context) error) error {
				return fn(ctx)
			})

		mockRepo.EXPECT().FindByProductID(gomock.Any(), productID).Return(inv, nil)

		resp, err := svc.AdjustStock(context.Background(), productID, model.AdjustStockRequest{
			Change: -5,
			Reason: "Sale",
		})

		assert.Error(t, err)
		assert.Nil(t, resp)
		assert.Contains(t, err.Error(), "insufficient stock")
	})

	t.Run("product inventory not found", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		svc, mockRepo, mockTxMgr := setupInventorySvc(ctrl)

		productID := uint(999)

		mockTxMgr.EXPECT().WithTransaction(gomock.Any(), gomock.Any()).DoAndReturn(
			func(ctx context.Context, fn func(ctx context.Context) error) error {
				return fn(ctx)
			})

		mockRepo.EXPECT().FindByProductID(gomock.Any(), productID).Return(nil, errors.New("record not found"))

		resp, err := svc.AdjustStock(context.Background(), productID, model.AdjustStockRequest{
			Change: 5,
			Reason: "Restock",
		})

		assert.Error(t, err)
		assert.Nil(t, resp)
	})

	t.Run("save failure rolls back", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		svc, mockRepo, mockTxMgr := setupInventorySvc(ctrl)

		productID := uint(2)
		inv := &model.Inventory{ProductID: productID, QuantityOnHand: 20}

		mockTxMgr.EXPECT().WithTransaction(gomock.Any(), gomock.Any()).DoAndReturn(
			func(ctx context.Context, fn func(ctx context.Context) error) error {
				return fn(ctx)
			})

		mockRepo.EXPECT().FindByProductID(gomock.Any(), productID).Return(inv, nil)
		mockRepo.EXPECT().Save(gomock.Any(), gomock.Any()).Return(errors.New("db write error"))

		resp, err := svc.AdjustStock(context.Background(), productID, model.AdjustStockRequest{
			Change: 10,
			Reason: "Restock",
		})

		assert.Error(t, err)
		assert.Nil(t, resp)
	})
}

func TestInventoryService_SetStock(t *testing.T) {
	t.Run("set stock for new product (create)", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		svc, mockRepo, _ := setupInventorySvc(ctrl)

		productID := uint(10)

		mockRepo.EXPECT().FindByProductID(gomock.Any(), productID).Return(nil, gorm.ErrRecordNotFound)
		mockRepo.EXPECT().Create(gomock.Any(), gomock.Any()).Return(nil)
		mockRepo.EXPECT().AddLog(gomock.Any(), gomock.Any()).Return(nil)

		resp, err := svc.SetStock(context.Background(), model.SetStockRequest{
			ProductID:      productID,
			QuantityOnHand: 50,
		})

		assert.NoError(t, err)
		assert.NotNil(t, resp)
	})

	t.Run("set stock for existing product (update)", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		svc, mockRepo, _ := setupInventorySvc(ctrl)

		productID := uint(11)
		existing := &model.Inventory{ID: 11, ProductID: productID, QuantityOnHand: 20}

		mockRepo.EXPECT().FindByProductID(gomock.Any(), productID).Return(existing, nil)
		mockRepo.EXPECT().Save(gomock.Any(), gomock.Any()).Return(nil)
		mockRepo.EXPECT().AddLog(gomock.Any(), gomock.Any()).Return(nil)

		resp, err := svc.SetStock(context.Background(), model.SetStockRequest{
			ProductID:      productID,
			QuantityOnHand: 100,
		})

		assert.NoError(t, err)
		assert.NotNil(t, resp)
	})
}
