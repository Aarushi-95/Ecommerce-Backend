package service

import (
	"context"
	"errors"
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

func setupPaymentSvc(ctrl *gomock.Controller) (PaymentService, *persistence.MockPaymentRepository, *orderPersistence.MockOrderRepository, *orderService.MockOrderService, *repository.MockTxManager) {
	mockRepo := persistence.NewMockPaymentRepository(ctrl)
	mockOrderRepo := orderPersistence.NewMockOrderRepository(ctrl)
	mockOrderSvc := orderService.NewMockOrderService(ctrl)
	mockTxMgr := repository.NewMockTxManager(ctrl)
	mockGateway := NewMockPaymentGateway(ctrl)
	mockGateway.EXPECT().GetProviderName().Return("stripe").AnyTimes()
	gateways := []PaymentGateway{mockGateway}
	svc := NewPaymentService(mockRepo, mockOrderRepo, mockOrderSvc, gateways, mockTxMgr, zap.NewNop())
	return svc, mockRepo, mockOrderRepo, mockOrderSvc, mockTxMgr
}

func TestPaymentService_InitiatePayment(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := persistence.NewMockPaymentRepository(ctrl)
	mockOrderRepo := orderPersistence.NewMockOrderRepository(ctrl)
	mockOrderSvc := orderService.NewMockOrderService(ctrl)
	mockTxMgr := repository.NewMockTxManager(ctrl)
	mockGateway := NewMockPaymentGateway(ctrl)
	mockGateway.EXPECT().GetProviderName().Return("stripe").AnyTimes()
	gateways := []PaymentGateway{mockGateway}
	svc := NewPaymentService(mockRepo, mockOrderRepo, mockOrderSvc, gateways, mockTxMgr, zap.NewNop())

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

	t.Run("order not found", func(t *testing.T) {
		userID := uint(1)
		req := model.InitiatePaymentRequest{OrderID: 999, Provider: "stripe"}

		mockOrderRepo.EXPECT().GetByID(gomock.Any(), uint(999)).Return(nil, errors.New("not found"))

		resp, err := svc.InitiatePayment(context.Background(), userID, req)

		assert.Error(t, err)
		assert.Nil(t, resp)
	})

	t.Run("forbidden - order belongs to different user", func(t *testing.T) {
		userID := uint(1)
		orderID := uint(10)
		req := model.InitiatePaymentRequest{OrderID: orderID, Provider: "stripe"}

		order := &orderModel.Order{
			ID:     orderID,
			UserID: 99, // different user
			Status: "PENDING",
		}

		mockOrderRepo.EXPECT().GetByID(gomock.Any(), orderID).Return(order, nil)

		resp, err := svc.InitiatePayment(context.Background(), userID, req)

		assert.Error(t, err)
		assert.Nil(t, resp)
		assert.Contains(t, err.Error(), "access")
	})

	t.Run("order not in PENDING status", func(t *testing.T) {
		userID := uint(1)
		orderID := uint(10)
		req := model.InitiatePaymentRequest{OrderID: orderID, Provider: "stripe"}

		order := &orderModel.Order{
			ID:     orderID,
			UserID: userID,
			Status: "CONFIRMED", // already confirmed
		}

		mockOrderRepo.EXPECT().GetByID(gomock.Any(), orderID).Return(order, nil)

		resp, err := svc.InitiatePayment(context.Background(), userID, req)

		assert.Error(t, err)
		assert.Nil(t, resp)
		assert.Contains(t, err.Error(), "pending")
	})

	t.Run("gateway failure", func(t *testing.T) {
		userID := uint(1)
		orderID := uint(20)
		req := model.InitiatePaymentRequest{OrderID: orderID, Provider: "stripe"}

		order := &orderModel.Order{
			ID:     orderID,
			UserID: userID,
			Status: "PENDING",
		}

		mockOrderRepo.EXPECT().GetByID(gomock.Any(), orderID).Return(order, nil)
		mockGateway.EXPECT().CreateTransaction(gomock.Any(), gomock.Any()).Return("", errors.New("gateway timeout"))

		resp, err := svc.InitiatePayment(context.Background(), userID, req)

		assert.Error(t, err)
		assert.Nil(t, resp)
	})
}

func TestPaymentService_ConfirmPayment(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := persistence.NewMockPaymentRepository(ctrl)
	mockOrderRepo := orderPersistence.NewMockOrderRepository(ctrl)
	mockOrderSvc := orderService.NewMockOrderService(ctrl)
	mockTxMgr := repository.NewMockTxManager(ctrl)
	svc := NewPaymentService(mockRepo, mockOrderRepo, mockOrderSvc, nil, mockTxMgr, zap.NewNop())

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

	t.Run("payment not found", func(t *testing.T) {
		req := model.ConfirmPaymentRequest{ProviderRef: "NONEXISTENT", Status: "COMPLETED"}

		mockTxMgr.EXPECT().WithTransaction(gomock.Any(), gomock.Any()).DoAndReturn(
			func(ctx context.Context, fn func(ctx context.Context) error) error {
				return fn(ctx)
			})

		mockRepo.EXPECT().FindByProviderRef(gomock.Any(), req.ProviderRef).Return(nil, errors.New("not found"))

		resp, err := svc.ConfirmPayment(context.Background(), req)

		assert.Error(t, err)
		assert.Nil(t, resp)
	})

	t.Run("already processed payment", func(t *testing.T) {
		req := model.ConfirmPaymentRequest{ProviderRef: "TXN_DONE", Status: "COMPLETED"}

		payment := &model.Payment{
			ID:          2,
			ProviderRef: "TXN_DONE",
			Status:      "COMPLETED", // already processed
		}

		mockTxMgr.EXPECT().WithTransaction(gomock.Any(), gomock.Any()).DoAndReturn(
			func(ctx context.Context, fn func(ctx context.Context) error) error {
				return fn(ctx)
			})

		mockRepo.EXPECT().FindByProviderRef(gomock.Any(), req.ProviderRef).Return(payment, nil)

		resp, err := svc.ConfirmPayment(context.Background(), req)

		assert.Error(t, err)
		assert.Nil(t, resp)
		assert.Contains(t, err.Error(), "already processed")
	})

	t.Run("failed payment (no order transition)", func(t *testing.T) {
		req := model.ConfirmPaymentRequest{ProviderRef: "TXN_FAIL", Status: "FAILED"}

		payment := &model.Payment{
			ID:          3,
			OrderID:     30,
			ProviderRef: "TXN_FAIL",
			Status:      "PENDING",
		}

		mockTxMgr.EXPECT().WithTransaction(gomock.Any(), gomock.Any()).DoAndReturn(
			func(ctx context.Context, fn func(ctx context.Context) error) error {
				return fn(ctx)
			})

		mockRepo.EXPECT().FindByProviderRef(gomock.Any(), req.ProviderRef).Return(payment, nil)
		mockRepo.EXPECT().Save(gomock.Any(), gomock.Any()).Return(nil)
		// No TransitionStatus call expected since status != COMPLETED

		resp, err := svc.ConfirmPayment(context.Background(), req)

		assert.NoError(t, err)
		assert.Equal(t, "FAILED", resp.Status)
	})
}
