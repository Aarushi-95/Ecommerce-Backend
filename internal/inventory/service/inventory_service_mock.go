package service

import (
	context "context"
	reflect "reflect"

	types "github.com/ecommerce/backend/internal/common/types"
	model "github.com/ecommerce/backend/internal/inventory/model"
	gomock "go.uber.org/mock/gomock"
)

// MockInventoryService is a mock of InventoryService interface.
type MockInventoryService struct {
	ctrl     *gomock.Controller
	recorder *MockInventoryServiceMockRecorder
	isgomock struct{}
}

// MockInventoryServiceMockRecorder is the mock recorder for MockInventoryService.
type MockInventoryServiceMockRecorder struct {
	mock *MockInventoryService
}

// NewMockInventoryService creates a new mock instance.
func NewMockInventoryService(ctrl *gomock.Controller) *MockInventoryService {
	mock := &MockInventoryService{ctrl: ctrl}
	mock.recorder = &MockInventoryServiceMockRecorder{mock}
	return mock
}

// EXPECT returns an object that allows the caller to indicate expected use.
func (m *MockInventoryService) EXPECT() *MockInventoryServiceMockRecorder {
	return m.recorder
}

// AdjustStock mocks base method.
func (m *MockInventoryService) AdjustStock(ctx context.Context, productID uint, req model.AdjustStockRequest) (*model.InventoryResponse, error) {
	m.ctrl.T.Helper()
	ret := m.ctrl.Call(m, "AdjustStock", ctx, productID, req)
	ret0, _ := ret[0].(*model.InventoryResponse)
	ret1, _ := ret[1].(error)
	return ret0, ret1
}

// AdjustStock indicates an expected call of AdjustStock.
func (mr *MockInventoryServiceMockRecorder) AdjustStock(ctx, productID, req any) *gomock.Call {
	mr.mock.ctrl.T.Helper()
	return mr.mock.ctrl.RecordCallWithMethodType(mr.mock, "AdjustStock", reflect.TypeOf((*MockInventoryService)(nil).AdjustStock), ctx, productID, req)
}

// CommitStock mocks base method.
func (m *MockInventoryService) CommitStock(ctx context.Context, productID uint, quantity int, ref string) error {
	m.ctrl.T.Helper()
	ret := m.ctrl.Call(m, "CommitStock", ctx, productID, quantity, ref)
	ret0, _ := ret[0].(error)
	return ret0
}

// CommitStock indicates an expected call of CommitStock.
func (mr *MockInventoryServiceMockRecorder) CommitStock(ctx, productID, quantity, ref any) *gomock.Call {
	mr.mock.ctrl.T.Helper()
	return mr.mock.ctrl.RecordCallWithMethodType(mr.mock, "CommitStock", reflect.TypeOf((*MockInventoryService)(nil).CommitStock), ctx, productID, quantity, ref)
}

// GetByProductID mocks base method.
func (m *MockInventoryService) GetByProductID(ctx context.Context, productID uint) (*model.InventoryResponse, error) {
	m.ctrl.T.Helper()
	ret := m.ctrl.Call(m, "GetByProductID", ctx, productID)
	ret0, _ := ret[0].(*model.InventoryResponse)
	ret1, _ := ret[1].(error)
	return ret0, ret1
}

// GetByProductID indicates an expected call of GetByProductID.
func (mr *MockInventoryServiceMockRecorder) GetByProductID(ctx, productID any) *gomock.Call {
	mr.mock.ctrl.T.Helper()
	return mr.mock.ctrl.RecordCallWithMethodType(mr.mock, "GetByProductID", reflect.TypeOf((*MockInventoryService)(nil).GetByProductID), ctx, productID)
}

// ListInventory mocks base method.
func (m *MockInventoryService) ListInventory(ctx context.Context, query model.ListInventoryQuery) ([]model.InventoryResponse, types.PaginationInfo, error) {
	m.ctrl.T.Helper()
	ret := m.ctrl.Call(m, "ListInventory", ctx, query)
	ret0, _ := ret[0].([]model.InventoryResponse)
	ret1, _ := ret[1].(types.PaginationInfo)
	ret2, _ := ret[2].(error)
	return ret0, ret1, ret2
}

// ListInventory indicates an expected call of ListInventory.
func (mr *MockInventoryServiceMockRecorder) ListInventory(ctx, query any) *gomock.Call {
	mr.mock.ctrl.T.Helper()
	return mr.mock.ctrl.RecordCallWithMethodType(mr.mock, "ListInventory", reflect.TypeOf((*MockInventoryService)(nil).ListInventory), ctx, query)
}

// ReleaseStock mocks base method.
func (m *MockInventoryService) ReleaseStock(ctx context.Context, productID uint, quantity int, ref string) error {
	m.ctrl.T.Helper()
	ret := m.ctrl.Call(m, "ReleaseStock", ctx, productID, quantity, ref)
	ret0, _ := ret[0].(error)
	return ret0
}

// ReleaseStock indicates an expected call of ReleaseStock.
func (mr *MockInventoryServiceMockRecorder) ReleaseStock(ctx, productID, quantity, ref any) *gomock.Call {
	mr.mock.ctrl.T.Helper()
	return mr.mock.ctrl.RecordCallWithMethodType(mr.mock, "ReleaseStock", reflect.TypeOf((*MockInventoryService)(nil).ReleaseStock), ctx, productID, quantity, ref)
}

// ReserveStock mocks base method.
func (m *MockInventoryService) ReserveStock(ctx context.Context, req model.ReserveStockRequest) error {
	m.ctrl.T.Helper()
	ret := m.ctrl.Call(m, "ReserveStock", ctx, req)
	ret0, _ := ret[0].(error)
	return ret0
}

// ReserveStock indicates an expected call of ReserveStock.
func (mr *MockInventoryServiceMockRecorder) ReserveStock(ctx, req any) *gomock.Call {
	mr.mock.ctrl.T.Helper()
	return mr.mock.ctrl.RecordCallWithMethodType(mr.mock, "ReserveStock", reflect.TypeOf((*MockInventoryService)(nil).ReserveStock), ctx, req)
}

// SetStock mocks base method.
func (m *MockInventoryService) SetStock(ctx context.Context, req model.SetStockRequest) (*model.InventoryResponse, error) {
	m.ctrl.T.Helper()
	ret := m.ctrl.Call(m, "SetStock", ctx, req)
	ret0, _ := ret[0].(*model.InventoryResponse)
	ret1, _ := ret[1].(error)
	return ret0, ret1
}

// SetStock indicates an expected call of SetStock.
func (mr *MockInventoryServiceMockRecorder) SetStock(ctx, req any) *gomock.Call {
	mr.mock.ctrl.T.Helper()
	return mr.mock.ctrl.RecordCallWithMethodType(mr.mock, "SetStock", reflect.TypeOf((*MockInventoryService)(nil).SetStock), ctx, req)
}
