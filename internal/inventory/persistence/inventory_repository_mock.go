package persistence

import (
	context "context"
	reflect "reflect"

	types "github.com/ecommerce/backend/internal/common/types"
	model "github.com/ecommerce/backend/internal/inventory/model"
	gomock "go.uber.org/mock/gomock"
)

// MockInventoryRepository is a mock of InventoryRepository interface.
type MockInventoryRepository struct {
	ctrl     *gomock.Controller
	recorder *MockInventoryRepositoryMockRecorder
	isgomock struct{}
}

// MockInventoryRepositoryMockRecorder is the mock recorder for MockInventoryRepository.
type MockInventoryRepositoryMockRecorder struct {
	mock *MockInventoryRepository
}

// NewMockInventoryRepository creates a new mock instance.
func NewMockInventoryRepository(ctrl *gomock.Controller) *MockInventoryRepository {
	mock := &MockInventoryRepository{ctrl: ctrl}
	mock.recorder = &MockInventoryRepositoryMockRecorder{mock}
	return mock
}

// EXPECT returns an object that allows the caller to indicate expected use.
func (m *MockInventoryRepository) EXPECT() *MockInventoryRepositoryMockRecorder {
	return m.recorder
}

// AddLog mocks base method.
func (m *MockInventoryRepository) AddLog(ctx context.Context, log *model.InventoryLog) error {
	m.ctrl.T.Helper()
	ret := m.ctrl.Call(m, "AddLog", ctx, log)
	ret0, _ := ret[0].(error)
	return ret0
}

// AddLog indicates an expected call of AddLog.
func (mr *MockInventoryRepositoryMockRecorder) AddLog(ctx, log any) *gomock.Call {
	mr.mock.ctrl.T.Helper()
	return mr.mock.ctrl.RecordCallWithMethodType(mr.mock, "AddLog", reflect.TypeOf((*MockInventoryRepository)(nil).AddLog), ctx, log)
}

// Create mocks base method.
func (m *MockInventoryRepository) Create(ctx context.Context, entity *model.Inventory) error {
	m.ctrl.T.Helper()
	ret := m.ctrl.Call(m, "Create", ctx, entity)
	ret0, _ := ret[0].(error)
	return ret0
}

// Create indicates an expected call of Create.
func (mr *MockInventoryRepositoryMockRecorder) Create(ctx, entity any) *gomock.Call {
	mr.mock.ctrl.T.Helper()
	return mr.mock.ctrl.RecordCallWithMethodType(mr.mock, "Create", reflect.TypeOf((*MockInventoryRepository)(nil).Create), ctx, entity)
}

// Delete mocks base method.
func (m *MockInventoryRepository) Delete(ctx context.Context, entity *model.Inventory) error {
	m.ctrl.T.Helper()
	ret := m.ctrl.Call(m, "Delete", ctx, entity)
	ret0, _ := ret[0].(error)
	return ret0
}

// Delete indicates an expected call of Delete.
func (mr *MockInventoryRepositoryMockRecorder) Delete(ctx, entity any) *gomock.Call {
	mr.mock.ctrl.T.Helper()
	return mr.mock.ctrl.RecordCallWithMethodType(mr.mock, "Delete", reflect.TypeOf((*MockInventoryRepository)(nil).Delete), ctx, entity)
}

// Exists mocks base method.
func (m *MockInventoryRepository) Exists(ctx context.Context, ids []uint) (bool, error) {
	m.ctrl.T.Helper()
	ret := m.ctrl.Call(m, "Exists", ctx, ids)
	ret0, _ := ret[0].(bool)
	ret1, _ := ret[1].(error)
	return ret0, ret1
}

// Exists indicates an expected call of Exists.
func (mr *MockInventoryRepositoryMockRecorder) Exists(ctx, ids any) *gomock.Call {
	mr.mock.ctrl.T.Helper()
	return mr.mock.ctrl.RecordCallWithMethodType(mr.mock, "Exists", reflect.TypeOf((*MockInventoryRepository)(nil).Exists), ctx, ids)
}

// Find mocks base method.
func (m *MockInventoryRepository) Find(ctx context.Context, conditions map[string]any) ([]model.Inventory, error) {
	m.ctrl.T.Helper()
	ret := m.ctrl.Call(m, "Find", ctx, conditions)
	ret0, _ := ret[0].([]model.Inventory)
	ret1, _ := ret[1].(error)
	return ret0, ret1
}

