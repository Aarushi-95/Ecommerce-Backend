package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/ecommerce/backend/internal/users/model"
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
		c.Request, _ = http.NewRequest("GET", "/api/v1/users/me", nil)

		h.GetMe(c)

		assert.Equal(t, http.StatusOK, w.Code)
		assert.Contains(t, w.Body.String(), "test@example.com")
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

		mockSvc.EXPECT().UpdateUser(gomock.Any(), userID, req).Return(resp, nil)

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)

		c.Set("user_id", userID)
		c.Params = []gin.Param{{Key: "id", Value: "1"}}

		jsonBytes, _ := json.Marshal(req)
		c.Request, _ = http.NewRequest("PUT", "/api/v1/users/1", bytes.NewBuffer(jsonBytes))
		c.Request.Header.Set("Content-Type", "application/json")

		h.UpdateUser(c)

		assert.Equal(t, http.StatusOK, w.Code)
		assert.Contains(t, w.Body.String(), "Updated")
	})
}
