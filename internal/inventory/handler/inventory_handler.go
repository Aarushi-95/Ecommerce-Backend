package handler

import (
	"context"
	"errors"

	"github.com/ecommerce/backend/internal/common/apperror"
	"github.com/ecommerce/backend/internal/common/filters"
	"github.com/ecommerce/backend/internal/common/middleware"
	"github.com/ecommerce/backend/internal/common/pagination"
	"github.com/ecommerce/backend/internal/inventory/mapper"
	"github.com/ecommerce/backend/internal/inventory/model"
	"github.com/ecommerce/backend/internal/inventory/server"
	"github.com/ecommerce/backend/internal/inventory/service"
	"github.com/gin-gonic/gin"
)

type InventoryHandler struct {
	service service.InventoryService
}

func NewInventoryHandler(svc service.InventoryService) *InventoryHandler {
	return &InventoryHandler{service: svc}
}

// GetApiV1Inventory list inventory.
func (h *InventoryHandler) GetApiV1Inventory(ctx context.Context, request server.GetApiV1InventoryRequestObject) (server.GetApiV1InventoryResponseObject, error) {
	ginCtx, ok := ctx.(*gin.Context)
	if !ok {
		return server.GetApiV1Inventory500JSONResponse{
			ErrorCode: ptr("INTERNAL_ERROR"),
			Message:   ptr("cannot obtain gin context"),
		}, nil
	}

	role, _ := middleware.GetUserRole(ginCtx)
	if role != "ADMIN" && role != "SELLER" {
		return server.GetApiV1Inventory403JSONResponse{
			ErrorCode: ptr("FORBIDDEN"),
			Message:   ptr("insufficient permissions"),
		}, nil
	}

	var query model.ListInventoryQuery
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
		if f.Field == "product_id" && f.Type == "is" {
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
				query.ProductID = &pid
			}
		}
	}

	invs, pageInfo, err := h.service.ListInventory(ctx, query)
	if err != nil {
		errorCode, msg := mapError(err)
		return server.GetApiV1Inventory400JSONResponse{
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

	return server.GetApiV1Inventory200JSONResponse{
		InventoryListResponseJSONResponse: server.InventoryListResponseJSONResponse{
			Data: mapper.ToServerInventoryResponses(invs),
			PaginationInfo: &server.PaginationInfo{
				PageSize:         &pageSize,
				PageTokens:       &pageTokens,
				TotalCountApprox: ptr(int(pageInfo.TotalCountApprox)),
			},
		},
	}, nil
}

// GetApiV1InventoryProductProductId get inventory by product ID.
func (h *InventoryHandler) GetApiV1InventoryProductProductId(ctx context.Context, request server.GetApiV1InventoryProductProductIdRequestObject) (server.GetApiV1InventoryProductProductIdResponseObject, error) {
	ginCtx, ok := ctx.(*gin.Context)
	if !ok {
		return server.GetApiV1InventoryProductProductId500JSONResponse{
			ErrorCode: ptr("INTERNAL_ERROR"),
			Message:   ptr("cannot obtain gin context"),
		}, nil
	}

	role, _ := middleware.GetUserRole(ginCtx)
	if role != "ADMIN" && role != "SELLER" {
		return server.GetApiV1InventoryProductProductId403JSONResponse{
			ErrorCode: ptr("FORBIDDEN"),
			Message:   ptr("insufficient permissions"),
		}, nil
	}

	inv, err := h.service.GetByProductID(ctx, uint(request.ProductId))
	if err != nil {
		errorCode, msg := mapError(err)
		var appErr apperror.AppError
		if errors.As(err, &appErr) && appErr.StatusCode() == 404 {
			return server.GetApiV1InventoryProductProductId404JSONResponse{
				ErrorCode: errorCode,
				Message:   msg,
			}, nil
		}
		return server.GetApiV1InventoryProductProductId500JSONResponse{
			ErrorCode: errorCode,
			Message:   msg,
		}, nil
	}

	res := mapper.ToServerInventoryResponse(*inv)
	return server.GetApiV1InventoryProductProductId200JSONResponse{
		InventoryResponseJSONResponse: server.InventoryResponseJSONResponse(res),
	}, nil
}

// PostApiV1InventoryProductProductIdAdjust adjusts inventory stock level.
func (h *InventoryHandler) PostApiV1InventoryProductProductIdAdjust(ctx context.Context, request server.PostApiV1InventoryProductProductIdAdjustRequestObject) (server.PostApiV1InventoryProductProductIdAdjustResponseObject, error) {
	ginCtx, ok := ctx.(*gin.Context)
	if !ok {
		return server.PostApiV1InventoryProductProductIdAdjust500JSONResponse{
			ErrorCode: ptr("INTERNAL_ERROR"),
			Message:   ptr("cannot obtain gin context"),
		}, nil
	}

	role, _ := middleware.GetUserRole(ginCtx)
	if role != "ADMIN" && role != "SELLER" {
		return server.PostApiV1InventoryProductProductIdAdjust403JSONResponse{
			ErrorCode: ptr("FORBIDDEN"),
			Message:   ptr("insufficient permissions"),
		}, nil
	}

	if request.Body == nil {
		return server.PostApiV1InventoryProductProductIdAdjust400JSONResponse{
			ErrorResponseJSONResponse: server.ErrorResponseJSONResponse{
				ErrorCode: ptr("BAD_REQUEST"),
				Message:   ptr("request body is required"),
			},
		}, nil
	}

	var ref string
	if request.Body.Reference != nil {
		ref = *request.Body.Reference
	}

	req := model.AdjustStockRequest{
		Change:    request.Body.Change,
		Reason:    request.Body.Reason,
		Reference: ref,
	}

	inv, err := h.service.AdjustStock(ctx, uint(request.ProductId), req)
	if err != nil {
		errorCode, msg := mapError(err)
		var appErr apperror.AppError
		if errors.As(err, &appErr) && appErr.StatusCode() == 404 {
			return server.PostApiV1InventoryProductProductIdAdjust404JSONResponse{
				ErrorCode: errorCode,
				Message:   msg,
			}, nil
		}
		return server.PostApiV1InventoryProductProductIdAdjust500JSONResponse{
			ErrorCode: errorCode,
			Message:   msg,
		}, nil
	}

	res := mapper.ToServerInventoryResponse(*inv)
	return server.PostApiV1InventoryProductProductIdAdjust200JSONResponse{
		InventoryResponseJSONResponse: server.InventoryResponseJSONResponse(res),
	}, nil
}

// PostApiV1InventoryReserve reserves stock.
func (h *InventoryHandler) PostApiV1InventoryReserve(ctx context.Context, request server.PostApiV1InventoryReserveRequestObject) (server.PostApiV1InventoryReserveResponseObject, error) {
	ginCtx, ok := ctx.(*gin.Context)
	if !ok {
		return server.PostApiV1InventoryReserve500JSONResponse{
			ErrorCode: ptr("INTERNAL_ERROR"),
			Message:   ptr("cannot obtain gin context"),
		}, nil
	}

	role, _ := middleware.GetUserRole(ginCtx)
	if role != "ADMIN" && role != "CUSTOMER" {
		return server.PostApiV1InventoryReserve403JSONResponse{
			ErrorCode: ptr("FORBIDDEN"),
			Message:   ptr("insufficient permissions"),
		}, nil
	}

	if request.Body == nil {
		return server.PostApiV1InventoryReserve400JSONResponse{
			ErrorResponseJSONResponse: server.ErrorResponseJSONResponse{
				ErrorCode: ptr("BAD_REQUEST"),
				Message:   ptr("request body is required"),
			},
		}, nil
	}

	var ref string
	if request.Body.Reference != nil {
		ref = *request.Body.Reference
	}

	req := model.ReserveStockRequest{
		ProductID: uint(request.Body.ProductId),
		Quantity:  request.Body.Quantity,
		Reference: ref,
	}

	if err := h.service.ReserveStock(ctx, req); err != nil {
		errorCode, msg := mapError(err)
		return server.PostApiV1InventoryReserve400JSONResponse{
			ErrorResponseJSONResponse: server.ErrorResponseJSONResponse{
				ErrorCode: errorCode,
				Message:   msg,
			},
		}, nil
	}

	return server.PostApiV1InventoryReserve200JSONResponse{}, nil
}

// PostApiV1InventorySet sets stock level.
func (h *InventoryHandler) PostApiV1InventorySet(ctx context.Context, request server.PostApiV1InventorySetRequestObject) (server.PostApiV1InventorySetResponseObject, error) {
	ginCtx, ok := ctx.(*gin.Context)
	if !ok {
		return server.PostApiV1InventorySet500JSONResponse{
			ErrorCode: ptr("INTERNAL_ERROR"),
			Message:   ptr("cannot obtain gin context"),
		}, nil
	}

	role, _ := middleware.GetUserRole(ginCtx)
	if role != "ADMIN" && role != "SELLER" {
		return server.PostApiV1InventorySet403JSONResponse{
			ErrorCode: ptr("FORBIDDEN"),
			Message:   ptr("insufficient permissions"),
		}, nil
	}

	if request.Body == nil {
		return server.PostApiV1InventorySet400JSONResponse{
			ErrorResponseJSONResponse: server.ErrorResponseJSONResponse{
				ErrorCode: ptr("BAD_REQUEST"),
				Message:   ptr("request body is required"),
			},
		}, nil
	}

	var rp int
	if request.Body.ReorderPoint != nil {
		rp = *request.Body.ReorderPoint
	}
	var rq int
	if request.Body.ReorderQuantity != nil {
		rq = *request.Body.ReorderQuantity
	}

	req := model.SetStockRequest{
		ProductID:       uint(request.Body.ProductId),
		QuantityOnHand:  request.Body.QuantityOnHand,
		ReorderPoint:    rp,
		ReorderQuantity: rq,
	}

	inv, err := h.service.SetStock(ctx, req)
	if err != nil {
		errorCode, msg := mapError(err)
		var appErr apperror.AppError
		if errors.As(err, &appErr) && appErr.StatusCode() == 404 {
			return server.PostApiV1InventorySet404JSONResponse{
				ErrorCode: errorCode,
				Message:   msg,
			}, nil
		}
		return server.PostApiV1InventorySet500JSONResponse{
			ErrorCode: errorCode,
			Message:   msg,
		}, nil
	}

	res := mapper.ToServerInventoryResponse(*inv)
	return server.PostApiV1InventorySet200JSONResponse{
		InventoryResponseJSONResponse: server.InventoryResponseJSONResponse(res),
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