// Find indicates an expected call of Find.
func (mr *MockInventoryRepositoryMockRecorder) Find(ctx, conditions any) *gomock.Call {
	mr.mock.ctrl.T.Helper()
	return mr.mock.ctrl.RecordCallWithMethodType(mr.mock, "Find", reflect.TypeOf((*MockInventoryRepository)(nil).Find), ctx, conditions)
}

// FindByProductID mocks base method.
func (m *MockInventoryRepository) FindByProductID(ctx context.Context, productID uint) (*model.Inventory, error) {
	m.ctrl.T.Helper()
	ret := m.ctrl.Call(m, "FindByProductID", ctx, productID)
	ret0, _ := ret[0].(*model.Inventory)
	ret1, _ := ret[1].(error)
	return ret0, ret1
}

// FindByProductID indicates an expected call of FindByProductID.
func (mr *MockInventoryRepositoryMockRecorder) FindByProductID(ctx, productID any) *gomock.Call {
	mr.mock.ctrl.T.Helper()
	return mr.mock.ctrl.RecordCallWithMethodType(mr.mock, "FindByProductID", reflect.TypeOf((*MockInventoryRepository)(nil).FindByProductID), ctx, productID)
}

// GetAll mocks base method.
func (m *MockInventoryRepository) GetAll(ctx context.Context, preloads ...string) ([]model.Inventory, error) {
	m.ctrl.T.Helper()
	varargs := []any{ctx}
	for _, a := range preloads {
		varargs = append(varargs, a)
	}
	ret := m.ctrl.Call(m, "GetAll", varargs...)
	ret0, _ := ret[0].([]model.Inventory)
	ret1, _ := ret[1].(error)
	return ret0, ret1
}

// GetAll indicates an expected call of GetAll.
func (mr *MockInventoryRepositoryMockRecorder) GetAll(ctx any, preloads ...any) *gomock.Call {
	mr.mock.ctrl.T.Helper()
	varargs := append([]any{ctx}, preloads...)
	return mr.mock.ctrl.RecordCallWithMethodType(mr.mock, "GetAll", reflect.TypeOf((*MockInventoryRepository)(nil).GetAll), varargs...)
}

// GetByID mocks base method.
func (m *MockInventoryRepository) GetByID(ctx context.Context, id uint, preloads ...string) (*model.Inventory, error) {
	m.ctrl.T.Helper()
	varargs := []any{ctx, id}
	for _, a := range preloads {
		varargs = append(varargs, a)
	}
	ret := m.ctrl.Call(m, "GetByID", varargs...)
	ret0, _ := ret[0].(*model.Inventory)
	ret1, _ := ret[1].(error)
	return ret0, ret1
}

// GetByID indicates an expected call of GetByID.
func (mr *MockInventoryRepositoryMockRecorder) GetByID(ctx, id any, preloads ...any) *gomock.Call {
	mr.mock.ctrl.T.Helper()
	varargs := append([]any{ctx, id}, preloads...)
	return mr.mock.ctrl.RecordCallWithMethodType(mr.mock, "GetByID", reflect.TypeOf((*MockInventoryRepository)(nil).GetByID), varargs...)
}

// GetByIDs mocks base method.
func (m *MockInventoryRepository) GetByIDs(ctx context.Context, ids []uint) ([]model.Inventory, error) {
	m.ctrl.T.Helper()
	ret := m.ctrl.Call(m, "GetByIDs", ctx, ids)
	ret0, _ := ret[0].([]model.Inventory)
	ret1, _ := ret[1].(error)
	return ret0, ret1
}

// GetByIDs indicates an expected call of GetByIDs.
func (mr *MockInventoryRepositoryMockRecorder) GetByIDs(ctx, ids any) *gomock.Call {
	mr.mock.ctrl.T.Helper()
	return mr.mock.ctrl.RecordCallWithMethodType(mr.mock, "GetByIDs", reflect.TypeOf((*MockInventoryRepository)(nil).GetByIDs), ctx, ids)
}

// ListInventory mocks base method.
func (m *MockInventoryRepository) ListInventory(ctx context.Context, filter string, pageSize *int, cursorIDs []int64, sortBy types.SortBy) ([]model.Inventory, types.PaginationInfo, error) {
	m.ctrl.T.Helper()
	ret := m.ctrl.Call(m, "ListInventory", ctx, filter, pageSize, cursorIDs, sortBy)
	ret0, _ := ret[0].([]model.Inventory)
	ret1, _ := ret[1].(types.PaginationInfo)
	ret2, _ := ret[2].(error)
	return ret0, ret1, ret2
}

