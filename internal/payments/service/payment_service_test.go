package service

import (
	"context"
	"testing"

	"github.com/ecommerce/backend/internal/common/persistence/repository"
	orderModel "github.com/ecommerce/backend/internal/orders/model"
	orderPersistence "github.com/ecommerce/backend/internal/orders/persistence"
	orderService "github.com/ecommerce/backend/internal/orders/service"
	"github.com/ecommerce/backend/internal/payments/model"
	"github.com/ecommerce/backend/internal/payments/persistence"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
	"go.uber.org/zap"
)

func TestPaymentService_InitiatePayment(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := persistence.NewMockPaymentRepository(ctrl)
	mockOrderRepo := orderPersistence.NewMockOrderRepository(ctrl)
	mockOrderSvc := orderService.NewMockOrderService(ctrl)
	mockTxMgr := repository.NewMockTxManager(ctrl)
	mockGateway := NewMockPaymentGateway(ctrl)
	logger := zap.NewNop()

	// Set expectation BEFORE constructor calls it
	mockGateway.EXPECT().GetProviderName().Return("stripe").AnyTimes()

	gateways := []PaymentGateway{mockGateway}
	svc := NewPaymentService(mockRepo, mockOrderRepo, mockOrderSvc, gateways, mockTxMgr, logger)

	t.Run("successful initiation with gateway", func(t *testing.T) {
		userID := uint(1)
		orderID := uint(10)
		req := model.InitiatePaymentRequest{
			OrderID:  orderID,
			Provider: "stripe",
			Method:   "card",
		}

		order := &orderModel.Order{
			ID:          orderID,
			UserID:      userID,
			TotalAmount: 100.0,
			Currency:    "USD",
			Status:      "PENDING",
		}

		mockOrderRepo.EXPECT().GetByID(gomock.Any(), orderID).Return(order, nil)
		mockGateway.EXPECT().CreateTransaction(gomock.Any(), gomock.Any()).Return("pi_123", nil)
		mockRepo.EXPECT().Create(gomock.Any(), gomock.Any()).Return(nil)

		resp, err := svc.InitiatePayment(context.Background(), userID, req)

		assert.NoError(t, err)
		assert.Equal(t, "pi_123", resp.ProviderRef)
	})
}

func TestPaymentService_ConfirmPayment(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := persistence.NewMockPaymentRepository(ctrl)
	mockOrderRepo := orderPersistence.NewMockOrderRepository(ctrl)
	mockOrderSvc := orderService.NewMockOrderService(ctrl)
	mockTxMgr := repository.NewMockTxManager(ctrl)
	logger := zap.NewNop()

	svc := NewPaymentService(mockRepo, mockOrderRepo, mockOrderSvc, nil, mockTxMgr, logger)

	t.Run("successful confirmation", func(t *testing.T) {
		req := model.ConfirmPaymentRequest{
			ProviderRef: "TXN_123",
			Status:      "COMPLETED",
		}

		payment := &model.Payment{
			ID:          1,
			OrderID:     10,
			ProviderRef: "TXN_123",
			Status:      "PENDING",
		}

		mockTxMgr.EXPECT().WithTransaction(gomock.Any(), gomock.Any()).DoAndReturn(
			func(ctx context.Context, fn func(ctx context.Context) error) error {
				return fn(ctx)
			})

		mockRepo.EXPECT().FindByProviderRef(gomock.Any(), req.ProviderRef).Return(payment, nil)
		mockRepo.EXPECT().Save(gomock.Any(), gomock.Any()).Return(nil)
		mockOrderSvc.EXPECT().TransitionStatus(gomock.Any(), payment.OrderID, gomock.Any(), uint(0)).Return(nil, nil)

		resp, err := svc.ConfirmPayment(context.Background(), req)

		assert.NoError(t, err)
		assert.Equal(t, "COMPLETED", resp.Status)
	})
}
