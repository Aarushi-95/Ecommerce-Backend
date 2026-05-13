package service

import (
	"context"
	"fmt"
	"time"

	"github.com/ecommerce/backend/internal/common/apperror"
	"github.com/ecommerce/backend/internal/common/persistence/repository"
	"github.com/ecommerce/backend/internal/common/types"
	orderPersistence "github.com/ecommerce/backend/internal/orders/persistence"
	orderService "github.com/ecommerce/backend/internal/orders/service"
	orderModel "github.com/ecommerce/backend/internal/orders/model"
	"github.com/ecommerce/backend/internal/payments/model"
	"github.com/ecommerce/backend/internal/payments/persistence"
	"go.uber.org/zap"
)

//go:generate mockgen -source=payment_service.go -destination=payment_service_mock.go -package=service
type PaymentService interface {
	InitiatePayment(ctx context.Context, userID uint, req model.InitiatePaymentRequest) (*model.PaymentResponse, error)
	ConfirmPayment(ctx context.Context, req model.ConfirmPaymentRequest) (*model.PaymentResponse, error)
	GetPaymentByID(ctx context.Context, id uint, userID uint, role string) (*model.PaymentResponse, error)
}

type paymentServiceImpl struct {
	repo        persistence.PaymentRepository
	orderRepo   orderPersistence.OrderRepository
	orderSvc    orderService.OrderService
	gateways    map[string]PaymentGateway
	txManager   repository.TxManager
	logger      *zap.Logger
}

func NewPaymentService(
	repo persistence.PaymentRepository,
	orderRepo orderPersistence.OrderRepository,
	orderSvc orderService.OrderService,
	gateways []PaymentGateway,
	txManager repository.TxManager,
	logger *zap.Logger,
) PaymentService {
	gatewayMap := make(map[string]PaymentGateway)
	for _, g := range gateways {
		gatewayMap[g.GetProviderName()] = g
	}

	return &paymentServiceImpl{
		repo:      repo,
		orderRepo: orderRepo,
		orderSvc:  orderSvc,
		gateways:  gatewayMap,
		txManager: txManager,
		logger:    logger,
	}
}

func (s *paymentServiceImpl) InitiatePayment(ctx context.Context, userID uint, req model.InitiatePaymentRequest) (*model.PaymentResponse, error) {
	order, err := s.orderRepo.GetByID(ctx, req.OrderID)
	if err != nil {
		return nil, apperror.MapGORMErrorWithMessage(err, "order not found")
	}

	if order.UserID != userID {
		return nil, apperror.NewForbiddenError("you do not have access to this order")
	}

	if order.Status != string(types.OrderStatusPending) {
		return nil, apperror.NewBadRequestError("order is not in pending status")
	}

	payment := &model.Payment{
		OrderID:  req.OrderID,
		UserID:   userID,
		Amount:   order.TotalAmount,
		Currency: order.Currency,
		Status:   "PENDING",
		Provider: req.Provider,
		Method:   req.Method,
	}

	// Call external gateway if available
	if gateway, ok := s.gateways[req.Provider]; ok {
		ref, err := gateway.CreateTransaction(ctx, payment)
		if err != nil {
			s.logger.Error("failed to initiate external payment", zap.Error(err), zap.String("provider", req.Provider))
			return nil, apperror.NewInternalServerError(fmt.Sprintf("failed to initiate payment with %s: %v", req.Provider, err))
		}
		payment.ProviderRef = ref
	} else {
		// Fallback to internal mock ref
		payment.ProviderRef = fmt.Sprintf("%s_%d_%d", req.Provider, req.OrderID, time.Now().Unix())
	}

	if err := s.repo.Create(ctx, payment); err != nil {
		return nil, apperror.MapGORMError(err)
	}

	return s.toResponse(payment), nil
}

func (s *paymentServiceImpl) ConfirmPayment(ctx context.Context, req model.ConfirmPaymentRequest) (*model.PaymentResponse, error) {
	var payment *model.Payment
	err := s.txManager.WithTransaction(ctx, func(txCtx context.Context) error {
		var err error
		payment, err = s.repo.FindByProviderRef(txCtx, req.ProviderRef)
		if err != nil {
			return apperror.NewNotFoundError("payment not found")
		}

		if payment.Status != "PENDING" {
			return apperror.NewBadRequestError("payment is already processed")
		}

		payment.Status = req.Status
		payment.FailureReason = req.Reason
		if err := s.repo.Save(txCtx, payment); err != nil {
			return apperror.MapGORMError(err)
		}

		if req.Status == "COMPLETED" {
			_, err = s.orderSvc.TransitionStatus(txCtx, payment.OrderID, orderModel.UpdateOrderStatusRequest{
				Status: string(types.OrderStatusConfirmed),
				Reason: "Payment completed",
			}, 0) // System update
			if err != nil {
				return err
			}
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return s.toResponse(payment), nil
}

func (s *paymentServiceImpl) GetPaymentByID(ctx context.Context, id uint, userID uint, role string) (*model.PaymentResponse, error) {
	payment, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, apperror.NewNotFoundError("payment not found")
	}

	if role != "ADMIN" && payment.UserID != userID {
		return nil, apperror.NewForbiddenError("access denied")
	}

	return s.toResponse(payment), nil
}

func (s *paymentServiceImpl) toResponse(p *model.Payment) *model.PaymentResponse {
	return &model.PaymentResponse{
		ID:             p.ID,
		OrderID:        p.OrderID,
		UserID:         p.UserID,
		Amount:         p.Amount,
		Currency:       p.Currency,
		Status:         p.Status,
		Provider:       p.Provider,
		ProviderRef:    p.ProviderRef,
		Method:         p.Method,
		FailureReason:  p.FailureReason,
		RefundedAmount: p.RefundedAmount,
		CreatedAt:      p.CreatedAt,
		UpdatedAt:      p.UpdatedAt,
	}
}
