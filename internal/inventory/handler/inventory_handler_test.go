package handler

import (
	"net/http/httptest"
	"testing"

	"github.com/ecommerce/backend/internal/inventory/model"
	"github.com/ecommerce/backend/internal/inventory/server"
	"github.com/ecommerce/backend/internal/inventory/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

func TestInventoryHandler_SetStock(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSvc := service.NewMockInventoryService(ctrl)
	h := NewInventoryHandler(mockSvc)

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
		c.Set("user_id", uint(1))
		c.Set("user_role", "ADMIN")

		reqObject := server.PostApiV1InventorySetRequestObject{
			Body: &server.PostApiV1InventorySetJSONRequestBody{
				ProductId:      1,
				QuantityOnHand: 100,
			},
		}

		res, err := h.PostApiV1InventorySet(c, reqObject)
		assert.NoError(t, err)

		jsonRes, ok := res.(server.PostApiV1InventorySet200JSONResponse)
		assert.True(t, ok)
		assert.Equal(t, int64(1), jsonRes.Id)
	})
}

func TestInventoryHandler_GetByProduct(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSvc := service.NewMockInventoryService(ctrl)
	h := NewInventoryHandler(mockSvc)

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
		c.Set("user_id", uint(1))
		c.Set("user_role", "ADMIN")

		reqObject := server.GetApiV1InventoryProductProductIdRequestObject{
			ProductId: 1,
		}

		res, err := h.GetApiV1InventoryProductProductId(c, reqObject)
		assert.NoError(t, err)

		jsonRes, ok := res.(server.GetApiV1InventoryProductProductId200JSONResponse)
		assert.True(t, ok)
		assert.Equal(t, int64(1), jsonRes.ProductId)
	})
}
