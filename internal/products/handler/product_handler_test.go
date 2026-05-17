package handler

import (
	"net/http/httptest"
	"testing"

	"github.com/ecommerce/backend/internal/products/model"
	"github.com/ecommerce/backend/internal/products/server"
	"github.com/ecommerce/backend/internal/products/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

func TestProductHandler_CreateProduct(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSvc := service.NewMockProductService(ctrl)
	h := NewProductHandler(mockSvc)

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
		c.Set("user_role", "SELLER")

		catID := int64(1)
		reqObject := server.PostApiV1ProductsRequestObject{
			Body: &server.PostApiV1ProductsJSONRequestBody{
				Name:       "Sony PS5",
				Slug:       "sony-ps5",
				Price:      499.99,
				Sku:        "SONY-PS5-001",
				CategoryId: &catID,
			},
		}

		res, err := h.PostApiV1Products(c, reqObject)
		assert.NoError(t, err)

		jsonRes, ok := res.(server.PostApiV1Products201JSONResponse)
		assert.True(t, ok)
		assert.Equal(t, int64(1), jsonRes.Id)
	})
}

func TestProductHandler_GetProduct(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSvc := service.NewMockProductService(ctrl)
	h := NewProductHandler(mockSvc)

	t.Run("successful get product", func(t *testing.T) {
		productID := uint(1)
		resp := &model.ProductResponse{
			ID:   productID,
			Name: "Sony PS5",
		}

		mockSvc.EXPECT().GetProductByID(gomock.Any(), productID).Return(resp, nil)

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)

		reqObject := server.GetApiV1ProductsIdRequestObject{
			Id: 1,
		}

		res, err := h.GetApiV1ProductsId(c, reqObject)
		assert.NoError(t, err)

		jsonRes, ok := res.(server.GetApiV1ProductsId200JSONResponse)
		assert.True(t, ok)
		assert.Equal(t, int64(1), jsonRes.Id)
	})
}
