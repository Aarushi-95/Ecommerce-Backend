package handler

import (
	"net/http/httptest"
	"testing"

	"github.com/ecommerce/backend/internal/auth/model"
	"github.com/ecommerce/backend/internal/auth/server"
	"github.com/ecommerce/backend/internal/auth/service"
	"github.com/ecommerce/backend/internal/common/apperror"
	"github.com/gin-gonic/gin"
	openapi_types "github.com/oapi-codegen/runtime/types"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

func TestAuthHandler_Login(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSvc := service.NewMockAuthService(ctrl)
	h := NewAuthHandler(mockSvc)

	t.Run("successful login", func(t *testing.T) {
		req := model.LoginRequest{
			Email:    "test@example.com",
			Password: "password123",
		}
		resp := &model.TokenResponse{
			AccessToken: "token_123",
		}

		mockSvc.EXPECT().Login(gomock.Any(), req).Return(resp, nil)

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)

		reqObject := server.PostApiV1AuthLoginRequestObject{
			Body: &server.PostApiV1AuthLoginJSONRequestBody{
				Email:    openapi_types.Email("test@example.com"),
				Password: "password123",
			},
		}

		res, err := h.PostApiV1AuthLogin(c, reqObject)
		assert.NoError(t, err)

		jsonRes, ok := res.(server.PostApiV1AuthLogin200JSONResponse)
		assert.True(t, ok)
		assert.Equal(t, "token_123", jsonRes.AccessToken)
	})

	t.Run("invalid credentials", func(t *testing.T) {
		req := model.LoginRequest{
			Email:    "test@example.com",
			Password: "wrong",
		}

		mockSvc.EXPECT().Login(gomock.Any(), req).Return(nil, apperror.NewUnauthorizedError("invalid email or password"))

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)

		reqObject := server.PostApiV1AuthLoginRequestObject{
			Body: &server.PostApiV1AuthLoginJSONRequestBody{
				Email:    openapi_types.Email("test@example.com"),
				Password: "wrong",
			},
		}

		res, err := h.PostApiV1AuthLogin(c, reqObject)
		assert.NoError(t, err)

		_, ok := res.(server.PostApiV1AuthLogin401JSONResponse)
		assert.True(t, ok)
	})
}

func TestAuthHandler_Register(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSvc := service.NewMockAuthService(ctrl)
	h := NewAuthHandler(mockSvc)

	t.Run("successful registration", func(t *testing.T) {
		req := model.RegisterRequest{
			Email:     "new@example.com",
			Password:  "password123",
			FirstName: "John",
			LastName:  "Doe",
		}
		resp := &model.TokenResponse{AccessToken: "new_token"}

		mockSvc.EXPECT().Register(gomock.Any(), req).Return(resp, nil)

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)

		reqObject := server.PostApiV1AuthRegisterRequestObject{
			Body: &server.PostApiV1AuthRegisterJSONRequestBody{
				Email:     openapi_types.Email("new@example.com"),
				Password:  "password123",
				FirstName: "John",
				LastName:  "Doe",
			},
		}

		res, err := h.PostApiV1AuthRegister(c, reqObject)
		assert.NoError(t, err)

		jsonRes, ok := res.(server.PostApiV1AuthRegister201JSONResponse)
		assert.True(t, ok)
		assert.Equal(t, "new_token", jsonRes.AccessToken)
	})

	t.Run("email already registered", func(t *testing.T) {
		req := model.RegisterRequest{
			Email:     "existing@example.com",
			Password:  "password123",
			FirstName: "Jane",
			LastName:  "Doe",
		}

		mockSvc.EXPECT().Register(gomock.Any(), req).Return(nil, apperror.NewConflictError("email already registered"))

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)

		reqObject := server.PostApiV1AuthRegisterRequestObject{
			Body: &server.PostApiV1AuthRegisterJSONRequestBody{
				Email:     openapi_types.Email("existing@example.com"),
				Password:  "password123",
				FirstName: "Jane",
				LastName:  "Doe",
			},
		}

		res, err := h.PostApiV1AuthRegister(c, reqObject)
		assert.NoError(t, err)

		_, ok := res.(server.PostApiV1AuthRegister409JSONResponse)
		assert.True(t, ok)
	})
}
