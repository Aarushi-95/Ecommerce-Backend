package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/ecommerce/backend/internal/orders/model"
	"github.com/ecommerce/backend/internal/orders/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
	"go.uber.org/zap"
)

func TestOrderHandler_CreateOrder(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSvc := service.NewMockOrderService(ctrl)
	logger := zap.NewNop()
	h := NewOrderHandler(mockSvc, logger)

	t.Run("successful create order", func(t *testing.T) {
		userID := uint(1)
		req := model.CreateOrderRequest{
			ShippingAddress: "123 Main St",
			Items: []model.CreateOrderItem{
				{ProductID: 1, Quantity: 2},
			},
		}
		resp := &model.OrderResponse{
			ID:     1,
			UserID: userID,
			Status: "PENDING",
		}

		mockSvc.EXPECT().CreateOrder(gomock.Any(), userID, req).Return(resp, nil)

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)

		// Mock userID in context
		c.Set("user_id", userID)

		jsonBytes, _ := json.Marshal(req)
		c.Request, _ = http.NewRequest("POST", "/api/v1/orders", bytes.NewBuffer(jsonBytes))
		c.Request.Header.Set("Content-Type", "application/json")

		h.CreateOrder(c)

		assert.Equal(t, http.StatusCreated, w.Code)
		assert.Contains(t, w.Body.String(), "\"status\":\"PENDING\"")
	})
}

func TestOrderHandler_GetOrder(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSvc := service.NewMockOrderService(ctrl)
	logger := zap.NewNop()
	h := NewOrderHandler(mockSvc, logger)

	t.Run("successful get order", func(t *testing.T) {
		userID := uint(1)
		orderID := uint(1)
		role := "CUSTOMER"
		resp := &model.OrderResponse{
			ID:     orderID,
			UserID: userID,
			Status: "PENDING",
		}

		mockSvc.EXPECT().GetOrderByID(gomock.Any(), orderID, userID, role).Return(resp, nil)

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)

		c.Set("user_id", userID)
		c.Set("user_role", role)
		c.Params = []gin.Param{{Key: "id", Value: "1"}}

		c.Request, _ = http.NewRequest("GET", "/api/v1/orders/1", nil)

		h.GetOrder(c)

		assert.Equal(t, http.StatusOK, w.Code)
		assert.Contains(t, w.Body.String(), "\"id\":1")
	})
}
