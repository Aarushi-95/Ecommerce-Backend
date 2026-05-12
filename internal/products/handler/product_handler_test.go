package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/ecommerce/backend/internal/products/model"
	"github.com/ecommerce/backend/internal/products/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
	"go.uber.org/zap"
)

func TestProductHandler_CreateProduct(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSvc := service.NewMockProductService(ctrl)
	logger := zap.NewNop()
	h := NewProductHandler(mockSvc, logger)

	t.Run("successful create product", func(t *testing.T) {
		sellerID := uint(1)
		req := model.CreateProductRequest{
			Name:       "Sony PS5",
			Slug:       "sony-ps5",
			Price:      499.99,
			SKU:        "SONY-PS5-001",
			CategoryID: 1,
		}
		resp := &model.ProductResponse{
			ID:    1,
			Name:  "Sony PS5",
			Price: 499.99,
		}

		mockSvc.EXPECT().CreateProduct(gomock.Any(), sellerID, req).Return(resp, nil)

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)

		c.Set("user_id", sellerID)

		jsonBytes, _ := json.Marshal(req)
		c.Request, _ = http.NewRequest("POST", "/api/v1/products", bytes.NewBuffer(jsonBytes))
		c.Request.Header.Set("Content-Type", "application/json")

		h.CreateProduct(c)

		assert.Equal(t, http.StatusCreated, w.Code)
		assert.Contains(t, w.Body.String(), "Sony PS5")
	})
}

func TestProductHandler_GetProduct(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSvc := service.NewMockProductService(ctrl)
	logger := zap.NewNop()
	h := NewProductHandler(mockSvc, logger)

	t.Run("successful get product", func(t *testing.T) {
		productID := uint(1)
		resp := &model.ProductResponse{
			ID:   productID,
			Name: "Sony PS5",
		}

		mockSvc.EXPECT().GetProductByID(gomock.Any(), productID).Return(resp, nil)

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)

		c.Params = []gin.Param{{Key: "id", Value: "1"}}
		c.Request, _ = http.NewRequest("GET", "/api/v1/products/1", nil)

		h.GetProduct(c)

		assert.Equal(t, http.StatusOK, w.Code)
		assert.Contains(t, w.Body.String(), "Sony PS5")
	})
}
