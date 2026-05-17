package handler

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/ecommerce/backend/internal/common/apperror"
	"github.com/ecommerce/backend/internal/common/filters"
	"github.com/ecommerce/backend/internal/common/middleware"
	"github.com/ecommerce/backend/internal/common/pagination"
	"github.com/ecommerce/backend/internal/products/mapper"
	"github.com/ecommerce/backend/internal/products/model"
	"github.com/ecommerce/backend/internal/products/server"
	"github.com/ecommerce/backend/internal/products/service"
	jsonpatch "github.com/evanphx/json-patch/v5"
	"github.com/gin-gonic/gin"
)

type ProductHandler struct {
	service service.ProductService
}

func NewProductHandler(svc service.ProductService) *ProductHandler {
	return &ProductHandler{service: svc}
}

func getFloatVal(val interface{}) (float64, bool) {
	if slice, ok := val.([]interface{}); ok && len(slice) > 0 {
		val = slice[0]
	}
	if f, ok := val.(float64); ok {
		return f, true
	}
	if i, ok := val.(int64); ok {
		return float64(i), true
	}
	if i, ok := val.(int); ok {
		return float64(i), true
	}
	return 0, false
}

// GetApiV1Products list products.
func (h *ProductHandler) GetApiV1Products(ctx context.Context, request server.GetApiV1ProductsRequestObject) (server.GetApiV1ProductsResponseObject, error) {
	var query model.ListProductsQuery
	query.PageSize = request.Params.PageSize
	query.PageToken = request.Params.PageToken

	if request.Params.SortBy != nil {
		sortField := string(request.Params.SortBy.Field)
		sortOrder := string(request.Params.SortBy.Order)
		query.SortField = &sortField
		query.SortOrder = &sortOrder
	}

	parsedFilters := filters.ParseFilter(request.Params.Filters)
	for _, f := range parsedFilters {
		switch f.Field {
		case "category_id":
			if f.Type == "is" {
				if floatVal, ok := getFloatVal(f.Value); ok {
					cid := uint(floatVal)
					query.CategoryID = &cid
				}
			}
		case "is_active":
			if f.Type == "is" {
				if boolVal, ok := f.Value.(bool); ok {
					query.IsActive = &boolVal
				}
			}
		case "brand":
			if f.Type == "is" {
				if strVal, ok := f.Value.(string); ok {
					query.Brand = &strVal
				}
			}
		case "is_featured":
			if f.Type == "is" {
				if boolVal, ok := f.Value.(bool); ok {
					query.IsFeatured = &boolVal
				}
			}
		}
	}

	products, pageInfo, err := h.service.ListProducts(ctx, query)
	if err != nil {
		errorCode, msg := mapError(err)
		return server.GetApiV1Products400JSONResponse{
			ErrorResponseJSONResponse: server.ErrorResponseJSONResponse{
				ErrorCode: errorCode,
				Message:   msg,
			},
		}, nil
	}

	pageSize := pagination.DefaultPageSize
	if query.PageSize != nil {
		pageSize = *query.PageSize
	}

	pageTokens := pagination.ToPageTokens(pageInfo.Pages)

	return server.GetApiV1Products200JSONResponse{
		ProductListResponseJSONResponse: server.ProductListResponseJSONResponse{
			Data: mapper.ToServerProductResponses(products),
			PaginationInfo: &server.PaginationInfo{
				PageSize:         &pageSize,
				PageTokens:       &pageTokens,
				TotalCountApprox: ptr(int(pageInfo.TotalCountApprox)),
			},
		},
	}, nil
}

