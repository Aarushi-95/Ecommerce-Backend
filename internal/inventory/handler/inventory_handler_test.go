package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/ecommerce/backend/internal/inventory/model"
	"github.com/ecommerce/backend/internal/inventory/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
	"go.uber.org/zap"
)

func TestInventoryHandler_SetStock(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSvc := service.NewMockInventoryService(ctrl)
	logger := zap.NewNop()
	h := NewInventoryHandler(mockSvc, logger)

	t.Run("successful set stock", func(t *testing.T) {
		req := model.SetStockRequest{
			ProductID:      1,
			QuantityOnHand: 100,
		}
		resp := &model.InventoryResponse{
			ID:             1,
			ProductID:      1,
			QuantityOnHand: 100,
		}

		mockSvc.EXPECT().SetStock(gomock.Any(), req).Return(resp, nil)

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)

		jsonBytes, _ := json.Marshal(req)
		c.Request, _ = http.NewRequest("POST", "/api/v1/inventory/set", bytes.NewBuffer(jsonBytes))
		c.Request.Header.Set("Content-Type", "application/json")

		h.SetStock(c)

		assert.Equal(t, http.StatusOK, w.Code)
		assert.Contains(t, w.Body.String(), "\"quantity_on_hand\":100")
	})
}

func TestInventoryHandler_GetByProduct(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSvc := service.NewMockInventoryService(ctrl)
	logger := zap.NewNop()
	h := NewInventoryHandler(mockSvc, logger)

	t.Run("successful get by product", func(t *testing.T) {
		productID := uint(1)
		resp := &model.InventoryResponse{
			ID:             1,
			ProductID:      productID,
			QuantityOnHand: 100,
		}

		mockSvc.EXPECT().GetByProductID(gomock.Any(), productID).Return(resp, nil)

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)

		c.Params = []gin.Param{{Key: "productId", Value: "1"}}
		c.Request, _ = http.NewRequest("GET", "/api/v1/inventory/product/1", nil)

		h.GetByProduct(c)

		assert.Equal(t, http.StatusOK, w.Code)
		assert.Contains(t, w.Body.String(), "\"product_id\":1")
	})
}
