package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/ecommerce/backend/internal/categories/mapper"
	"github.com/ecommerce/backend/internal/categories/model"
	"github.com/ecommerce/backend/internal/categories/server"
	"github.com/ecommerce/backend/internal/categories/service"
	"github.com/ecommerce/backend/internal/common/apperror"
	"github.com/ecommerce/backend/internal/common/filters"
	"github.com/ecommerce/backend/internal/common/middleware"
	"github.com/ecommerce/backend/internal/common/pagination"
	jsonpatch "github.com/evanphx/json-patch/v5"
	"github.com/gin-gonic/gin"
)

type CategoryHandler struct {
	service service.CategoryService
}

func NewCategoryHandler(svc service.CategoryService) *CategoryHandler {
	return &CategoryHandler{service: svc}
}

// GetApiV1Categories lists all categories matching query parameters.
func (h *CategoryHandler) GetApiV1Categories(ctx context.Context, request server.GetApiV1CategoriesRequestObject) (server.GetApiV1CategoriesResponseObject, error) {
	var listQuery model.ListCategoriesQuery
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
		if f.Field == "parent_id" && f.Type == "is" {
			var pid uint
			hasPid := false
			if slice, ok := f.Value.([]interface{}); ok && len(slice) > 0 {
				if floatVal, ok := slice[0].(float64); ok {
					pid = uint(floatVal)
					hasPid = true
				} else if intVal, ok := slice[0].(int64); ok {
					pid = uint(intVal)
					hasPid = true
				} else if intVal, ok := slice[0].(int); ok {
					pid = uint(intVal)
					hasPid = true
				}
			} else {
				if floatVal, ok := f.Value.(float64); ok {
					pid = uint(floatVal)
					hasPid = true
				} else if intVal, ok := f.Value.(int64); ok {
					pid = uint(intVal)
					hasPid = true
				} else if intVal, ok := f.Value.(int); ok {
					pid = uint(intVal)
					hasPid = true
				}
			}
			if hasPid {
				listQuery.ParentID = &pid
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
	}

	cats, pageInfo, err := h.service.ListCategories(ctx, listQuery)
	if err != nil {
		errorCode, msg := mapError(err)
		return server.GetApiV1Categories400JSONResponse{
			ErrorResponseJSONResponse: server.ErrorResponseJSONResponse{
				ErrorCode: errorCode,
				Message:   msg,
			},
		}, nil
	}

	pageSize := pagination.DefaultPageSize
	if listQuery.PageSize != nil {
		pageSize = *listQuery.PageSize
	}

	pageTokens := pagination.ToPageTokens(pageInfo.Pages)

	return server.GetApiV1Categories200JSONResponse{
		CategoryListResponseJSONResponse: server.CategoryListResponseJSONResponse{
			Data: mapper.ToServerCategoryResponses(cats),
			PaginationInfo: &server.PaginationInfo{
				PageSize:         &pageSize,
				PageTokens:       &pageTokens,
				TotalCountApprox: ptr(int(pageInfo.TotalCountApprox)),
			},
		},
	}, nil
}

// PostApiV1Categories creates a new category.
func (h *CategoryHandler) PostApiV1Categories(ctx context.Context, request server.PostApiV1CategoriesRequestObject) (server.PostApiV1CategoriesResponseObject, error) {
	ginCtx, ok := ctx.(*gin.Context)
	if !ok {
		return server.PostApiV1Categories500JSONResponse{
			ErrorCode: ptr("INTERNAL_ERROR"),
			Message:   ptr("cannot obtain gin context"),
		}, nil
	}
	// Check authentication & admin role
	if _, ok := middleware.GetUserID(ginCtx); !ok {
		return server.PostApiV1Categories401JSONResponse{
			ErrorCode: ptr("UNAUTHORIZED"),
			Message:   ptr("authentication required"),
		}, nil
	}
	role, _ := middleware.GetUserRole(ginCtx)
	if role != "ADMIN" {
		return server.PostApiV1Categories403JSONResponse{
			ErrorCode: ptr("FORBIDDEN"),
			Message:   ptr("insufficient permissions"),
		}, nil
	}

	if request.Body == nil {
		return server.PostApiV1Categories400JSONResponse{
			ErrorResponseJSONResponse: server.ErrorResponseJSONResponse{
				ErrorCode: ptr("BAD_REQUEST"),
				Message:   ptr("request body is required"),
			},
		}, nil
	}

	var desc string
	if request.Body.Description != nil {
		desc = *request.Body.Description
	}

	var img string
	if request.Body.ImageUrl != nil {
		img = *request.Body.ImageUrl
	}

	var pid *uint
	if request.Body.ParentId != nil {
		pval := uint(*request.Body.ParentId)
		pid = &pval
	}

	var sort int
	if request.Body.SortOrder != nil {
		sort = *request.Body.SortOrder
	}

	req := model.CreateCategoryRequest{
		Name:        request.Body.Name,
		Slug:        request.Body.Slug,
		Description: desc,
		ImageURL:    img,
		ParentID:    pid,
		SortOrder:   sort,
	}

	cat, err := h.service.CreateCategory(ctx, req)
	if err != nil {
		errorCode, msg := mapError(err)
		return server.PostApiV1Categories400JSONResponse{
			ErrorResponseJSONResponse: server.ErrorResponseJSONResponse{
				ErrorCode: errorCode,
				Message:   msg,
			},
		}, nil
	}

	return server.PostApiV1Categories201JSONResponse{
		Id: int64(cat.ID),
	}, nil
}

// GetApiV1CategoriesSlugSlug retrieves a category by its slug.
func (h *CategoryHandler) GetApiV1CategoriesSlugSlug(ctx context.Context, request server.GetApiV1CategoriesSlugSlugRequestObject) (server.GetApiV1CategoriesSlugSlugResponseObject, error) {
	cat, err := h.service.GetCategoryBySlug(ctx, request.Slug)
	if err != nil {
		errorCode, msg := mapError(err)
		return server.GetApiV1CategoriesSlugSlug404JSONResponse{
			ErrorResponseJSONResponse: server.ErrorResponseJSONResponse{
				ErrorCode: errorCode,
				Message:   msg,
			},
		}, nil
	}

	res := mapper.ToServerCategoryResponse(cat)
	return server.GetApiV1CategoriesSlugSlug200JSONResponse{
		CategoryResponseJSONResponse: server.CategoryResponseJSONResponse(res),
	}, nil
}

// CustomCategoryTreeResponse custom response object to write nested children tree.
type CustomCategoryTreeResponse struct {
	Data []model.CategoryResponse `json:"data"`
}

func (r CustomCategoryTreeResponse) VisitGetApiV1CategoriesTreeResponse(w http.ResponseWriter) error {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(200)
	return json.NewEncoder(w).Encode(r)
}

// GetApiV1CategoriesTree retrieves the active category structured tree.
func (h *CategoryHandler) GetApiV1CategoriesTree(ctx context.Context, request server.GetApiV1CategoriesTreeRequestObject) (server.GetApiV1CategoriesTreeResponseObject, error) {
	tree, err := h.service.GetTree(ctx)
	if err != nil {
		errorCode, msg := mapError(err)
		return server.GetApiV1CategoriesTree500JSONResponse{
			ErrorResponseJSONResponse: server.ErrorResponseJSONResponse{
				ErrorCode: errorCode,
				Message:   msg,
			},
		}, nil
	}

	return CustomCategoryTreeResponse{Data: tree}, nil
}

// DeleteApiV1CategoriesId soft deletes a category.
func (h *CategoryHandler) DeleteApiV1CategoriesId(ctx context.Context, request server.DeleteApiV1CategoriesIdRequestObject) (server.DeleteApiV1CategoriesIdResponseObject, error) {
	ginCtx, ok := ctx.(*gin.Context)
	if !ok {
		return server.DeleteApiV1CategoriesId500JSONResponse{
			ErrorCode: ptr("INTERNAL_ERROR"),
			Message:   ptr("cannot obtain gin context"),
		}, nil
	}
	if _, ok := middleware.GetUserID(ginCtx); !ok {
		return server.DeleteApiV1CategoriesId401JSONResponse{
			ErrorResponseJSONResponse: server.ErrorResponseJSONResponse{
				ErrorCode: ptr("UNAUTHORIZED"),
				Message:   ptr("authentication required"),
			},
		}, nil
	}
	role, _ := middleware.GetUserRole(ginCtx)
	if role != "ADMIN" {
		return server.DeleteApiV1CategoriesId403JSONResponse{
			ErrorCode: ptr("FORBIDDEN"),
			Message:   ptr("insufficient permissions"),
		}, nil
	}

	err := h.service.DeleteCategory(ctx, uint(request.Id))
	if err != nil {
		errorCode, msg := mapError(err)
		var appErr apperror.AppError
		if errors.As(err, &appErr) && appErr.StatusCode() == 404 {
			return server.DeleteApiV1CategoriesId404JSONResponse{
				ErrorCode: errorCode,
				Message:   msg,
			}, nil
		}
		return server.DeleteApiV1CategoriesId500JSONResponse{
			ErrorCode: errorCode,
			Message:   msg,
		}, nil
	}

	return server.DeleteApiV1CategoriesId200Response{}, nil
}

// GetApiV1CategoriesId retrieves a single category by ID.
func (h *CategoryHandler) GetApiV1CategoriesId(ctx context.Context, request server.GetApiV1CategoriesIdRequestObject) (server.GetApiV1CategoriesIdResponseObject, error) {
	cat, err := h.service.GetCategoryByID(ctx, uint(request.Id))
	if err != nil {
		errorCode, msg := mapError(err)
		var appErr apperror.AppError
		if errors.As(err, &appErr) && appErr.StatusCode() == 404 {
			return server.GetApiV1CategoriesId404JSONResponse{
				ErrorResponseJSONResponse: server.ErrorResponseJSONResponse{
					ErrorCode: errorCode,
					Message:   msg,
				},
			}, nil
		}
		return server.GetApiV1CategoriesId500JSONResponse{
			ErrorCode: errorCode,
			Message:   msg,
		}, nil
	}

	res := mapper.ToServerCategoryResponse(cat)
	return server.GetApiV1CategoriesId200JSONResponse{
		CategoryResponseJSONResponse: server.CategoryResponseJSONResponse(res),
	}, nil
}

// PatchApiV1CategoriesId applies JSON Merge Patch to category.
func (h *CategoryHandler) PatchApiV1CategoriesId(ctx context.Context, request server.PatchApiV1CategoriesIdRequestObject) (server.PatchApiV1CategoriesIdResponseObject, error) {
	ginCtx, ok := ctx.(*gin.Context)
	if !ok {
		return server.PatchApiV1CategoriesId500JSONResponse{
			ErrorCode: ptr("INTERNAL_ERROR"),
			Message:   ptr("cannot obtain gin context"),
		}, nil
	}
	if _, ok := middleware.GetUserID(ginCtx); !ok {
		return server.PatchApiV1CategoriesId401JSONResponse{
			ErrorCode: ptr("UNAUTHORIZED"),
			Message:   ptr("authentication required"),
		}, nil
	}
	role, _ := middleware.GetUserRole(ginCtx)
	if role != "ADMIN" {
		return server.PatchApiV1CategoriesId403JSONResponse{
			ErrorCode: ptr("FORBIDDEN"),
			Message:   ptr("insufficient permissions"),
		}, nil
	}

	original, err := h.service.GetCategoryByID(ctx, uint(request.Id))
	if err != nil {
		errorCode, msg := mapError(err)
		var appErr apperror.AppError
		if errors.As(err, &appErr) && appErr.StatusCode() == 404 {
			return server.PatchApiV1CategoriesId404JSONResponse{
				ErrorCode: errorCode,
				Message:   msg,
			}, nil
		}
		return server.PatchApiV1CategoriesId500JSONResponse{
			ErrorCode: errorCode,
			Message:   msg,
		}, nil
	}
	originalJSON, _ := json.Marshal(original)

	bodyVal, exists := ginCtx.Get("cached_request_body")
	if !exists {
		return server.PatchApiV1CategoriesId400JSONResponse{
			ErrorResponseJSONResponse: server.ErrorResponseJSONResponse{
				ErrorCode: ptr("BAD_REQUEST"),
				Message:   ptr("request body is required"),
			},
		}, nil
	}
	patchJSON := bodyVal.([]byte)

	mergedJSON, err := jsonpatch.MergePatch(originalJSON, patchJSON)
	if err != nil {
		return server.PatchApiV1CategoriesId400JSONResponse{
			ErrorResponseJSONResponse: server.ErrorResponseJSONResponse{
				ErrorCode: ptr("BAD_REQUEST"),
				Message:   ptr("invalid patch data"),
			},
		}, nil
	}

	var req model.UpdateCategoryRequest
	if err := json.Unmarshal(mergedJSON, &req); err != nil {
		return server.PatchApiV1CategoriesId400JSONResponse{
			ErrorResponseJSONResponse: server.ErrorResponseJSONResponse{
				ErrorCode: ptr("BAD_REQUEST"),
				Message:   ptr(err.Error()),
			},
		}, nil
	}

	_, err = h.service.UpdateCategory(ctx, uint(request.Id), req)
	if err != nil {
		errorCode, msg := mapError(err)
		return server.PatchApiV1CategoriesId500JSONResponse{
			ErrorCode: errorCode,
			Message:   msg,
		}, nil
	}

	return server.PatchApiV1CategoriesId200Response{}, nil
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