// ListInventory indicates an expected call of ListInventory.
func (mr *MockInventoryRepositoryMockRecorder) ListInventory(ctx, filter, pageSize, cursorIDs, sortBy any) *gomock.Call {
	mr.mock.ctrl.T.Helper()
	return mr.mock.ctrl.RecordCallWithMethodType(mr.mock, "ListInventory", reflect.TypeOf((*MockInventoryRepository)(nil).ListInventory), ctx, filter, pageSize, cursorIDs, sortBy)
}

// ListWithPagination mocks base method.
func (m *MockInventoryRepository) ListWithPagination(ctx context.Context, filter string, pageSize *int, cursorIDs []int64, sortBy types.SortBy, preloads ...string) ([]model.Inventory, types.PaginationInfo, error) {
	m.ctrl.T.Helper()
	varargs := []any{ctx, filter, pageSize, cursorIDs, sortBy}
	for _, a := range preloads {
		varargs = append(varargs, a)
	}
	ret := m.ctrl.Call(m, "ListWithPagination", varargs...)
	ret0, _ := ret[0].([]model.Inventory)
	ret1, _ := ret[1].(types.PaginationInfo)
	ret2, _ := ret[2].(error)
	return ret0, ret1, ret2
}

// ListWithPagination indicates an expected call of ListWithPagination.
func (mr *MockInventoryRepositoryMockRecorder) ListWithPagination(ctx, filter, pageSize, cursorIDs, sortBy any, preloads ...any) *gomock.Call {
	mr.mock.ctrl.T.Helper()
	varargs := append([]any{ctx, filter, pageSize, cursorIDs, sortBy}, preloads...)
	return mr.mock.ctrl.RecordCallWithMethodType(mr.mock, "ListWithPagination", reflect.TypeOf((*MockInventoryRepository)(nil).ListWithPagination), varargs...)
}

// Save mocks base method.
func (m *MockInventoryRepository) Save(ctx context.Context, entity *model.Inventory) error {
	m.ctrl.T.Helper()
	ret := m.ctrl.Call(m, "Save", ctx, entity)
	ret0, _ := ret[0].(error)
	return ret0
}

// Save indicates an expected call of Save.
func (mr *MockInventoryRepositoryMockRecorder) Save(ctx, entity any) *gomock.Call {
	mr.mock.ctrl.T.Helper()
	return mr.mock.ctrl.RecordCallWithMethodType(mr.mock, "Save", reflect.TypeOf((*MockInventoryRepository)(nil).Save), ctx, entity)
}

// SaveAll mocks base method.
func (m *MockInventoryRepository) SaveAll(ctx context.Context, entities *[]model.Inventory) error {
	m.ctrl.T.Helper()
	ret := m.ctrl.Call(m, "SaveAll", ctx, entities)
	ret0, _ := ret[0].(error)
	return ret0
}

// SaveAll indicates an expected call of SaveAll.
func (mr *MockInventoryRepositoryMockRecorder) SaveAll(ctx, entities any) *gomock.Call {
	mr.mock.ctrl.T.Helper()
	return mr.mock.ctrl.RecordCallWithMethodType(mr.mock, "SaveAll", reflect.TypeOf((*MockInventoryRepository)(nil).SaveAll), ctx, entities)
}

// SoftDelete mocks base method.
func (m *MockInventoryRepository) SoftDelete(ctx context.Context, id uint) error {
	m.ctrl.T.Helper()
	ret := m.ctrl.Call(m, "SoftDelete", ctx, id)
	ret0, _ := ret[0].(error)
	return ret0
}

// SoftDelete indicates an expected call of SoftDelete.
func (mr *MockInventoryRepositoryMockRecorder) SoftDelete(ctx, id any) *gomock.Call {
	mr.mock.ctrl.T.Helper()
	return mr.mock.ctrl.RecordCallWithMethodType(mr.mock, "SoftDelete", reflect.TypeOf((*MockInventoryRepository)(nil).SoftDelete), ctx, id)
}

// Update mocks base method.
func (m *MockInventoryRepository) Update(ctx context.Context, id uint, entity *model.Inventory) error {
	m.ctrl.T.Helper()
	ret := m.ctrl.Call(m, "Update", ctx, id, entity)
	ret0, _ := ret[0].(error)
	return ret0
}

// Update indicates an expected call of Update.
func (mr *MockInventoryRepositoryMockRecorder) Update(ctx, id, entity any) *gomock.Call {
	mr.mock.ctrl.T.Helper()
	return mr.mock.ctrl.RecordCallWithMethodType(mr.mock, "Update", reflect.TypeOf((*MockInventoryRepository)(nil).Update), ctx, id, entity)
}
