package service

import (
	"context"
	"errors"
	"testing"

	"github.com/ecommerce/backend/internal/users/model"
	"github.com/ecommerce/backend/internal/users/persistence"
	"go.uber.org/mock/gomock"
	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

func TestUserService_GetUserByID(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := persistence.NewMockUserRepository(ctrl)
	logger := zap.NewNop()
	svc := NewUserService(mockRepo, logger)

	ctx := context.Background()
	userID := uint(1)

	t.Run("success", func(t *testing.T) {
		expectedUser := &model.User{
			ID:        userID,
			FirstName: "John",
			LastName:  "Doe",
			Email:     "john@example.com",
		}

		mockRepo.EXPECT().
			GetByID(ctx, userID, "Addresses").
			Return(expectedUser, nil)

		resp, err := svc.GetUserByID(ctx, userID)

		assert.NoError(t, err)
		assert.NotNil(t, resp)
		assert.Equal(t, userID, resp.ID)
		assert.Equal(t, expectedUser.Email, resp.Email)
	})

	t.Run("not found", func(t *testing.T) {
		mockRepo.EXPECT().
			GetByID(ctx, userID, "Addresses").
			Return(nil, gorm.ErrRecordNotFound)

		resp, err := svc.GetUserByID(ctx, userID)

		assert.Error(t, err)
		assert.Nil(t, resp)
		assert.Contains(t, err.Error(), "not found")
	})

	t.Run("internal error", func(t *testing.T) {
		mockRepo.EXPECT().
			GetByID(ctx, userID, "Addresses").
			Return(nil, errors.New("db error"))

		resp, err := svc.GetUserByID(ctx, userID)

		assert.Error(t, err)
		assert.Nil(t, resp)
	})
}

func TestUserService_CreateUser(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := persistence.NewMockUserRepository(ctrl)
	logger := zap.NewNop()
	svc := NewUserService(mockRepo, logger)

	ctx := context.Background()

	t.Run("success", func(t *testing.T) {
		req := model.CreateUserRequest{
			FirstName: "Jane",
			LastName:  "Doe",
			Email:     "jane@example.com",
			Password:  "password123",
		}

		mockRepo.EXPECT().
			FindByEmail(ctx, req.Email).
			Return(nil, gorm.ErrRecordNotFound)

		mockRepo.EXPECT().
			Create(ctx, gomock.Any()).
			DoAndReturn(func(ctx context.Context, u *model.User) error {
				u.ID = 2
				return nil
			})

		resp, err := svc.CreateUser(ctx, req)

		assert.NoError(t, err)
		assert.NotNil(t, resp)
		assert.Equal(t, uint(2), resp.ID)
		assert.Equal(t, req.Email, resp.Email)
	})

	t.Run("email already exists", func(t *testing.T) {
		req := model.CreateUserRequest{
			Email: "existing@example.com",
		}

		mockRepo.EXPECT().
			FindByEmail(ctx, req.Email).
			Return(&model.User{ID: 10, Email: req.Email}, nil)

		resp, err := svc.CreateUser(ctx, req)

		assert.Error(t, err)
		assert.Nil(t, resp)
		assert.Contains(t, err.Error(), "already registered")
	})
}
