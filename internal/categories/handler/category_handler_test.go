package handler

import (
	"net/http/httptest"
	"testing"

	"github.com/ecommerce/backend/internal/categories/model"
	"github.com/ecommerce/backend/internal/categories/server"
	"github.com/ecommerce/backend/internal/categories/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

func TestCategoryHandler_CreateCategory(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSvc := service.NewMockCategoryService(ctrl)
	h := NewCategoryHandler(mockSvc)

	t.Run("successful create category", func(t *testing.T) {
		req := model.CreateCategoryRequest{
			Name: "Electronics",
			Slug: "electronics",
		}
		resp := &model.CategoryResponse{
			ID:   1,
			Name: "Electronics",
		}

		mockSvc.EXPECT().CreateCategory(gomock.Any(), req).Return(resp, nil)

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Set("user_id", uint(1))
		c.Set("user_role", "ADMIN")

		reqObject := server.PostApiV1CategoriesRequestObject{
			Body: &server.PostApiV1CategoriesJSONRequestBody{
				Name: "Electronics",
				Slug: "electronics",
			},
		}

		res, err := h.PostApiV1Categories(c, reqObject)
		assert.NoError(t, err)

		jsonRes, ok := res.(server.PostApiV1Categories201JSONResponse)
		assert.True(t, ok)
		assert.Equal(t, int64(1), jsonRes.Id)
	})
}

func TestCategoryHandler_GetCategory(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSvc := service.NewMockCategoryService(ctrl)
	h := NewCategoryHandler(mockSvc)

	t.Run("successful get category", func(t *testing.T) {
		categoryID := uint(1)
		resp := &model.CategoryResponse{
			ID:   categoryID,
			Name: "Electronics",
		}

		mockSvc.EXPECT().GetCategoryByID(gomock.Any(), categoryID).Return(resp, nil)

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)

		reqObject := server.GetApiV1CategoriesIdRequestObject{
			Id: 1,
		}

		res, err := h.GetApiV1CategoriesId(c, reqObject)
		assert.NoError(t, err)

		jsonRes, ok := res.(server.GetApiV1CategoriesId200JSONResponse)
		assert.True(t, ok)
		assert.Equal(t, "Electronics", jsonRes.Name)
	})
}
