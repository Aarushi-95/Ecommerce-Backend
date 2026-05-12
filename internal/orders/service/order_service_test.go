package service

import (
	"context"
	"testing"

	"github.com/ecommerce/backend/internal/common/persistence/repository"
	"github.com/ecommerce/backend/internal/common/types"
	inventoryService "github.com/ecommerce/backend/internal/inventory/service"
	"github.com/ecommerce/backend/internal/orders/model"
	orderPersistence "github.com/ecommerce/backend/internal/orders/persistence"
	productModel "github.com/ecommerce/backend/internal/products/model"
	productPersistence "github.com/ecommerce/backend/internal/products/persistence"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
	"go.uber.org/mock/gomock"
	"go.uber.org/zap"
)

type OrderServiceTestSuite struct {
	suite.Suite
	ctrl        *gomock.Controller
	mockRepo    *orderPersistence.MockOrderRepository
	mockProdRepo *productPersistence.MockProductRepository
	mockInvSvc  *inventoryService.MockInventoryService
	mockTx      *repository.MockTxManager
	svc         OrderService
}

func (s *OrderServiceTestSuite) SetupTest() {
	s.ctrl = gomock.NewController(s.T())
	s.mockRepo = orderPersistence.NewMockOrderRepository(s.ctrl)
	s.mockProdRepo = productPersistence.NewMockProductRepository(s.ctrl)
	s.mockInvSvc = inventoryService.NewMockInventoryService(s.ctrl)
	s.mockTx = repository.NewMockTxManager(s.ctrl)
	s.svc = NewOrderService(s.mockRepo, s.mockProdRepo, s.mockInvSvc, s.mockTx, zap.NewNop())
}

func (s *OrderServiceTestSuite) TearDownTest() {
	s.ctrl.Finish()
}

func (s *OrderServiceTestSuite) TestCreateOrder_Success() {
	ctx := context.Background()
	userID := uint(1)
	req := model.CreateOrderRequest{
		ShippingAddress: "123 Street",
		Items: []model.CreateOrderItem{
			{ProductID: 10, Quantity: 2},
		},
	}

	product := &productModel.Product{
		ID:       10,
		Name:     "Product A",
		Price:    50.0,
		IsActive: true,
		SKU:      "SKU-A",
	}

	// Mock transaction wrapper
	s.mockTx.EXPECT().
		WithTransaction(ctx, gomock.Any()).
		DoAndReturn(func(ctx context.Context, fn func(ctx context.Context) error) error {
			return fn(ctx)
		})

	s.mockProdRepo.EXPECT().GetByID(gomock.Any(), uint(10)).Return(product, nil)
	s.mockRepo.EXPECT().Create(gomock.Any(), gomock.Any()).DoAndReturn(func(ctx context.Context, o *model.Order) error {
		o.ID = 100
		return nil
	})
	s.mockInvSvc.EXPECT().ReserveStock(gomock.Any(), gomock.Any()).Return(nil)
	s.mockRepo.EXPECT().AddStatusHistory(gomock.Any(), gomock.Any()).Return(nil)

	resp, err := s.svc.CreateOrder(ctx, userID, req)

	assert.NoError(s.T(), err)
	assert.NotNil(s.T(), resp)
	assert.Equal(s.T(), 100.0, resp.TotalAmount)
	assert.Equal(s.T(), string(types.OrderStatusPending), resp.Status)
}

func (s *OrderServiceTestSuite) TestTransitionStatus_ValidTransition() {
	ctx := context.Background()
	orderID := uint(100)
	order := &model.Order{
		ID:     orderID,
		Status: string(types.OrderStatusPending),
		Items:  []model.OrderItem{{ID: 1}},
		TotalAmount: 100.0,
	}

	req := model.UpdateOrderStatusRequest{
		Status: string(types.OrderStatusConfirmed),
		Reason: "Payment verified",
	}

	s.mockRepo.EXPECT().GetOrderWithDetails(ctx, orderID).Return(order, nil)

	// TransitionStatus starts a transaction via the callback in NewStateContext
	s.mockTx.EXPECT().
		WithTransaction(ctx, gomock.Any()).
		DoAndReturn(func(ctx context.Context, fn func(ctx context.Context) error) error {
			return fn(ctx)
		})

	s.mockRepo.EXPECT().Save(gomock.Any(), order).Return(nil)
	s.mockRepo.EXPECT().AddStatusHistory(gomock.Any(), gomock.Any()).Return(nil)

	resp, err := s.svc.TransitionStatus(ctx, orderID, req, 1)

	assert.NoError(s.T(), err)
	assert.Equal(s.T(), string(types.OrderStatusConfirmed), resp.Status)
}

func (s *OrderServiceTestSuite) TestTransitionStatus_InvalidTransition() {
	ctx := context.Background()
	orderID := uint(100)
	order := &model.Order{
		ID:     orderID,
		Status: string(types.OrderStatusPending),
	}

	// Pending -> Shipped is NOT a valid transition in our state machine
	req := model.UpdateOrderStatusRequest{
		Status: string(types.OrderStatusShipped),
	}

	s.mockRepo.EXPECT().GetOrderWithDetails(ctx, orderID).Return(order, nil)

	resp, err := s.svc.TransitionStatus(ctx, orderID, req, 1)

	assert.Error(s.T(), err)
	assert.Nil(s.T(), resp)
	assert.Contains(s.T(), err.Error(), "cannot transition")
}

func TestOrderServiceSuite(t *testing.T) {
	suite.Run(t, new(OrderServiceTestSuite))
}
