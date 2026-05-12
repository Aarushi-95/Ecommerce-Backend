package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/ecommerce/backend/internal/payments/model"
	"github.com/ecommerce/backend/internal/payments/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
	"go.uber.org/zap"
)

func TestPaymentHandler_InitiatePayment(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSvc := service.NewMockPaymentService(ctrl)
	logger := zap.NewNop()
	h := NewPaymentHandler(mockSvc, logger)

	t.Run("successful initiate payment", func(t *testing.T) {
		userID := uint(1)
		req := model.InitiatePaymentRequest{
			OrderID:  1,
			Provider: "stripe",
			Method:   "card",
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

		jsonBytes, _ := json.Marshal(req)
		c.Request, _ = http.NewRequest("POST", "/api/v1/payments/initiate", bytes.NewBuffer(jsonBytes))
		c.Request.Header.Set("Content-Type", "application/json")

		h.InitiatePayment(c)

		assert.Equal(t, http.StatusCreated, w.Code)
		assert.Contains(t, w.Body.String(), "pi_123")
	})
}

func TestPaymentHandler_ConfirmPayment(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSvc := service.NewMockPaymentService(ctrl)
	logger := zap.NewNop()
	h := NewPaymentHandler(mockSvc, logger)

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

		jsonBytes, _ := json.Marshal(req)
		c.Request, _ = http.NewRequest("POST", "/api/v1/payments/confirm", bytes.NewBuffer(jsonBytes))
		c.Request.Header.Set("Content-Type", "application/json")

		h.ConfirmPayment(c)

		assert.Equal(t, http.StatusOK, w.Code)
		assert.Contains(t, w.Body.String(), "COMPLETED")
	})
}
