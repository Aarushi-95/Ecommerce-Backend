package service

import (
	context "context"
	reflect "reflect"

	model "github.com/ecommerce/backend/internal/payments/model"
	gomock "go.uber.org/mock/gomock"
)

// MockPaymentService is a mock of PaymentService interface.
type MockPaymentService struct {
	ctrl     *gomock.Controller
	recorder *MockPaymentServiceMockRecorder
	isgomock struct{}
}

// MockPaymentServiceMockRecorder is the mock recorder for MockPaymentService.
type MockPaymentServiceMockRecorder struct {
	mock *MockPaymentService
}

// NewMockPaymentService creates a new mock instance.
func NewMockPaymentService(ctrl *gomock.Controller) *MockPaymentService {
	mock := &MockPaymentService{ctrl: ctrl}
	mock.recorder = &MockPaymentServiceMockRecorder{mock}
	return mock
}

// EXPECT returns an object that allows the caller to indicate expected use.
func (m *MockPaymentService) EXPECT() *MockPaymentServiceMockRecorder {
	return m.recorder
}

// ConfirmPayment mocks base method.
func (m *MockPaymentService) ConfirmPayment(ctx context.Context, req model.ConfirmPaymentRequest) (*model.PaymentResponse, error) {
	m.ctrl.T.Helper()
	ret := m.ctrl.Call(m, "ConfirmPayment", ctx, req)
	ret0, _ := ret[0].(*model.PaymentResponse)
	ret1, _ := ret[1].(error)
	return ret0, ret1
}

// ConfirmPayment indicates an expected call of ConfirmPayment.
func (mr *MockPaymentServiceMockRecorder) ConfirmPayment(ctx, req any) *gomock.Call {
	mr.mock.ctrl.T.Helper()
	return mr.mock.ctrl.RecordCallWithMethodType(mr.mock, "ConfirmPayment", reflect.TypeOf((*MockPaymentService)(nil).ConfirmPayment), ctx, req)
}

// GetPaymentByID mocks base method.
func (m *MockPaymentService) GetPaymentByID(ctx context.Context, id, userID uint, role string) (*model.PaymentResponse, error) {
	m.ctrl.T.Helper()
	ret := m.ctrl.Call(m, "GetPaymentByID", ctx, id, userID, role)
	ret0, _ := ret[0].(*model.PaymentResponse)
	ret1, _ := ret[1].(error)
	return ret0, ret1
}

// GetPaymentByID indicates an expected call of GetPaymentByID.
func (mr *MockPaymentServiceMockRecorder) GetPaymentByID(ctx, id, userID, role any) *gomock.Call {
	mr.mock.ctrl.T.Helper()
	return mr.mock.ctrl.RecordCallWithMethodType(mr.mock, "GetPaymentByID", reflect.TypeOf((*MockPaymentService)(nil).GetPaymentByID), ctx, id, userID, role)
}

// InitiatePayment mocks base method.
func (m *MockPaymentService) InitiatePayment(ctx context.Context, userID uint, req model.InitiatePaymentRequest) (*model.PaymentResponse, error) {
	m.ctrl.T.Helper()
	ret := m.ctrl.Call(m, "InitiatePayment", ctx, userID, req)
	ret0, _ := ret[0].(*model.PaymentResponse)
	ret1, _ := ret[1].(error)
	return ret0, ret1
}

// InitiatePayment indicates an expected call of InitiatePayment.
func (mr *MockPaymentServiceMockRecorder) InitiatePayment(ctx, userID, req any) *gomock.Call {
	mr.mock.ctrl.T.Helper()
	return mr.mock.ctrl.RecordCallWithMethodType(mr.mock, "InitiatePayment", reflect.TypeOf((*MockPaymentService)(nil).InitiatePayment), ctx, userID, req)
}
