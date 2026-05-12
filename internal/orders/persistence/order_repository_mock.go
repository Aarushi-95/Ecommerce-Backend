package persistence

import (
	context "context"
	reflect "reflect"

	types "github.com/ecommerce/backend/internal/common/types"
	model "github.com/ecommerce/backend/internal/orders/model"
	gomock "go.uber.org/mock/gomock"
)

// MockOrderRepository is a mock of OrderRepository interface.
type MockOrderRepository struct {
	ctrl     *gomock.Controller
	recorder *MockOrderRepositoryMockRecorder
	isgomock struct{}
}

// MockOrderRepositoryMockRecorder is the mock recorder for MockOrderRepository.
type MockOrderRepositoryMockRecorder struct {
	mock *MockOrderRepository
}

// NewMockOrderRepository creates a new mock instance.
func NewMockOrderRepository(ctrl *gomock.Controller) *MockOrderRepository {
	mock := &MockOrderRepository{ctrl: ctrl}
	mock.recorder = &MockOrderRepositoryMockRecorder{mock}
	return mock
}

// EXPECT returns an object that allows the caller to indicate expected use.
func (m *MockOrderRepository) EXPECT() *MockOrderRepositoryMockRecorder {
	return m.recorder
}

// AddStatusHistory mocks base method.
func (m *MockOrderRepository) AddStatusHistory(ctx context.Context, h *model.OrderStatusHistory) error {
	m.ctrl.T.Helper()
	ret := m.ctrl.Call(m, "AddStatusHistory", ctx, h)
	ret0, _ := ret[0].(error)
	return ret0
}

// AddStatusHistory indicates an expected call of AddStatusHistory.
func (mr *MockOrderRepositoryMockRecorder) AddStatusHistory(ctx, h any) *gomock.Call {
	mr.mock.ctrl.T.Helper()
	return mr.mock.ctrl.RecordCallWithMethodType(mr.mock, "AddStatusHistory", reflect.TypeOf((*MockOrderRepository)(nil).AddStatusHistory), ctx, h)
}

// Create mocks base method.
func (m *MockOrderRepository) Create(ctx context.Context, entity *model.Order) error {
	m.ctrl.T.Helper()
	ret := m.ctrl.Call(m, "Create", ctx, entity)
	ret0, _ := ret[0].(error)
	return ret0
}

// Create indicates an expected call of Create.
func (mr *MockOrderRepositoryMockRecorder) Create(ctx, entity any) *gomock.Call {
	mr.mock.ctrl.T.Helper()
	return mr.mock.ctrl.RecordCallWithMethodType(mr.mock, "Create", reflect.TypeOf((*MockOrderRepository)(nil).Create), ctx, entity)
}

// Delete mocks base method.
func (m *MockOrderRepository) Delete(ctx context.Context, entity *model.Order) error {
	m.ctrl.T.Helper()
	ret := m.ctrl.Call(m, "Delete", ctx, entity)
	ret0, _ := ret[0].(error)
	return ret0
}

// Delete indicates an expected call of Delete.
func (mr *MockOrderRepositoryMockRecorder) Delete(ctx, entity any) *gomock.Call {
	mr.mock.ctrl.T.Helper()
	return mr.mock.ctrl.RecordCallWithMethodType(mr.mock, "Delete", reflect.TypeOf((*MockOrderRepository)(nil).Delete), ctx, entity)
}

// Exists mocks base method.
func (m *MockOrderRepository) Exists(ctx context.Context, ids []uint) (bool, error) {
	m.ctrl.T.Helper()
	ret := m.ctrl.Call(m, "Exists", ctx, ids)
	ret0, _ := ret[0].(bool)
	ret1, _ := ret[1].(error)
	return ret0, ret1
}

// Exists indicates an expected call of Exists.
func (mr *MockOrderRepositoryMockRecorder) Exists(ctx, ids any) *gomock.Call {
	mr.mock.ctrl.T.Helper()
	return mr.mock.ctrl.RecordCallWithMethodType(mr.mock, "Exists", reflect.TypeOf((*MockOrderRepository)(nil).Exists), ctx, ids)
}

// Find mocks base method.
func (m *MockOrderRepository) Find(ctx context.Context, conditions map[string]any) ([]model.Order, error) {
	m.ctrl.T.Helper()
	ret := m.ctrl.Call(m, "Find", ctx, conditions)
	ret0, _ := ret[0].([]model.Order)
	ret1, _ := ret[1].(error)
	return ret0, ret1
}

// Find indicates an expected call of Find.
func (mr *MockOrderRepositoryMockRecorder) Find(ctx, conditions any) *gomock.Call {
	mr.mock.ctrl.T.Helper()
	return mr.mock.ctrl.RecordCallWithMethodType(mr.mock, "Find", reflect.TypeOf((*MockOrderRepository)(nil).Find), ctx, conditions)
}

