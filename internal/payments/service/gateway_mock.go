package service

import (
	context "context"
	reflect "reflect"

	model "github.com/ecommerce/backend/internal/payments/model"
	gomock "go.uber.org/mock/gomock"
)

// MockPaymentGateway is a mock of PaymentGateway interface.
type MockPaymentGateway struct {
	ctrl     *gomock.Controller
	recorder *MockPaymentGatewayMockRecorder
}

// MockPaymentGatewayMockRecorder is the mock recorder for MockPaymentGateway.
type MockPaymentGatewayMockRecorder struct {
	mock *MockPaymentGateway
}

// NewMockPaymentGateway creates a new mock instance.
func NewMockPaymentGateway(ctrl *gomock.Controller) *MockPaymentGateway {
	mock := &MockPaymentGateway{ctrl: ctrl}
	mock.recorder = &MockPaymentGatewayMockRecorder{mock}
	return mock
}

// EXPECT returns an object that allows the caller to indicate expected use.
func (m *MockPaymentGateway) EXPECT() *MockPaymentGatewayMockRecorder {
	return m.recorder
}

// CreateTransaction mocks base method.
func (m *MockPaymentGateway) CreateTransaction(ctx context.Context, payment *model.Payment) (string, error) {
	m.ctrl.T.Helper()
	ret := m.ctrl.Call(m, "CreateTransaction", ctx, payment)
	ret0, _ := ret[0].(string)
	ret1, _ := ret[1].(error)
	return ret0, ret1
}

// CreateTransaction indicates an expected call of CreateTransaction.
func (mr *MockPaymentGatewayMockRecorder) CreateTransaction(ctx, payment interface{}) *gomock.Call {
	mr.mock.ctrl.T.Helper()
	return mr.mock.ctrl.RecordCallWithMethodType(mr.mock, "CreateTransaction", reflect.TypeOf((*MockPaymentGateway)(nil).CreateTransaction), ctx, payment)
}

// GetProviderName mocks base method.
func (m *MockPaymentGateway) GetProviderName() string {
	m.ctrl.T.Helper()
	ret := m.ctrl.Call(m, "GetProviderName")
	ret0, _ := ret[0].(string)
	return ret0
}

// GetProviderName indicates an expected call of GetProviderName.
func (mr *MockPaymentGatewayMockRecorder) GetProviderName() *gomock.Call {
	mr.mock.ctrl.T.Helper()
	return mr.mock.ctrl.RecordCallWithMethodType(mr.mock, "GetProviderName", reflect.TypeOf((*MockPaymentGateway)(nil).GetProviderName))
}

// RefundTransaction mocks base method.
func (m *MockPaymentGateway) RefundTransaction(ctx context.Context, payment *model.Payment, amount float64) error {
	m.ctrl.T.Helper()
	ret := m.ctrl.Call(m, "RefundTransaction", ctx, payment, amount)
	ret0, _ := ret[0].(error)
	return ret0
}

// RefundTransaction indicates an expected call of RefundTransaction.
func (mr *MockPaymentGatewayMockRecorder) RefundTransaction(ctx, payment, amount interface{}) *gomock.Call {
	mr.mock.ctrl.T.Helper()
	return mr.mock.ctrl.RecordCallWithMethodType(mr.mock, "RefundTransaction", reflect.TypeOf((*MockPaymentGateway)(nil).RefundTransaction), ctx, payment, amount)
}
