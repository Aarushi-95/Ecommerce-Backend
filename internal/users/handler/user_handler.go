package handler

import (
	"context"
	"encoding/json"
	"errors"
	"strings"

	"github.com/ecommerce/backend/internal/common/apperror"
	"github.com/ecommerce/backend/internal/common/filters"
	"github.com/ecommerce/backend/internal/common/middleware"
	"github.com/ecommerce/backend/internal/common/pagination"
	"github.com/ecommerce/backend/internal/users/mapper"
	"github.com/ecommerce/backend/internal/users/model"
	"github.com/ecommerce/backend/internal/users/server"
	"github.com/ecommerce/backend/internal/users/service"
	jsonpatch "github.com/evanphx/json-patch/v5"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// UserHandler groups all HTTP handlers for the /users resource.
type UserHandler struct {
	service service.UserService
	logger  *zap.Logger
}

// NewUserHandler constructs a UserHandler.
func NewUserHandler(svc service.UserService, logger *zap.Logger) *UserHandler {
	return &UserHandler{service: svc, logger: logger}
}

// GetApiV1Users lists all users matching optional filters and sorting criteria.
func (h *UserHandler) GetApiV1Users(ctx context.Context, request server.GetApiV1UsersRequestObject) (server.GetApiV1UsersResponseObject, error) {
	ginCtx, ok := ctx.(*gin.Context)
	if !ok {
		return server.GetApiV1Users500JSONResponse{
			ErrorCode: ptr("INTERNAL_ERROR"),
			Message:   ptr("cannot obtain gin context"),
		}, nil
	}

	role, _ := middleware.GetUserRole(ginCtx)
	if role != "ADMIN" {
		return server.GetApiV1Users403JSONResponse{
			ErrorCode: ptr("FORBIDDEN"),
			Message:   ptr("insufficient permissions"),
		}, nil
	}

	var listQuery model.ListUsersQuery
	listQuery.PageSize = request.Params.PageSize
	listQuery.PageToken = request.Params.PageToken

	if request.Params.SortBy != nil {
		sortField := string(request.Params.SortBy.Field)
		sortOrder := string(request.Params.SortBy.Order)
		listQuery.SortField = &sortField
		listQuery.SortOrder = &sortOrder
	}

	parsedFilters := filters.ParseFilter(request.Params.Filters)
	for _, f := range parsedFilters {
		if f.Field == "role" && f.Type == "is" {
			if slice, ok := f.Value.([]interface{}); ok && len(slice) > 0 {
				if strVal, ok := slice[0].(string); ok {
					listQuery.Role = &strVal
				}
			} else if strVal, ok := f.Value.(string); ok {
				listQuery.Role = &strVal
			}
		}
		if f.Field == "is_active" && f.Type == "is" {
			if slice, ok := f.Value.([]interface{}); ok && len(slice) > 0 {
				if boolVal, ok := slice[0].(bool); ok {
					listQuery.IsActive = &boolVal
				}
			} else if boolVal, ok := f.Value.(bool); ok {
				listQuery.IsActive = &boolVal
			}
		}
		if f.Field == "email" && f.Type == "contains" {
			if strVal, ok := f.Value.(string); ok {
				listQuery.Search = &strVal
			}
		}
	}

	usersList, pageInfo, err := h.service.ListUsers(ctx, listQuery)
	if err != nil {
		errorCode, msg := mapError(err)
		return server.GetApiV1Users400JSONResponse{
			ErrorResponseJSONResponse: server.ErrorResponseJSONResponse{
				ErrorCode: errorCode,
				Message:   msg,
			},
		}, nil
	}

	pageSize := 10
	if listQuery.PageSize != nil {
		pageSize = *listQuery.PageSize
	}

	pageTokens := pagination.ToPageTokens(pageInfo.Pages)

	return server.GetApiV1Users200JSONResponse{
		UserListResponseJSONResponse: server.UserListResponseJSONResponse{
			Data: mapper.ToUserListResponse(usersList),
			PaginationInfo: &server.PaginationInfo{
				PageSize:         &pageSize,
				PageTokens:       &pageTokens,
				TotalCountApprox: ptr(int(pageInfo.TotalCountApprox)),
			},
		},
	}, nil
}

// GetApiV1UsersMe retrieves the currently authenticated user profile.
func (h *UserHandler) GetApiV1UsersMe(ctx context.Context, request server.GetApiV1UsersMeRequestObject) (server.GetApiV1UsersMeResponseObject, error) {
	ginCtx, ok := ctx.(*gin.Context)
	if !ok {
		return server.GetApiV1UsersMe500JSONResponse{
			ErrorCode: ptr("INTERNAL_ERROR"),
			Message:   ptr("cannot obtain gin context"),
		}, nil
	}
	callerID, ok := middleware.GetUserID(ginCtx)
	if !ok {
		return server.GetApiV1UsersMe401JSONResponse{
			ErrorResponseJSONResponse: server.ErrorResponseJSONResponse{
				ErrorCode: ptr("UNAUTHORIZED"),
				Message:   ptr("authentication required"),
			},
		}, nil
	}

	user, err := h.service.GetUserByID(ctx, callerID)
	if err != nil {
		errorCode, msg := mapError(err)
		return server.GetApiV1UsersMe500JSONResponse{
			ErrorCode: errorCode,
			Message:   msg,
		}, nil
	}

	return server.GetApiV1UsersMe200JSONResponse{
		UserResponseJSONResponse: server.UserResponseJSONResponse(mapper.ToUserResponseObject(user)),
	}, nil
}

// GetApiV1UsersId retrieves a specific user profile by ID.
func (h *UserHandler) GetApiV1UsersId(ctx context.Context, request server.GetApiV1UsersIdRequestObject) (server.GetApiV1UsersIdResponseObject, error) {
	ginCtx, ok := ctx.(*gin.Context)
	if !ok {
		return server.GetApiV1UsersId500JSONResponse{
			ErrorCode: ptr("INTERNAL_ERROR"),
			Message:   ptr("cannot obtain gin context"),
		}, nil
	}

	callerID, _ := middleware.GetUserID(ginCtx)
	role, _ := middleware.GetUserRole(ginCtx)
	if role != "ADMIN" && callerID != uint(request.Id) {
		return server.GetApiV1UsersId403JSONResponse{
			ErrorCode: ptr("FORBIDDEN"),
			Message:   ptr("you may only view your own profile"),
		}, nil
	}

	user, err := h.service.GetUserByID(ctx, uint(request.Id))
	if err != nil {
		errorCode, msg := mapError(err)
		var appErr apperror.AppError
		if errors.As(err, &appErr) && appErr.StatusCode() == 404 {
			return server.GetApiV1UsersId404JSONResponse{
				ErrorCode: errorCode,
				Message:   msg,
			}, nil
		}
		return server.GetApiV1UsersId500JSONResponse{
			ErrorCode: errorCode,
			Message:   msg,
		}, nil
	}

	return server.GetApiV1UsersId200JSONResponse{
		UserResponseJSONResponse: server.UserResponseJSONResponse(mapper.ToUserResponseObject(user)),
	}, nil
}

// DeleteApiV1UsersId soft deletes a user profile.
func (h *UserHandler) DeleteApiV1UsersId(ctx context.Context, request server.DeleteApiV1UsersIdRequestObject) (server.DeleteApiV1UsersIdResponseObject, error) {
	ginCtx, ok := ctx.(*gin.Context)
	if !ok {
		return server.DeleteApiV1UsersId500JSONResponse{
			ErrorCode: ptr("INTERNAL_ERROR"),
			Message:   ptr("cannot obtain gin context"),
		}, nil
	}
	role, _ := middleware.GetUserRole(ginCtx)
	if role != "ADMIN" {
		return server.DeleteApiV1UsersId403JSONResponse{
			ErrorCode: ptr("FORBIDDEN"),
			Message:   ptr("insufficient permissions"),
		}, nil
	}

	err := h.service.DeleteUser(ctx, uint(request.Id))
	if err != nil {
		errorCode, msg := mapError(err)
		var appErr apperror.AppError
		if errors.As(err, &appErr) && appErr.StatusCode() == 404 {
			return server.DeleteApiV1UsersId404JSONResponse{
				ErrorCode: errorCode,
				Message:   msg,
			}, nil
		}
		return server.DeleteApiV1UsersId500JSONResponse{
			ErrorCode: errorCode,
			Message:   msg,
		}, nil
	}

	return server.DeleteApiV1UsersId200Response{}, nil
}

// PatchApiV1UsersId applies a JSON Merge Patch (RFC 7396) to a user profile.
func (h *UserHandler) PatchApiV1UsersId(ctx context.Context, request server.PatchApiV1UsersIdRequestObject) (server.PatchApiV1UsersIdResponseObject, error) {
	ginCtx, ok := ctx.(*gin.Context)
	if !ok {
		return server.PatchApiV1UsersId500JSONResponse{
			ErrorCode: ptr("INTERNAL_ERROR"),
			Message:   ptr("cannot obtain gin context"),
		}, nil
	}

	callerID, _ := middleware.GetUserID(ginCtx)
	role, _ := middleware.GetUserRole(ginCtx)
	if role != "ADMIN" && callerID != uint(request.Id) {
		return server.PatchApiV1UsersId403JSONResponse{
			ErrorCode: ptr("FORBIDDEN"),
			Message:   ptr("you may only update your own profile"),
		}, nil
	}

	original, err := h.service.GetUserByID(ctx, uint(request.Id))
	if err != nil {
		errorCode, msg := mapError(err)
		var appErr apperror.AppError
		if errors.As(err, &appErr) && appErr.StatusCode() == 404 {
			return server.PatchApiV1UsersId404JSONResponse{
				ErrorCode: errorCode,
				Message:   msg,
			}, nil
		}
		return server.PatchApiV1UsersId500JSONResponse{
			ErrorCode: errorCode,
			Message:   msg,
		}, nil
	}
	originalJSON, _ := json.Marshal(original)

	bodyVal, exists := ginCtx.Get("cached_request_body")
	if !exists {
		return server.PatchApiV1UsersId400JSONResponse{
			ErrorResponseJSONResponse: server.ErrorResponseJSONResponse{
				ErrorCode: ptr("BAD_REQUEST"),
				Message:   ptr("request body is required"),
			},
		}, nil
	}
	patchJSON := bodyVal.([]byte)

	mergedJSON, err := jsonpatch.MergePatch(originalJSON, patchJSON)
	if err != nil {
		return server.PatchApiV1UsersId400JSONResponse{
			ErrorResponseJSONResponse: server.ErrorResponseJSONResponse{
				ErrorCode: ptr("BAD_REQUEST"),
				Message:   ptr("invalid patch data"),
			},
		}, nil
	}

	var req model.UpdateUserRequest
	if err := json.Unmarshal(mergedJSON, &req); err != nil {
		return server.PatchApiV1UsersId400JSONResponse{
			ErrorResponseJSONResponse: server.ErrorResponseJSONResponse{
				ErrorCode: ptr("BAD_REQUEST"),
				Message:   ptr(err.Error()),
			},
		}, nil
	}

	user, err := h.service.UpdateUser(ctx, uint(request.Id), req)
	if err != nil {
		errorCode, msg := mapError(err)
		return server.PatchApiV1UsersId500JSONResponse{
			ErrorCode: errorCode,
			Message:   msg,
		}, nil
	}

	return server.PatchApiV1UsersId200JSONResponse{
		UserResponseJSONResponse: server.UserResponseJSONResponse(mapper.ToUserResponseObject(user)),
	}, nil
}

// PutApiV1UsersIdPassword changes a user's password.
func (h *UserHandler) PutApiV1UsersIdPassword(ctx context.Context, request server.PutApiV1UsersIdPasswordRequestObject) (server.PutApiV1UsersIdPasswordResponseObject, error) {
	ginCtx, ok := ctx.(*gin.Context)
	if !ok {
		return server.PutApiV1UsersIdPassword500JSONResponse{
			ErrorCode: ptr("INTERNAL_ERROR"),
			Message:   ptr("cannot obtain gin context"),
		}, nil
	}

	callerID, _ := middleware.GetUserID(ginCtx)
	if callerID != uint(request.Id) {
		return server.PutApiV1UsersIdPassword403JSONResponse{
			ErrorCode: ptr("FORBIDDEN"),
			Message:   ptr("you may only change your own password"),
		}, nil
	}

	if request.Body == nil {
		return server.PutApiV1UsersIdPassword400JSONResponse{
			ErrorResponseJSONResponse: server.ErrorResponseJSONResponse{
				ErrorCode: ptr("BAD_REQUEST"),
				Message:   ptr("request body is required"),
			},
		}, nil
	}

	err := h.service.ChangePassword(ctx, uint(request.Id), request.Body.CurrentPassword, request.Body.NewPassword)
	if err != nil {
		errorCode, msg := mapError(err)
		var appErr apperror.AppError
		if errors.As(err, &appErr) {
			if appErr.StatusCode() == 400 {
				return server.PutApiV1UsersIdPassword400JSONResponse{
					ErrorResponseJSONResponse: server.ErrorResponseJSONResponse{
						ErrorCode: errorCode,
						Message:   msg,
					},
				}, nil
			}
			if appErr.StatusCode() == 404 {
				return server.PutApiV1UsersIdPassword404JSONResponse{
					ErrorCode: errorCode,
					Message:   msg,
				}, nil
			}
		}
		return server.PutApiV1UsersIdPassword500JSONResponse{
			ErrorCode: errorCode,
			Message:   msg,
		}, nil
	}

	return server.PutApiV1UsersIdPassword200Response{}, nil
}

// PatchApiV1UsersIdRole updates a user's role (ADMIN only).
func (h *UserHandler) PatchApiV1UsersIdRole(ctx context.Context, request server.PatchApiV1UsersIdRoleRequestObject) (server.PatchApiV1UsersIdRoleResponseObject, error) {
	ginCtx, ok := ctx.(*gin.Context)
	if !ok {
		return server.PatchApiV1UsersIdRole500JSONResponse{
			ErrorCode: ptr("INTERNAL_ERROR"),
			Message:   ptr("cannot obtain gin context"),
		}, nil
	}
	role, _ := middleware.GetUserRole(ginCtx)
	if role != "ADMIN" {
		return server.PatchApiV1UsersIdRole403JSONResponse{
			ErrorCode: ptr("FORBIDDEN"),
			Message:   ptr("insufficient permissions"),
		}, nil
	}

	if request.Body == nil {
		return server.PatchApiV1UsersIdRole400JSONResponse{
			ErrorResponseJSONResponse: server.ErrorResponseJSONResponse{
				ErrorCode: ptr("BAD_REQUEST"),
				Message:   ptr("request body is required"),
			},
		}, nil
	}

	req := model.UpdateUserRoleRequest{
		Role: strings.ToUpper(string(request.Body.Role)),
	}

	_, err := h.service.UpdateUserRole(ctx, uint(request.Id), req)
	if err != nil {
		errorCode, msg := mapError(err)
		var appErr apperror.AppError
		if errors.As(err, &appErr) {
			if appErr.StatusCode() == 400 {
				return server.PatchApiV1UsersIdRole400JSONResponse{
					ErrorResponseJSONResponse: server.ErrorResponseJSONResponse{
						ErrorCode: errorCode,
						Message:   msg,
					},
				}, nil
			}
			if appErr.StatusCode() == 404 {
				return server.PatchApiV1UsersIdRole404JSONResponse{
					ErrorCode: errorCode,
					Message:   msg,
				}, nil
			}
		}
		return server.PatchApiV1UsersIdRole500JSONResponse{
			ErrorCode: errorCode,
			Message:   msg,
		}, nil
	}

	return server.PatchApiV1UsersIdRole200Response{}, nil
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
