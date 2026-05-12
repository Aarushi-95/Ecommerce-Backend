package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/ecommerce/backend/internal/categories/model"
	"github.com/ecommerce/backend/internal/categories/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
	"go.uber.org/zap"
)

func TestCategoryHandler_CreateCategory(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSvc := service.NewMockCategoryService(ctrl)
	logger := zap.NewNop()
	h := NewCategoryHandler(mockSvc, logger)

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

		jsonBytes, _ := json.Marshal(req)
		c.Request, _ = http.NewRequest("POST", "/api/v1/categories", bytes.NewBuffer(jsonBytes))
		c.Request.Header.Set("Content-Type", "application/json")

		h.CreateCategory(c)

		assert.Equal(t, http.StatusCreated, w.Code)
		assert.Contains(t, w.Body.String(), "Electronics")
	})
}

func TestCategoryHandler_GetCategory(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSvc := service.NewMockCategoryService(ctrl)
	logger := zap.NewNop()
	h := NewCategoryHandler(mockSvc, logger)

	t.Run("successful get category", func(t *testing.T) {
		categoryID := uint(1)
		resp := &model.CategoryResponse{
			ID:   categoryID,
			Name: "Electronics",
		}

		mockSvc.EXPECT().GetCategoryByID(gomock.Any(), categoryID).Return(resp, nil)

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)

		c.Params = []gin.Param{{Key: "id", Value: "1"}}
		c.Request, _ = http.NewRequest("GET", "/api/v1/categories/1", nil)

		h.GetCategory(c)

		assert.Equal(t, http.StatusOK, w.Code)
		assert.Contains(t, w.Body.String(), "Electronics")
	})
}
