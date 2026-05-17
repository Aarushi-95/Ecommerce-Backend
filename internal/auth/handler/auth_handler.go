package handler

import (
	"context"
	"errors"

	"github.com/ecommerce/backend/internal/auth/model"
	"github.com/ecommerce/backend/internal/auth/server"
	"github.com/ecommerce/backend/internal/auth/service"
	"github.com/ecommerce/backend/internal/common/apperror"
)

type AuthHandler struct {
	service service.AuthService
}

func NewAuthHandler(svc service.AuthService) *AuthHandler {
	return &AuthHandler{service: svc}
}

// Login
// (POST /api/v1/auth/login)
func (h *AuthHandler) PostApiV1AuthLogin(ctx context.Context, request server.PostApiV1AuthLoginRequestObject) (server.PostApiV1AuthLoginResponseObject, error) {
	if request.Body == nil {
		return server.PostApiV1AuthLogin400JSONResponse{
			ErrorResponseJSONResponse: server.ErrorResponseJSONResponse{
				ErrorCode: ptr("BAD_REQUEST"),
				Message:   ptr("request body is required"),
			},
		}, nil
	}

	req := model.LoginRequest{
		Email:    string(request.Body.Email),
		Password: request.Body.Password,
	}

	tokens, err := h.service.Login(ctx, req)
	if err != nil {
		errorCode, msg := mapError(err)
		var appErr apperror.AppError
		if errors.As(err, &appErr) && appErr.StatusCode() == 401 {
			return server.PostApiV1AuthLogin401JSONResponse{
				ErrorCode: errorCode,
				Message:   msg,
			}, nil
		}
		return server.PostApiV1AuthLogin400JSONResponse{
			ErrorResponseJSONResponse: server.ErrorResponseJSONResponse{
				ErrorCode: errorCode,
				Message:   msg,
			},
		}, nil
	}

	return server.PostApiV1AuthLogin200JSONResponse{
		TokenResponseJSONResponse: server.TokenResponseJSONResponse{
			AccessToken:  tokens.AccessToken,
			ExpiresIn:    tokens.ExpiresIn,
			RefreshToken: tokens.RefreshToken,
		},
	}, nil
}

// Refresh token
// (POST /api/v1/auth/refresh)
func (h *AuthHandler) PostApiV1AuthRefresh(ctx context.Context, request server.PostApiV1AuthRefreshRequestObject) (server.PostApiV1AuthRefreshResponseObject, error) {
	if request.Body == nil {
		return server.PostApiV1AuthRefresh400JSONResponse{
			ErrorResponseJSONResponse: server.ErrorResponseJSONResponse{
				ErrorCode: ptr("BAD_REQUEST"),
				Message:   ptr("request body is required"),
			},
		}, nil
	}

	tokens, err := h.service.RefreshToken(ctx, request.Body.RefreshToken)
	if err != nil {
		errorCode, msg := mapError(err)
		var appErr apperror.AppError
		if errors.As(err, &appErr) && appErr.StatusCode() == 401 {
			return server.PostApiV1AuthRefresh401JSONResponse{
				ErrorCode: errorCode,
				Message:   msg,
			}, nil
		}
		return server.PostApiV1AuthRefresh400JSONResponse{
			ErrorResponseJSONResponse: server.ErrorResponseJSONResponse{
				ErrorCode: errorCode,
				Message:   msg,
			},
		}, nil
	}

	return server.PostApiV1AuthRefresh200JSONResponse{
		TokenResponseJSONResponse: server.TokenResponseJSONResponse{
			AccessToken:  tokens.AccessToken,
			ExpiresIn:    tokens.ExpiresIn,
			RefreshToken: tokens.RefreshToken,
		},
	}, nil
}

// Register a new user
// (POST /api/v1/auth/register)
func (h *AuthHandler) PostApiV1AuthRegister(ctx context.Context, request server.PostApiV1AuthRegisterRequestObject) (server.PostApiV1AuthRegisterResponseObject, error) {
	if request.Body == nil {
		return server.PostApiV1AuthRegister400JSONResponse{
			ErrorResponseJSONResponse: server.ErrorResponseJSONResponse{
				ErrorCode: ptr("BAD_REQUEST"),
				Message:   ptr("request body is required"),
			},
		}, nil
	}

	var phone string
	if request.Body.Phone != nil {
		phone = *request.Body.Phone
	}

	req := model.RegisterRequest{
		FirstName: request.Body.FirstName,
		LastName:  request.Body.LastName,
		Email:     string(request.Body.Email),
		Password:  request.Body.Password,
		Phone:     phone,
	}

	tokens, err := h.service.Register(ctx, req)
	if err != nil {
		errorCode, msg := mapError(err)
		var appErr apperror.AppError
		if errors.As(err, &appErr) && appErr.StatusCode() == 409 {
			return server.PostApiV1AuthRegister409JSONResponse{
				ErrorCode: errorCode,
				Message:   msg,
			}, nil
		}
		return server.PostApiV1AuthRegister400JSONResponse{
			ErrorResponseJSONResponse: server.ErrorResponseJSONResponse{
				ErrorCode: errorCode,
				Message:   msg,
			},
		}, nil
	}

	return server.PostApiV1AuthRegister201JSONResponse{
		TokenResponseJSONResponse: server.TokenResponseJSONResponse{
			AccessToken:  tokens.AccessToken,
			ExpiresIn:    tokens.ExpiresIn,
			RefreshToken: tokens.RefreshToken,
		},
	}, nil
}

func ptr[T any](v T) *T {
	return &v
}

func mapError(err error) (errorCode *string, message *string) {
	var appErr apperror.AppError
	if errors.As(err, &appErr) {
		return ptr("ERROR"), ptr(appErr.Error())
	}
	return ptr("INTERNAL_ERROR"), ptr("internal server error")
}