// PostApiV1Products creates a product.
func (h *ProductHandler) PostApiV1Products(ctx context.Context, request server.PostApiV1ProductsRequestObject) (server.PostApiV1ProductsResponseObject, error) {
	ginCtx, ok := ctx.(*gin.Context)
	if !ok {
		return server.PostApiV1Products500JSONResponse{
			ErrorCode: ptr("INTERNAL_ERROR"),
			Message:   ptr("cannot obtain gin context"),
		}, nil
	}

	sellerID, ok := middleware.GetUserID(ginCtx)
	if !ok {
		return server.PostApiV1Products401JSONResponse{
			ErrorCode: ptr("UNAUTHORIZED"),
			Message:   ptr("unauthorized"),
		}, nil
	}

	role, _ := middleware.GetUserRole(ginCtx)
	if role != "ADMIN" && role != "SELLER" {
		return server.PostApiV1Products403JSONResponse{
			ErrorCode: ptr("FORBIDDEN"),
			Message:   ptr("insufficient permissions"),
		}, nil
	}

	if request.Body == nil {
		return server.PostApiV1Products400JSONResponse{
			ErrorResponseJSONResponse: server.ErrorResponseJSONResponse{
				ErrorCode: ptr("BAD_REQUEST"),
				Message:   ptr("request body is required"),
			},
		}, nil
	}

	var tags string
	if request.Body.Tags != nil {
		tags = *request.Body.Tags
	}
	var imageUrls string
	if request.Body.ImageUrls != nil {
		imageUrls = *request.Body.ImageUrls
	}
	var cp float64
	if request.Body.ComparePrice != nil {
		cp = *request.Body.ComparePrice
	}
	var brand string
	if request.Body.Brand != nil {
		brand = *request.Body.Brand
	}
	var desc string
	if request.Body.Description != nil {
		desc = *request.Body.Description
	}
	var w float64
	if request.Body.Weight != nil {
		w = *request.Body.Weight
	}

	var catID uint
	if request.Body.CategoryId != nil {
		catID = uint(*request.Body.CategoryId)
	}

	req := model.CreateProductRequest{
		Name:         request.Body.Name,
		Slug:         request.Body.Slug,
		Description:  desc,
		SKU:          request.Body.Sku,
		Price:        request.Body.Price,
		ComparePrice: cp,
		CategoryID:   catID,
		Brand:        brand,
		Tags:         tags,
		ImageURLs:    imageUrls,
		Weight:       w,
		IsFeatured:   false,
	}

	p, err := h.service.CreateProduct(ctx, sellerID, req)
	if err != nil {
		errorCode, msg := mapError(err)
		return server.PostApiV1Products400JSONResponse{
			ErrorResponseJSONResponse: server.ErrorResponseJSONResponse{
				ErrorCode: errorCode,
				Message:   msg,
			},
		}, nil
	}

	return server.PostApiV1Products201JSONResponse{
		Id: int64(p.ID),
	}, nil
}

// GetApiV1ProductsSlugSlug gets product by slug.
func (h *ProductHandler) GetApiV1ProductsSlugSlug(ctx context.Context, request server.GetApiV1ProductsSlugSlugRequestObject) (server.GetApiV1ProductsSlugSlugResponseObject, error) {
	p, err := h.service.GetProductBySlug(ctx, request.Slug)
	if err != nil {
		errorCode, msg := mapError(err)
		return server.GetApiV1ProductsSlugSlug404JSONResponse{
			ErrorResponseJSONResponse: server.ErrorResponseJSONResponse{
				ErrorCode: errorCode,
				Message:   msg,
			},
		}, nil
	}

	res := mapper.ToServerProductResponse(*p)
	return server.GetApiV1ProductsSlugSlug200JSONResponse{
		ProductResponseJSONResponse: server.ProductResponseJSONResponse(res),
	}, nil
}

// DeleteApiV1ProductsId deletes product.
func (h *ProductHandler) DeleteApiV1ProductsId(ctx context.Context, request server.DeleteApiV1ProductsIdRequestObject) (server.DeleteApiV1ProductsIdResponseObject, error) {
	ginCtx, ok := ctx.(*gin.Context)
	if !ok {
		return server.DeleteApiV1ProductsId500JSONResponse{
			ErrorCode: ptr("INTERNAL_ERROR"),
			Message:   ptr("cannot obtain gin context"),
		}, nil
	}

	sellerID, ok := middleware.GetUserID(ginCtx)
	if !ok {
		return server.DeleteApiV1ProductsId401JSONResponse{
			ErrorResponseJSONResponse: server.ErrorResponseJSONResponse{
				ErrorCode: ptr("UNAUTHORIZED"),
				Message:   ptr("unauthorized"),
			},
		}, nil
	}

	role, _ := middleware.GetUserRole(ginCtx)
	if role != "ADMIN" && role != "SELLER" {
		return server.DeleteApiV1ProductsId403JSONResponse{
			ErrorCode: ptr("FORBIDDEN"),
			Message:   ptr("insufficient permissions"),
		}, nil
	}

	if role == "ADMIN" {
		sellerID = 0
	}

	if err := h.service.DeleteProduct(ctx, uint(request.Id), sellerID); err != nil {
		errorCode, msg := mapError(err)
		var appErr apperror.AppError
		if errors.As(err, &appErr) && appErr.StatusCode() == 404 {
			return server.DeleteApiV1ProductsId404JSONResponse{
				ErrorCode: errorCode,
				Message:   msg,
			}, nil
		}
		return server.DeleteApiV1ProductsId500JSONResponse{
			ErrorCode: errorCode,
			Message:   msg,
		}, nil
	}

	return server.DeleteApiV1ProductsId200Response{}, nil
}

