package service

import (
	"context"
	"testing"

	"github.com/ecommerce/backend/internal/common/persistence/repository"
	"github.com/ecommerce/backend/internal/inventory/model"
	"github.com/ecommerce/backend/internal/inventory/persistence"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
	"go.uber.org/zap"
)

func TestInventoryService_AdjustStock(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := persistence.NewMockInventoryRepository(ctrl)
	mockTxMgr := repository.NewMockTxManager(ctrl)
	logger := zap.NewNop()

	svc := NewInventoryService(mockRepo, mockTxMgr, logger)

	t.Run("successful adjustment", func(t *testing.T) {
		productID := uint(1)
		inv := &model.Inventory{
			ProductID:      productID,
			QuantityOnHand: 10,
		}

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
		productID := uint(1)
		inv := &model.Inventory{
			ProductID:      productID,
			QuantityOnHand: 2,
		}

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
}
