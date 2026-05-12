package service

import (
	"context"
	"testing"

	"github.com/ecommerce/backend/internal/products/model"
	"github.com/ecommerce/backend/internal/products/persistence"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
	"go.uber.org/zap"
)

func TestProductService_CreateProduct(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := persistence.NewMockProductRepository(ctrl)
	logger := zap.NewNop()

	svc := NewProductService(mockRepo, logger)

	t.Run("successful creation", func(t *testing.T) {
		req := model.CreateProductRequest{
			Name:  "Laptop",
			Slug:  "laptop",
			SKU:   "LPT-01",
			Price: 1000.0,
		}

		mockRepo.EXPECT().FindBySKU(gomock.Any(), req.SKU).Return(nil, nil)
		mockRepo.EXPECT().FindBySlug(gomock.Any(), req.Slug).Return(nil, nil)
		mockRepo.EXPECT().Create(gomock.Any(), gomock.Any()).Return(nil)

		resp, err := svc.CreateProduct(context.Background(), 1, req)

		assert.NoError(t, err)
		assert.Equal(t, "Laptop", resp.Name)
	})
}
