package service

import (
	"context"
	"errors"
	"testing"

	"github.com/ecommerce/backend/internal/auth/model"
	"github.com/ecommerce/backend/internal/common/config"
	userModel "github.com/ecommerce/backend/internal/users/model"
	"github.com/ecommerce/backend/internal/users/service"
	"github.com/ecommerce/backend/pkg/jwt"
	"go.uber.org/mock/gomock"
	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"
)

func setupAuthSvc(ctrl *gomock.Controller) (AuthService, *service.MockUserService) {
	mockUserSvc := service.NewMockUserService(ctrl)
	jwtMgr := jwt.NewManager("test-secret", 60, 7)
	logger := zap.NewNop()
	cfg := &config.Config{JWTExpiryMinutes: 60}
	return NewAuthService(mockUserSvc, jwtMgr, logger, cfg), mockUserSvc
}

func TestAuthService_Login(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	authSvc, mockUserSvc := setupAuthSvc(ctrl)

	t.Run("successful login", func(t *testing.T) {
		email := "test@example.com"
		password := "password123"
		hashedPassword, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)

		user := &userModel.User{
			ID:       1,
			Email:    email,
			Password: string(hashedPassword),
			Role:     "CUSTOMER",
			IsActive: true,
		}

		mockUserSvc.EXPECT().
			GetUserByEmail(gomock.Any(), email).
			Return(user, nil)

		resp, err := authSvc.Login(context.Background(), model.LoginRequest{
			Email:    email,
			Password: password,
		})

		assert.NoError(t, err)
		assert.NotEmpty(t, resp.AccessToken)
		assert.NotEmpty(t, resp.RefreshToken)
	})

	t.Run("invalid password", func(t *testing.T) {
		email := "test@example.com"
		hashedPassword, _ := bcrypt.GenerateFromPassword([]byte("correctpassword"), bcrypt.DefaultCost)

		user := &userModel.User{
			ID:       1,
			Email:    email,
			Password: string(hashedPassword),
			IsActive: true,
		}

		mockUserSvc.EXPECT().
			GetUserByEmail(gomock.Any(), email).
			Return(user, nil)

		resp, err := authSvc.Login(context.Background(), model.LoginRequest{
			Email:    email,
			Password: "wrongpassword",
		})

		assert.Error(t, err)
		assert.Nil(t, resp)
		assert.Contains(t, err.Error(), "invalid email or password")
	})

	t.Run("user not found", func(t *testing.T) {
		mockUserSvc.EXPECT().
			GetUserByEmail(gomock.Any(), "ghost@example.com").
			Return(nil, errors.New("not found"))

		resp, err := authSvc.Login(context.Background(), model.LoginRequest{
			Email:    "ghost@example.com",
			Password: "anypassword",
		})

		assert.Error(t, err)
		assert.Nil(t, resp)
	})

	t.Run("inactive user", func(t *testing.T) {
		email := "inactive@example.com"
		password := "password123"
		hashedPassword, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)

		user := &userModel.User{
			ID:       5,
			Email:    email,
			Password: string(hashedPassword),
			Role:     "CUSTOMER",
			IsActive: false, // deactivated
		}

		mockUserSvc.EXPECT().
			GetUserByEmail(gomock.Any(), email).
			Return(user, nil)

		resp, err := authSvc.Login(context.Background(), model.LoginRequest{
			Email:    email,
			Password: password,
		})

		assert.Error(t, err)
		assert.Nil(t, resp)
	})
}

func TestAuthService_Register(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	authSvc, mockUserSvc := setupAuthSvc(ctrl)

	t.Run("successful registration", func(t *testing.T) {
		req := model.RegisterRequest{
			Email:     "new@example.com",
			Password:  "password123",
			FirstName: "New",
			LastName:  "User",
		}

		userResp := &userModel.UserResponse{
			ID:    2,
			Email: req.Email,
		}

		mockUserSvc.EXPECT().
			CreateUser(gomock.Any(), gomock.Any()).
			Return(userResp, nil)

		resp, err := authSvc.Register(context.Background(), req)

		assert.NoError(t, err)
		assert.NotEmpty(t, resp.AccessToken)
		assert.NotEmpty(t, resp.RefreshToken)
	})

	t.Run("email already registered", func(t *testing.T) {
		req := model.RegisterRequest{
			Email:    "existing@example.com",
			Password: "password123",
		}

		mockUserSvc.EXPECT().
			CreateUser(gomock.Any(), gomock.Any()).
			Return(nil, errors.New("email already registered"))

		resp, err := authSvc.Register(context.Background(), req)

		assert.Error(t, err)
		assert.Nil(t, resp)
		assert.Contains(t, err.Error(), "already registered")
	})
}
