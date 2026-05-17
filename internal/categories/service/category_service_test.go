package service

import (
	"context"
	"errors"
	"testing"

	"github.com/ecommerce/backend/internal/categories/model"
	"github.com/ecommerce/backend/internal/categories/persistence"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
	"go.uber.org/zap"
)

func TestCategoryService_CreateCategory(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := persistence.NewMockCategoryRepository(ctrl)
	logger := zap.NewNop()

	svc := NewCategoryService(mockRepo, logger)

	t.Run("successful creation", func(t *testing.T) {
		req := model.CreateCategoryRequest{
			Name: "Electronics",
			Slug: "electronics",
		}

		mockRepo.EXPECT().FindBySlug(gomock.Any(), req.Slug).Return(nil, nil)
		mockRepo.EXPECT().Create(gomock.Any(), gomock.Any()).Return(nil)

		resp, err := svc.CreateCategory(context.Background(), req)

		assert.NoError(t, err)
		assert.Equal(t, "Electronics", resp.Name)
	})

	t.Run("duplicate slug", func(t *testing.T) {
		req := model.CreateCategoryRequest{
			Name: "Electronics 2",
			Slug: "electronics",
		}

		mockRepo.EXPECT().FindBySlug(gomock.Any(), req.Slug).Return(&model.Category{ID: 1, Slug: "electronics"}, nil)

		resp, err := svc.CreateCategory(context.Background(), req)

		assert.Error(t, err)
		assert.Nil(t, resp)
		assert.Contains(t, err.Error(), "already exists")
	})

	t.Run("repository error on create", func(t *testing.T) {
		req := model.CreateCategoryRequest{
			Name: "New Category",
			Slug: "new-category",
		}

		mockRepo.EXPECT().FindBySlug(gomock.Any(), req.Slug).Return(nil, nil)
		mockRepo.EXPECT().Create(gomock.Any(), gomock.Any()).Return(errors.New("db error"))

		resp, err := svc.CreateCategory(context.Background(), req)

		assert.Error(t, err)
		assert.Nil(t, resp)
	})
}

func TestCategoryService_GetCategory(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := persistence.NewMockCategoryRepository(ctrl)
	svc := NewCategoryService(mockRepo, zap.NewNop())

	t.Run("found", func(t *testing.T) {
		mockRepo.EXPECT().GetByID(gomock.Any(), uint(1), "Children", "Parent").Return(&model.Category{
			ID:   1,
			Name: "Electronics",
			Slug: "electronics",
		}, nil)

		resp, err := svc.GetCategoryByID(context.Background(), 1)

		assert.NoError(t, err)
		assert.Equal(t, "Electronics", resp.Name)
	})

	t.Run("not found", func(t *testing.T) {
		mockRepo.EXPECT().GetByID(gomock.Any(), uint(999), "Children", "Parent").Return(nil, errors.New("record not found"))

		resp, err := svc.GetCategoryByID(context.Background(), 999)

		assert.Error(t, err)
		assert.Nil(t, resp)
	})
}