// GetAll mocks base method.
func (m *MockOrderRepository) GetAll(ctx context.Context, preloads ...string) ([]model.Order, error) {
	m.ctrl.T.Helper()
	varargs := []any{ctx}
	for _, a := range preloads {
		varargs = append(varargs, a)
	}
	ret := m.ctrl.Call(m, "GetAll", varargs...)
	ret0, _ := ret[0].([]model.Order)
	ret1, _ := ret[1].(error)
	return ret0, ret1
}

// GetAll indicates an expected call of GetAll.
func (mr *MockOrderRepositoryMockRecorder) GetAll(ctx any, preloads ...any) *gomock.Call {
	mr.mock.ctrl.T.Helper()
	varargs := append([]any{ctx}, preloads...)
	return mr.mock.ctrl.RecordCallWithMethodType(mr.mock, "GetAll", reflect.TypeOf((*MockOrderRepository)(nil).GetAll), varargs...)
}

// GetByID mocks base method.
func (m *MockOrderRepository) GetByID(ctx context.Context, id uint, preloads ...string) (*model.Order, error) {
	m.ctrl.T.Helper()
	varargs := []any{ctx, id}
	for _, a := range preloads {
		varargs = append(varargs, a)
	}
	ret := m.ctrl.Call(m, "GetByID", varargs...)
	ret0, _ := ret[0].(*model.Order)
	ret1, _ := ret[1].(error)
	return ret0, ret1
}

// GetByID indicates an expected call of GetByID.
func (mr *MockOrderRepositoryMockRecorder) GetByID(ctx, id any, preloads ...any) *gomock.Call {
	mr.mock.ctrl.T.Helper()
	varargs := append([]any{ctx, id}, preloads...)
	return mr.mock.ctrl.RecordCallWithMethodType(mr.mock, "GetByID", reflect.TypeOf((*MockOrderRepository)(nil).GetByID), varargs...)
}

// GetByIDs mocks base method.
func (m *MockOrderRepository) GetByIDs(ctx context.Context, ids []uint) ([]model.Order, error) {
	m.ctrl.T.Helper()
	ret := m.ctrl.Call(m, "GetByIDs", ctx, ids)
	ret0, _ := ret[0].([]model.Order)
	ret1, _ := ret[1].(error)
	return ret0, ret1
}

// GetByIDs indicates an expected call of GetByIDs.
func (mr *MockOrderRepositoryMockRecorder) GetByIDs(ctx, ids any) *gomock.Call {
	mr.mock.ctrl.T.Helper()
	return mr.mock.ctrl.RecordCallWithMethodType(mr.mock, "GetByIDs", reflect.TypeOf((*MockOrderRepository)(nil).GetByIDs), ctx, ids)
}

// GetOrderWithDetails mocks base method.
func (m *MockOrderRepository) GetOrderWithDetails(ctx context.Context, id uint) (*model.Order, error) {
	m.ctrl.T.Helper()
	ret := m.ctrl.Call(m, "GetOrderWithDetails", ctx, id)
	ret0, _ := ret[0].(*model.Order)
	ret1, _ := ret[1].(error)
	return ret0, ret1
}

// GetOrderWithDetails indicates an expected call of GetOrderWithDetails.
func (mr *MockOrderRepositoryMockRecorder) GetOrderWithDetails(ctx, id any) *gomock.Call {
	mr.mock.ctrl.T.Helper()
	return mr.mock.ctrl.RecordCallWithMethodType(mr.mock, "GetOrderWithDetails", reflect.TypeOf((*MockOrderRepository)(nil).GetOrderWithDetails), ctx, id)
}

// GetStatusHistory mocks base method.
func (m *MockOrderRepository) GetStatusHistory(ctx context.Context, orderID uint) ([]model.OrderStatusHistory, error) {
	m.ctrl.T.Helper()
	ret := m.ctrl.Call(m, "GetStatusHistory", ctx, orderID)
	ret0, _ := ret[0].([]model.OrderStatusHistory)
	ret1, _ := ret[1].(error)
	return ret0, ret1
}

// GetStatusHistory indicates an expected call of GetStatusHistory.
func (mr *MockOrderRepositoryMockRecorder) GetStatusHistory(ctx, orderID any) *gomock.Call {
	mr.mock.ctrl.T.Helper()
	return mr.mock.ctrl.RecordCallWithMethodType(mr.mock, "GetStatusHistory", reflect.TypeOf((*MockOrderRepository)(nil).GetStatusHistory), ctx, orderID)
}

// ListOrders mocks base method.
func (m *MockOrderRepository) ListOrders(ctx context.Context, filter string, pageSize *int, cursorIDs []int64, sortBy types.SortBy) ([]model.Order, types.PaginationInfo, error) {
	m.ctrl.T.Helper()
	ret := m.ctrl.Call(m, "ListOrders", ctx, filter, pageSize, cursorIDs, sortBy)
	ret0, _ := ret[0].([]model.Order)
	ret1, _ := ret[1].(types.PaginationInfo)
	ret2, _ := ret[2].(error)
	return ret0, ret1, ret2
}

