package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/ecommerce/backend/internal/cart/model"
	"github.com/ecommerce/backend/internal/cart/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
	"go.uber.org/zap"
)

func TestCartHandler_AddItem(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSvc := service.NewMockCartService(ctrl)
	logger := zap.NewNop()
	h := NewCartHandler(mockSvc, logger)

	t.Run("successful add item", func(t *testing.T) {
		userID := uint(1)
		req := model.AddToCartRequest{
			ProductID: 101,
			Quantity:  2,
		}
		resp := &model.CartResponse{
			ID:     1,
			UserID: userID,
		}

		mockSvc.EXPECT().AddItem(gomock.Any(), userID, req).Return(resp, nil)

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)

		// Mock userID in context (simulating middleware)
		c.Set("user_id", userID)

		jsonBytes, _ := json.Marshal(req)
		c.Request, _ = http.NewRequest("POST", "/cart/items", bytes.NewBuffer(jsonBytes))
		c.Request.Header.Set("Content-Type", "application/json")

		h.AddItem(c)

		assert.Equal(t, http.StatusOK, w.Code)
		assert.Contains(t, w.Body.String(), "\"user_id\":1")
	})
}
