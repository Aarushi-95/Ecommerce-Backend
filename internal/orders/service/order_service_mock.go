package service

import (
	context "context"
	reflect "reflect"

	types "github.com/ecommerce/backend/internal/common/types"
	model "github.com/ecommerce/backend/internal/orders/model"
	gomock "go.uber.org/mock/gomock"
)

// MockOrderService is a mock of OrderService interface.
type MockOrderService struct {
	ctrl     *gomock.Controller
	recorder *MockOrderServiceMockRecorder
	isgomock struct{}
}

// MockOrderServiceMockRecorder is the mock recorder for MockOrderService.
type MockOrderServiceMockRecorder struct {
	mock *MockOrderService
}

// NewMockOrderService creates a new mock instance.
func NewMockOrderService(ctrl *gomock.Controller) *MockOrderService {
	mock := &MockOrderService{ctrl: ctrl}
	mock.recorder = &MockOrderServiceMockRecorder{mock}
	return mock
}

// EXPECT returns an object that allows the caller to indicate expected use.
func (m *MockOrderService) EXPECT() *MockOrderServiceMockRecorder {
	return m.recorder
}

// CancelOrder mocks base method.
func (m *MockOrderService) CancelOrder(ctx context.Context, id, userID uint, reason string) (*model.OrderResponse, error) {
	m.ctrl.T.Helper()
	ret := m.ctrl.Call(m, "CancelOrder", ctx, id, userID, reason)
	ret0, _ := ret[0].(*model.OrderResponse)
	ret1, _ := ret[1].(error)
	return ret0, ret1
}

// CancelOrder indicates an expected call of CancelOrder.
func (mr *MockOrderServiceMockRecorder) CancelOrder(ctx, id, userID, reason any) *gomock.Call {
	mr.mock.ctrl.T.Helper()
	return mr.mock.ctrl.RecordCallWithMethodType(mr.mock, "CancelOrder", reflect.TypeOf((*MockOrderService)(nil).CancelOrder), ctx, id, userID, reason)
}

// CreateOrder mocks base method.
func (m *MockOrderService) CreateOrder(ctx context.Context, userID uint, req model.CreateOrderRequest) (*model.OrderResponse, error) {
	m.ctrl.T.Helper()
	ret := m.ctrl.Call(m, "CreateOrder", ctx, userID, req)
	ret0, _ := ret[0].(*model.OrderResponse)
	ret1, _ := ret[1].(error)
	return ret0, ret1
}

// CreateOrder indicates an expected call of CreateOrder.
func (mr *MockOrderServiceMockRecorder) CreateOrder(ctx, userID, req any) *gomock.Call {
	mr.mock.ctrl.T.Helper()
	return mr.mock.ctrl.RecordCallWithMethodType(mr.mock, "CreateOrder", reflect.TypeOf((*MockOrderService)(nil).CreateOrder), ctx, userID, req)
}

// GetOrderByID mocks base method.
func (m *MockOrderService) GetOrderByID(ctx context.Context, id, userID uint, role string) (*model.OrderResponse, error) {
	m.ctrl.T.Helper()
	ret := m.ctrl.Call(m, "GetOrderByID", ctx, id, userID, role)
	ret0, _ := ret[0].(*model.OrderResponse)
	ret1, _ := ret[1].(error)
	return ret0, ret1
}

// GetOrderByID indicates an expected call of GetOrderByID.
func (mr *MockOrderServiceMockRecorder) GetOrderByID(ctx, id, userID, role any) *gomock.Call {
	mr.mock.ctrl.T.Helper()
	return mr.mock.ctrl.RecordCallWithMethodType(mr.mock, "GetOrderByID", reflect.TypeOf((*MockOrderService)(nil).GetOrderByID), ctx, id, userID, role)
}

// GetStatusHistory mocks base method.
func (m *MockOrderService) GetStatusHistory(ctx context.Context, orderID uint) ([]model.OrderStatusHistory, error) {
	m.ctrl.T.Helper()
	ret := m.ctrl.Call(m, "GetStatusHistory", ctx, orderID)
	ret0, _ := ret[0].([]model.OrderStatusHistory)
	ret1, _ := ret[1].(error)
	return ret0, ret1
}

// GetStatusHistory indicates an expected call of GetStatusHistory.
func (mr *MockOrderServiceMockRecorder) GetStatusHistory(ctx, orderID any) *gomock.Call {
	mr.mock.ctrl.T.Helper()
	return mr.mock.ctrl.RecordCallWithMethodType(mr.mock, "GetStatusHistory", reflect.TypeOf((*MockOrderService)(nil).GetStatusHistory), ctx, orderID)
}

// ListOrders mocks base method.
func (m *MockOrderService) ListOrders(ctx context.Context, query model.ListOrdersQuery, callerID uint, role string) ([]model.OrderResponse, types.PaginationInfo, error) {
	m.ctrl.T.Helper()
	ret := m.ctrl.Call(m, "ListOrders", ctx, query, callerID, role)
	ret0, _ := ret[0].([]model.OrderResponse)
	ret1, _ := ret[1].(types.PaginationInfo)
	ret2, _ := ret[2].(error)
	return ret0, ret1, ret2
}

// ListOrders indicates an expected call of ListOrders.
func (mr *MockOrderServiceMockRecorder) ListOrders(ctx, query, callerID, role any) *gomock.Call {
	mr.mock.ctrl.T.Helper()
	return mr.mock.ctrl.RecordCallWithMethodType(mr.mock, "ListOrders", reflect.TypeOf((*MockOrderService)(nil).ListOrders), ctx, query, callerID, role)
}

// TransitionStatus mocks base method.
func (m *MockOrderService) TransitionStatus(ctx context.Context, id uint, req model.UpdateOrderStatusRequest, changedByID uint) (*model.OrderResponse, error) {
	m.ctrl.T.Helper()
	ret := m.ctrl.Call(m, "TransitionStatus", ctx, id, req, changedByID)
	ret0, _ := ret[0].(*model.OrderResponse)
	ret1, _ := ret[1].(error)
	return ret0, ret1
}

// TransitionStatus indicates an expected call of TransitionStatus.
func (mr *MockOrderServiceMockRecorder) TransitionStatus(ctx, id, req, changedByID any) *gomock.Call {
	mr.mock.ctrl.T.Helper()
	return mr.mock.ctrl.RecordCallWithMethodType(mr.mock, "TransitionStatus", reflect.TypeOf((*MockOrderService)(nil).TransitionStatus), ctx, id, req, changedByID)
}