// GetApiV1ProductsId gets product by ID.
func (h *ProductHandler) GetApiV1ProductsId(ctx context.Context, request server.GetApiV1ProductsIdRequestObject) (server.GetApiV1ProductsIdResponseObject, error) {
	p, err := h.service.GetProductByID(ctx, uint(request.Id))
	if err != nil {
		errorCode, msg := mapError(err)
		return server.GetApiV1ProductsId404JSONResponse{
			ErrorResponseJSONResponse: server.ErrorResponseJSONResponse{
				ErrorCode: errorCode,
				Message:   msg,
			},
		}, nil
	}

	res := mapper.ToServerProductResponse(*p)
	return server.GetApiV1ProductsId200JSONResponse{
		ProductResponseJSONResponse: server.ProductResponseJSONResponse(res),
	}, nil
}

// PatchApiV1ProductsId updates product.
func (h *ProductHandler) PatchApiV1ProductsId(ctx context.Context, request server.PatchApiV1ProductsIdRequestObject) (server.PatchApiV1ProductsIdResponseObject, error) {
	ginCtx, ok := ctx.(*gin.Context)
	if !ok {
		return server.PatchApiV1ProductsId500JSONResponse{
			ErrorCode: ptr("INTERNAL_ERROR"),
			Message:   ptr("cannot obtain gin context"),
		}, nil
	}

	sellerID, ok := middleware.GetUserID(ginCtx)
	if !ok {
		return server.PatchApiV1ProductsId401JSONResponse{
			ErrorCode: ptr("UNAUTHORIZED"),
			Message:   ptr("unauthorized"),
		}, nil
	}

	role, _ := middleware.GetUserRole(ginCtx)
	if role != "ADMIN" && role != "SELLER" {
		return server.PatchApiV1ProductsId403JSONResponse{
			ErrorCode: ptr("FORBIDDEN"),
			Message:   ptr("insufficient permissions"),
		}, nil
	}

	if role == "ADMIN" {
		sellerID = 0
	}

	original, err := h.service.GetProductByID(ctx, uint(request.Id))
	if err != nil {
		errorCode, msg := mapError(err)
		var appErr apperror.AppError
		if errors.As(err, &appErr) && appErr.StatusCode() == 404 {
			return server.PatchApiV1ProductsId404JSONResponse{
				ErrorCode: errorCode,
				Message:   msg,
			}, nil
		}
		return server.PatchApiV1ProductsId500JSONResponse{
			ErrorCode: errorCode,
			Message:   msg,
		}, nil
	}

	originalJSON, _ := json.Marshal(original)

	var patchJSON []byte
	if bodyVal, exists := ginCtx.Get("cached_request_body"); exists {
		patchJSON = bodyVal.([]byte)
	} else {
		return server.PatchApiV1ProductsId400JSONResponse{
			ErrorResponseJSONResponse: server.ErrorResponseJSONResponse{
				ErrorCode: ptr("BAD_REQUEST"),
				Message:   ptr("cached request body not found"),
			},
		}, nil
	}

	mergedJSON, err := jsonpatch.MergePatch(originalJSON, patchJSON)
	if err != nil {
		return server.PatchApiV1ProductsId400JSONResponse{
			ErrorResponseJSONResponse: server.ErrorResponseJSONResponse{
				ErrorCode: ptr("BAD_REQUEST"),
				Message:   ptr("invalid patch data"),
			},
		}, nil
	}

	var req model.UpdateProductRequest
	if err := json.Unmarshal(mergedJSON, &req); err != nil {
		return server.PatchApiV1ProductsId400JSONResponse{
			ErrorResponseJSONResponse: server.ErrorResponseJSONResponse{
				ErrorCode: ptr("BAD_REQUEST"),
				Message:   ptr(err.Error()),
			},
		}, nil
	}

	_, err = h.service.UpdateProduct(ctx, uint(request.Id), sellerID, req)
	if err != nil {
		errorCode, msg := mapError(err)
		var appErr apperror.AppError
		if errors.As(err, &appErr) && appErr.StatusCode() == 404 {
			return server.PatchApiV1ProductsId404JSONResponse{
				ErrorCode: errorCode,
				Message:   msg,
			}, nil
		}
		return server.PatchApiV1ProductsId500JSONResponse{
			ErrorCode: errorCode,
			Message:   msg,
		}, nil
	}

	return server.PatchApiV1ProductsId200Response{}, nil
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
