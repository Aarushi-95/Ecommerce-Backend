package service

import (
	"context"
	"errors"
	"testing"

	categoryModel "github.com/ecommerce/backend/internal/categories/model"
	categoryPersistence "github.com/ecommerce/backend/internal/categories/persistence"
	inventoryService "github.com/ecommerce/backend/internal/inventory/service"
	"github.com/ecommerce/backend/internal/products/model"
	"github.com/ecommerce/backend/internal/products/persistence"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

func setupProductSvc(ctrl *gomock.Controller) (ProductService, *persistence.MockProductRepository, *categoryPersistence.MockCategoryRepository, *inventoryService.MockInventoryService) {
	mockRepo := persistence.NewMockProductRepository(ctrl)
	mockCatRepo := categoryPersistence.NewMockCategoryRepository(ctrl)
	mockInvSvc := inventoryService.NewMockInventoryService(ctrl)
	svc := NewProductService(mockRepo, mockCatRepo, mockInvSvc, zap.NewNop())
	return svc, mockRepo, mockCatRepo, mockInvSvc
}

func TestProductService_CreateProduct(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	svc, mockRepo, mockCatRepo, _ := setupProductSvc(ctrl)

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

	t.Run("duplicate SKU", func(t *testing.T) {
		req := model.CreateProductRequest{
			Name:  "Duplicate SKU Product",
			Slug:  "dup-product",
			SKU:   "EXISTING-SKU",
			Price: 100.0,
		}

		mockRepo.EXPECT().FindBySKU(gomock.Any(), req.SKU).Return(&model.Product{ID: 5, SKU: req.SKU}, nil)

		resp, err := svc.CreateProduct(context.Background(), 1, req)

		assert.Error(t, err)
		assert.Nil(t, resp)
		assert.Contains(t, err.Error(), "SKU")
	})

	t.Run("duplicate slug", func(t *testing.T) {
		req := model.CreateProductRequest{
			Name:  "Dup Slug Product",
			Slug:  "existing-slug",
			SKU:   "NEW-SKU",
			Price: 100.0,
		}

		mockRepo.EXPECT().FindBySKU(gomock.Any(), req.SKU).Return(nil, nil)
		mockRepo.EXPECT().FindBySlug(gomock.Any(), req.Slug).Return(&model.Product{ID: 6, Slug: req.Slug}, nil)

		resp, err := svc.CreateProduct(context.Background(), 1, req)

		assert.Error(t, err)
		assert.Nil(t, resp)
		assert.Contains(t, err.Error(), "slug")
	})
}

func TestProductService_GetProduct(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	svc, mockRepo, _, _ := setupProductSvc(ctrl)

	t.Run("found by ID", func(t *testing.T) {
		mockRepo.EXPECT().GetByID(gomock.Any(), uint(1)).Return(&model.Product{
			ID: 1, Name: "Laptop", Price: 1000.0,
		}, nil)

		resp, err := svc.GetProductByID(context.Background(), 1)

		assert.NoError(t, err)
		assert.Equal(t, "Laptop", resp.Name)
	})

	t.Run("not found", func(t *testing.T) {
		mockRepo.EXPECT().GetByID(gomock.Any(), uint(999)).Return(nil, gorm.ErrRecordNotFound)

		resp, err := svc.GetProductByID(context.Background(), 999)

		assert.Error(t, err)
		assert.Nil(t, resp)
	})
}

func TestProductService_UpdateProduct(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	svc, mockRepo, _, _ := setupProductSvc(ctrl)

	t.Run("successful update", func(t *testing.T) {
		existing := &model.Product{ID: 1, Name: "Old Name", Price: 100.0, SellerID: 1}
		req := model.UpdateProductRequest{Name: "New Name", Price: 200.0}

		mockRepo.EXPECT().GetByID(gomock.Any(), uint(1)).Return(existing, nil)
		mockRepo.EXPECT().Save(gomock.Any(), gomock.Any()).Return(nil)

		resp, err := svc.UpdateProduct(context.Background(), 1, 1, req)

		assert.NoError(t, err)
		assert.NotNil(t, resp)
	})

	t.Run("product not found", func(t *testing.T) {
		mockRepo.EXPECT().GetByID(gomock.Any(), uint(999)).Return(nil, gorm.ErrRecordNotFound)

		resp, err := svc.UpdateProduct(context.Background(), 999, 1, model.UpdateProductRequest{})

		assert.Error(t, err)
		assert.Nil(t, resp)
	})

	t.Run("repository save fails", func(t *testing.T) {
		existing := &model.Product{ID: 2, Name: "Product", SellerID: 1}
		mockRepo.EXPECT().GetByID(gomock.Any(), uint(2)).Return(existing, nil)
		mockRepo.EXPECT().Save(gomock.Any(), gomock.Any()).Return(errors.New("db error"))

		resp, err := svc.UpdateProduct(context.Background(), 2, 1, model.UpdateProductRequest{Name: "Updated"})

		assert.Error(t, err)
		assert.Nil(t, resp)
	})
}
