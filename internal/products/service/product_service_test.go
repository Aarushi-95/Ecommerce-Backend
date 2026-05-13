package service

import (
	"context"
	"testing"

	categoryModel "github.com/ecommerce/backend/internal/categories/model"
	categoryPersistence "github.com/ecommerce/backend/internal/categories/persistence"
	"github.com/ecommerce/backend/internal/products/model"
	"github.com/ecommerce/backend/internal/products/persistence"
	inventoryService "github.com/ecommerce/backend/internal/inventory/service"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

func TestProductService_CreateProduct(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := persistence.NewMockProductRepository(ctrl)
	mockCatRepo := categoryPersistence.NewMockCategoryRepository(ctrl)
	mockInvSvc := inventoryService.NewMockInventoryService(ctrl)
	logger := zap.NewNop()

	svc := NewProductService(mockRepo, mockCatRepo, mockInvSvc, logger)

	t.Run("successful creation", func(t *testing.T) {
		req := model.CreateProductRequest{
			Name:  "Laptop",
			Slug:  "laptop",
			SKU:   "LPT-01",
			Price: 1000.0,
		}

		mockRepo.EXPECT().FindBySKU(gomock.Any(), req.SKU).Return(nil, nil)
		mockRepo.EXPECT().FindBySlug(gomock.Any(), req.Slug).Return(nil, nil)
		mockCatRepo.EXPECT().GetByID(gomock.Any(), req.CategoryID).Return(&categoryModel.Category{ID: req.CategoryID}, nil)
		mockRepo.EXPECT().Create(gomock.Any(), gomock.Any()).Return(nil)

		resp, err := svc.CreateProduct(context.Background(), 1, req)

		assert.NoError(t, err)
		assert.Equal(t, "Laptop", resp.Name)
	})

	t.Run("missing category", func(t *testing.T) {
		req := model.CreateProductRequest{
			Name:       "Laptop",
			Slug:       "laptop-2",
			SKU:        "LPT-02",
			CategoryID: 999,
		}

		mockRepo.EXPECT().FindBySKU(gomock.Any(), req.SKU).Return(nil, nil)
		mockRepo.EXPECT().FindBySlug(gomock.Any(), req.Slug).Return(nil, nil)
		mockCatRepo.EXPECT().GetByID(gomock.Any(), req.CategoryID).Return(nil, gorm.ErrRecordNotFound)

		resp, err := svc.CreateProduct(context.Background(), 1, req)

		assert.Error(t, err)
		assert.Nil(t, resp)
		assert.Contains(t, err.Error(), "category 999 does not exist")
	})
}
