package handler

import (
	"net/http/httptest"
	"testing"

	"github.com/ecommerce/backend/internal/common/apperror"
	"github.com/ecommerce/backend/internal/payments/model"
	"github.com/ecommerce/backend/internal/payments/server"
	"github.com/ecommerce/backend/internal/payments/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

func TestPaymentHandler_InitiatePayment(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSvc := service.NewMockPaymentService(ctrl)
	h := NewPaymentHandler(mockSvc)

	t.Run("successful initiate payment", func(t *testing.T) {
		userID := uint(1)
		req := model.InitiatePaymentRequest{
			OrderID:  1,
			Provider: "stripe",
			Method:   "card",
			Currency: "USD",
		}
		resp := &model.PaymentResponse{
			ID:          1,
			OrderID:     1,
			ProviderRef: "pi_123",
		}

		mockSvc.EXPECT().InitiatePayment(gomock.Any(), userID, req).Return(resp, nil)

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)

		c.Set("user_id", userID)
		c.Set("user_role", "CUSTOMER")

		currency := "USD"
		method := "card"
		reqObject := server.PostApiV1PaymentsInitiateRequestObject{
			Body: &server.PostApiV1PaymentsInitiateJSONRequestBody{
				OrderId:  1,
				Provider: "stripe",
				Method:   &method,
				Currency: &currency,
			},
		}

		res, err := h.PostApiV1PaymentsInitiate(c, reqObject)
		assert.NoError(t, err)

		jsonRes, ok := res.(server.PostApiV1PaymentsInitiate201JSONResponse)
		assert.True(t, ok)
		assert.Equal(t, int64(1), jsonRes.Id)
	})

	t.Run("order not found", func(t *testing.T) {
		userID := uint(1)
		req := model.InitiatePaymentRequest{OrderID: 999, Provider: "stripe", Method: "card"}

		mockSvc.EXPECT().InitiatePayment(gomock.Any(), userID, req).Return(nil, apperror.NewNotFoundError("order not found"))

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Set("user_id", userID)
		c.Set("user_role", "CUSTOMER")

		method := "card"
		reqObject := server.PostApiV1PaymentsInitiateRequestObject{
			Body: &server.PostApiV1PaymentsInitiateJSONRequestBody{
				OrderId:  999,
				Provider: "stripe",
				Method:   &method,
			},
		}

		res, err := h.PostApiV1PaymentsInitiate(c, reqObject)
		assert.NoError(t, err)

		_, ok := res.(server.PostApiV1PaymentsInitiate404JSONResponse)
		assert.True(t, ok)
	})
}

func TestPaymentHandler_ConfirmPayment(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSvc := service.NewMockPaymentService(ctrl)
	h := NewPaymentHandler(mockSvc)

	t.Run("successful confirm payment", func(t *testing.T) {
		req := model.ConfirmPaymentRequest{
			ProviderRef: "pi_123",
			Status:      "COMPLETED",
		}
		resp := &model.PaymentResponse{
			ID:          1,
			ProviderRef: "pi_123",
			Status:      "COMPLETED",
		}

		mockSvc.EXPECT().ConfirmPayment(gomock.Any(), req).Return(resp, nil)

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Set("user_id", uint(1))
		c.Set("user_role", "CUSTOMER")

		reqObject := server.PostApiV1PaymentsConfirmRequestObject{
			Body: &server.PostApiV1PaymentsConfirmJSONRequestBody{
				ProviderRef: "pi_123",
				Status:      "COMPLETED",
			},
		}

		res, err := h.PostApiV1PaymentsConfirm(c, reqObject)
		assert.NoError(t, err)

		jsonRes, ok := res.(server.PostApiV1PaymentsConfirm200JSONResponse)
		assert.True(t, ok)
		assert.Equal(t, int64(1), jsonRes.Id)
	})
}
