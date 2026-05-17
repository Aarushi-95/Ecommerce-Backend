package handler

import (
	"encoding/json"
	"net/http/httptest"
	"testing"

	"github.com/ecommerce/backend/internal/users/model"
	"github.com/ecommerce/backend/internal/users/server"
	"github.com/ecommerce/backend/internal/users/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
	"go.uber.org/zap"
)

func TestUserHandler_GetMe(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSvc := service.NewMockUserService(ctrl)
	logger := zap.NewNop()
	h := NewUserHandler(mockSvc, logger)

	t.Run("successful get me", func(t *testing.T) {
		userID := uint(1)
		resp := &model.UserResponse{
			ID:    userID,
			Email: "test@example.com",
		}

		mockSvc.EXPECT().GetUserByID(gomock.Any(), userID).Return(resp, nil)

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Set("user_id", userID)

		res, err := h.GetApiV1UsersMe(c, server.GetApiV1UsersMeRequestObject{})
		assert.NoError(t, err)

		jsonRes, ok := res.(server.GetApiV1UsersMe200JSONResponse)
		assert.True(t, ok)
		assert.Equal(t, "test@example.com", string(jsonRes.Email))
	})
}

func TestUserHandler_UpdateUser(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSvc := service.NewMockUserService(ctrl)
	logger := zap.NewNop()
	h := NewUserHandler(mockSvc, logger)

	t.Run("successful update user", func(t *testing.T) {
		userID := uint(1)
		req := model.UpdateUserRequest{
			FirstName: "Updated",
		}
		resp := &model.UserResponse{
			ID:        userID,
			FirstName: "Updated",
		}

		originalUser := &model.UserResponse{
			ID:        userID,
			FirstName: "Original",
		}
		mockSvc.EXPECT().GetUserByID(gomock.Any(), userID).Return(originalUser, nil)
		mockSvc.EXPECT().UpdateUser(gomock.Any(), userID, req).Return(resp, nil)

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Set("user_id", userID)

		jsonBytes, _ := json.Marshal(req)
		c.Set("cached_request_body", jsonBytes)

		reqObject := server.PatchApiV1UsersIdRequestObject{
			Id: 1,
			Body: &server.PatchApiV1UsersIdJSONRequestBody{
				FirstName: ptr("Updated"),
			},
		}

		res, err := h.PatchApiV1UsersId(c, reqObject)
		assert.NoError(t, err)

		jsonRes, ok := res.(server.PatchApiV1UsersId200JSONResponse)
		assert.True(t, ok)
		assert.Equal(t, "Updated", jsonRes.FirstName)
	})
}
