package handler

import (
	"net/http/httptest"
	"testing"

	"github.com/ecommerce/backend/internal/cart/model"
	"github.com/ecommerce/backend/internal/cart/server"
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
		c.Set("user_id", userID)

		reqObject := server.PostApiV1CartItemsRequestObject{
			Body: &server.PostApiV1CartItemsJSONRequestBody{
				ProductId: 101,
				Quantity:  2,
			},
		}

		res, err := h.PostApiV1CartItems(c, reqObject)
		assert.NoError(t, err)

		jsonRes, ok := res.(server.PostApiV1CartItems200JSONResponse)
		assert.True(t, ok)
		assert.Equal(t, int64(userID), jsonRes.UserId)
	})
}