// ListOrders indicates an expected call of ListOrders.
func (mr *MockOrderRepositoryMockRecorder) ListOrders(ctx, filter, pageSize, cursorIDs, sortBy any) *gomock.Call {
	mr.mock.ctrl.T.Helper()
	return mr.mock.ctrl.RecordCallWithMethodType(mr.mock, "ListOrders", reflect.TypeOf((*MockOrderRepository)(nil).ListOrders), ctx, filter, pageSize, cursorIDs, sortBy)
}

// ListWithPagination mocks base method.
func (m *MockOrderRepository) ListWithPagination(ctx context.Context, filter string, pageSize *int, cursorIDs []int64, sortBy types.SortBy, preloads ...string) ([]model.Order, types.PaginationInfo, error) {
	m.ctrl.T.Helper()
	varargs := []any{ctx, filter, pageSize, cursorIDs, sortBy}
	for _, a := range preloads {
		varargs = append(varargs, a)
	}
	ret := m.ctrl.Call(m, "ListWithPagination", varargs...)
	ret0, _ := ret[0].([]model.Order)
	ret1, _ := ret[1].(types.PaginationInfo)
	ret2, _ := ret[2].(error)
	return ret0, ret1, ret2
}

// ListWithPagination indicates an expected call of ListWithPagination.
func (mr *MockOrderRepositoryMockRecorder) ListWithPagination(ctx, filter, pageSize, cursorIDs, sortBy any, preloads ...any) *gomock.Call {
	mr.mock.ctrl.T.Helper()
	varargs := append([]any{ctx, filter, pageSize, cursorIDs, sortBy}, preloads...)
	return mr.mock.ctrl.RecordCallWithMethodType(mr.mock, "ListWithPagination", reflect.TypeOf((*MockOrderRepository)(nil).ListWithPagination), varargs...)
}

// Save mocks base method.
func (m *MockOrderRepository) Save(ctx context.Context, entity *model.Order) error {
	m.ctrl.T.Helper()
	ret := m.ctrl.Call(m, "Save", ctx, entity)
	ret0, _ := ret[0].(error)
	return ret0
}

// Save indicates an expected call of Save.
func (mr *MockOrderRepositoryMockRecorder) Save(ctx, entity any) *gomock.Call {
	mr.mock.ctrl.T.Helper()
	return mr.mock.ctrl.RecordCallWithMethodType(mr.mock, "Save", reflect.TypeOf((*MockOrderRepository)(nil).Save), ctx, entity)
}

// SaveAll mocks base method.
func (m *MockOrderRepository) SaveAll(ctx context.Context, entities *[]model.Order) error {
	m.ctrl.T.Helper()
	ret := m.ctrl.Call(m, "SaveAll", ctx, entities)
	ret0, _ := ret[0].(error)
	return ret0
}

// SaveAll indicates an expected call of SaveAll.
func (mr *MockOrderRepositoryMockRecorder) SaveAll(ctx, entities any) *gomock.Call {
	mr.mock.ctrl.T.Helper()
	return mr.mock.ctrl.RecordCallWithMethodType(mr.mock, "SaveAll", reflect.TypeOf((*MockOrderRepository)(nil).SaveAll), ctx, entities)
}

// SoftDelete mocks base method.
func (m *MockOrderRepository) SoftDelete(ctx context.Context, id uint) error {
	m.ctrl.T.Helper()
	ret := m.ctrl.Call(m, "SoftDelete", ctx, id)
	ret0, _ := ret[0].(error)
	return ret0
}

// SoftDelete indicates an expected call of SoftDelete.
func (mr *MockOrderRepositoryMockRecorder) SoftDelete(ctx, id any) *gomock.Call {
	mr.mock.ctrl.T.Helper()
	return mr.mock.ctrl.RecordCallWithMethodType(mr.mock, "SoftDelete", reflect.TypeOf((*MockOrderRepository)(nil).SoftDelete), ctx, id)
}

// Update mocks base method.
func (m *MockOrderRepository) Update(ctx context.Context, id uint, entity *model.Order) error {
	m.ctrl.T.Helper()
	ret := m.ctrl.Call(m, "Update", ctx, id, entity)
	ret0, _ := ret[0].(error)
	return ret0
}

// Update indicates an expected call of Update.
func (mr *MockOrderRepositoryMockRecorder) Update(ctx, id, entity any) *gomock.Call {
	mr.mock.ctrl.T.Helper()
	return mr.mock.ctrl.RecordCallWithMethodType(mr.mock, "Update", reflect.TypeOf((*MockOrderRepository)(nil).Update), ctx, id, entity)
}
