package handler

import (
	"net/http/httptest"
	"testing"

	"github.com/ecommerce/backend/internal/common/apperror"
	"github.com/ecommerce/backend/internal/orders/model"
	"github.com/ecommerce/backend/internal/orders/server"
	"github.com/ecommerce/backend/internal/orders/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

func TestOrderHandler_CreateOrder(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSvc := service.NewMockOrderService(ctrl)
	h := NewOrderHandler(mockSvc)

	t.Run("successful create order", func(t *testing.T) {
		userID := uint(1)
		req := model.CreateOrderRequest{
			ShippingAddress: "123 Main St",
			Currency:        "USD",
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
		c.Set("user_id", userID)
		c.Set("user_role", "CUSTOMER")

		currency := "USD"
		notes := ""
		reqObject := server.PostApiV1OrdersRequestObject{
			Body: &server.PostApiV1OrdersJSONRequestBody{
				ShippingAddress: "123 Main St",
				Currency:        &currency,
				Notes:           &notes,
				Items: []server.CreateOrderItem{
					{ProductId: 1, Quantity: 2},
				},
			},
		}

		res, err := h.PostApiV1Orders(c, reqObject)
		assert.NoError(t, err)

		jsonRes, ok := res.(server.PostApiV1Orders201JSONResponse)
		assert.True(t, ok)
		assert.Equal(t, int64(1), jsonRes.Id)
	})

	t.Run("service error - insufficient stock", func(t *testing.T) {
		userID := uint(1)
		req := model.CreateOrderRequest{
			ShippingAddress: "123 Main St",
			Currency:        "USD",
			Items:           []model.CreateOrderItem{{ProductID: 1, Quantity: 999}},
		}

		mockSvc.EXPECT().CreateOrder(gomock.Any(), userID, req).Return(nil, apperror.NewBadRequestError("insufficient stock"))

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Set("user_id", userID)
		c.Set("user_role", "CUSTOMER")

		currency := "USD"
		notes := ""
		reqObject := server.PostApiV1OrdersRequestObject{
			Body: &server.PostApiV1OrdersJSONRequestBody{
				ShippingAddress: "123 Main St",
				Currency:        &currency,
				Notes:           &notes,
				Items: []server.CreateOrderItem{
					{ProductId: 1, Quantity: 999},
				},
			},
		}

		res, err := h.PostApiV1Orders(c, reqObject)
		assert.NoError(t, err)

		_, ok := res.(server.PostApiV1Orders400JSONResponse)
		assert.True(t, ok)
	})
}

func TestOrderHandler_GetOrder(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSvc := service.NewMockOrderService(ctrl)
	h := NewOrderHandler(mockSvc)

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

		reqObject := server.GetApiV1OrdersIdRequestObject{
			Id: 1,
		}

		res, err := h.GetApiV1OrdersId(c, reqObject)
		assert.NoError(t, err)

		jsonRes, ok := res.(server.GetApiV1OrdersId200JSONResponse)
		assert.True(t, ok)
		assert.Equal(t, int64(1), jsonRes.Id)
	})

	t.Run("order not found", func(t *testing.T) {
		userID := uint(1)
		role := "CUSTOMER"

		mockSvc.EXPECT().GetOrderByID(gomock.Any(), uint(999), userID, role).Return(nil, apperror.NewNotFoundError("order not found"))

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Set("user_id", userID)
		c.Set("user_role", role)

		reqObject := server.GetApiV1OrdersIdRequestObject{
			Id: 999,
		}

		res, err := h.GetApiV1OrdersId(c, reqObject)
		assert.NoError(t, err)

		_, ok := res.(server.GetApiV1OrdersId404JSONResponse)
		assert.True(t, ok)
	})
}
