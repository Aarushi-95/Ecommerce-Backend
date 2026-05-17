package handler

import (
	"context"
	"errors"

	"github.com/ecommerce/backend/internal/common/apperror"
	"github.com/ecommerce/backend/internal/common/filters"
	"github.com/ecommerce/backend/internal/common/middleware"
	"github.com/ecommerce/backend/internal/common/pagination"
	"github.com/ecommerce/backend/internal/orders/mapper"
	"github.com/ecommerce/backend/internal/orders/model"
	"github.com/ecommerce/backend/internal/orders/server"
	"github.com/ecommerce/backend/internal/orders/service"
	"github.com/gin-gonic/gin"
)

type OrderHandler struct {
	service service.OrderService
}

func NewOrderHandler(svc service.OrderService) *OrderHandler {
	return &OrderHandler{service: svc}
}

// GetApiV1Orders lists all orders matching the query.
func (h *OrderHandler) GetApiV1Orders(ctx context.Context, request server.GetApiV1OrdersRequestObject) (server.GetApiV1OrdersResponseObject, error) {
	ginCtx, ok := ctx.(*gin.Context)
	if !ok {
		return server.GetApiV1Orders500JSONResponse{
			ErrorCode: ptr("INTERNAL_ERROR"),
			Message:   ptr("cannot obtain gin context"),
		}, nil
	}

	callerID, _ := middleware.GetUserID(ginCtx)
	role, _ := middleware.GetUserRole(ginCtx)

	var listQuery model.ListOrdersQuery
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
		if f.Field == "user_id" && f.Type == "is" {
			var uid uint
			hasUid := false
			if slice, ok := f.Value.([]interface{}); ok && len(slice) > 0 {
				if floatVal, ok := slice[0].(float64); ok {
					uid = uint(floatVal)
					hasUid = true
				} else if intVal, ok := slice[0].(int64); ok {
					uid = uint(intVal)
					hasUid = true
				} else if intVal, ok := slice[0].(int); ok {
					uid = uint(intVal)
					hasUid = true
				}
			} else {
				if floatVal, ok := f.Value.(float64); ok {
					uid = uint(floatVal)
					hasUid = true
				} else if intVal, ok := f.Value.(int64); ok {
					uid = uint(intVal)
					hasUid = true
				} else if intVal, ok := f.Value.(int); ok {
					uid = uint(intVal)
					hasUid = true
				}
			}
			if hasUid {
				listQuery.UserID = &uid
			}
		}
		if f.Field == "status" && f.Type == "is" {
			if slice, ok := f.Value.([]interface{}); ok && len(slice) > 0 {
				if strVal, ok := slice[0].(string); ok {
					listQuery.Status = &strVal
				}
			} else if strVal, ok := f.Value.(string); ok {
				listQuery.Status = &strVal
			}
		}
	}

	orders, pageInfo, err := h.service.ListOrders(ctx, listQuery, callerID, role)
	if err != nil {
		errorCode, msg := mapError(err)
		return server.GetApiV1Orders400JSONResponse{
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

	return server.GetApiV1Orders200JSONResponse{
		OrderListResponseJSONResponse: server.OrderListResponseJSONResponse{
			Data: mapper.ToServerOrderResponses(orders),
			PaginationInfo: &server.PaginationInfo{
				PageSize:         &pageSize,
				PageTokens:       &pageTokens,
				TotalCountApprox: ptr(int(pageInfo.TotalCountApprox)),
			},
		},
	}, nil
}

// PostApiV1Orders places a new order.
func (h *OrderHandler) PostApiV1Orders(ctx context.Context, request server.PostApiV1OrdersRequestObject) (server.PostApiV1OrdersResponseObject, error) {
	ginCtx, ok := ctx.(*gin.Context)
	if !ok {
		return server.PostApiV1Orders500JSONResponse{
			ErrorCode: ptr("INTERNAL_ERROR"),
			Message:   ptr("cannot obtain gin context"),
		}, nil
	}

	role, _ := middleware.GetUserRole(ginCtx)
	if role != "CUSTOMER" {
		return server.PostApiV1Orders403JSONResponse{
			ErrorCode: ptr("FORBIDDEN"),
			Message:   ptr("only CUSTOMER can place orders"),
		}, nil
	}

	userID, _ := middleware.GetUserID(ginCtx)

	if request.Body == nil {
		return server.PostApiV1Orders400JSONResponse{
			ErrorResponseJSONResponse: server.ErrorResponseJSONResponse{
				ErrorCode: ptr("BAD_REQUEST"),
				Message:   ptr("request body is required"),
			},
		}, nil
	}

	items := make([]model.CreateOrderItem, len(request.Body.Items))
	for i, item := range request.Body.Items {
		items[i] = model.CreateOrderItem{
			ProductID: uint(item.ProductId),
			Quantity:  item.Quantity,
		}
	}

	var currency string
	if request.Body.Currency != nil {
		currency = *request.Body.Currency
	}
	var notes string
	if request.Body.Notes != nil {
		notes = *request.Body.Notes
	}

	req := model.CreateOrderRequest{
		ShippingAddress: request.Body.ShippingAddress,
		Currency:        currency,
		Notes:           notes,
		Items:           items,
	}

	order, err := h.service.CreateOrder(ctx, userID, req)
	if err != nil {
		errorCode, msg := mapError(err)
		return server.PostApiV1Orders400JSONResponse{
			ErrorResponseJSONResponse: server.ErrorResponseJSONResponse{
				ErrorCode: errorCode,
				Message:   msg,
			},
		}, nil
	}

	return server.PostApiV1Orders201JSONResponse{
		Id: int64(order.ID),
	}, nil
}

// GetApiV1OrdersId retrieves order details by ID.
func (h *OrderHandler) GetApiV1OrdersId(ctx context.Context, request server.GetApiV1OrdersIdRequestObject) (server.GetApiV1OrdersIdResponseObject, error) {
	ginCtx, ok := ctx.(*gin.Context)
	if !ok {
		return server.GetApiV1OrdersId500JSONResponse{
			ErrorCode: ptr("INTERNAL_ERROR"),
			Message:   ptr("cannot obtain gin context"),
		}, nil
	}

	userID, _ := middleware.GetUserID(ginCtx)
	role, _ := middleware.GetUserRole(ginCtx)

	order, err := h.service.GetOrderByID(ctx, uint(request.Id), userID, role)
	if err != nil {
		errorCode, msg := mapError(err)
		var appErr apperror.AppError
		if errors.As(err, &appErr) && appErr.StatusCode() == 404 {
			return server.GetApiV1OrdersId404JSONResponse{
				ErrorCode: errorCode,
				Message:   msg,
			}, nil
		}
		return server.GetApiV1OrdersId500JSONResponse{
			ErrorCode: errorCode,
			Message:   msg,
		}, nil
	}

	res := mapper.ToServerOrderResponse(*order)
	return server.GetApiV1OrdersId200JSONResponse{
		OrderResponseJSONResponse: server.OrderResponseJSONResponse(res),
	}, nil
}

// PostApiV1OrdersIdCancel cancels an order.
func (h *OrderHandler) PostApiV1OrdersIdCancel(ctx context.Context, request server.PostApiV1OrdersIdCancelRequestObject) (server.PostApiV1OrdersIdCancelResponseObject, error) {
	ginCtx, ok := ctx.(*gin.Context)
	if !ok {
		return server.PostApiV1OrdersIdCancel500JSONResponse{
			ErrorCode: ptr("INTERNAL_ERROR"),
			Message:   ptr("cannot obtain gin context"),
		}, nil
	}

	userID, _ := middleware.GetUserID(ginCtx)

	var reason string
	if request.Body != nil && request.Body.Reason != nil {
		reason = *request.Body.Reason
	}

	_, err := h.service.CancelOrder(ctx, uint(request.Id), userID, reason)
	if err != nil {
		errorCode, msg := mapError(err)
		var appErr apperror.AppError
		if errors.As(err, &appErr) && appErr.StatusCode() == 404 {
			return server.PostApiV1OrdersIdCancel404JSONResponse{
				ErrorCode: errorCode,
				Message:   msg,
			}, nil
		}
		return server.PostApiV1OrdersIdCancel500JSONResponse{
			ErrorCode: errorCode,
			Message:   msg,
		}, nil
	}

	return server.PostApiV1OrdersIdCancel200Response{}, nil
}

// GetApiV1OrdersIdHistory retrieves the order status history.
func (h *OrderHandler) GetApiV1OrdersIdHistory(ctx context.Context, request server.GetApiV1OrdersIdHistoryRequestObject) (server.GetApiV1OrdersIdHistoryResponseObject, error) {
	history, err := h.service.GetStatusHistory(ctx, uint(request.Id))
	if err != nil {
		errorCode, msg := mapError(err)
		var appErr apperror.AppError
		if errors.As(err, &appErr) && appErr.StatusCode() == 404 {
			return server.GetApiV1OrdersIdHistory404JSONResponse{
				ErrorCode: errorCode,
				Message:   msg,
			}, nil
		}
		return server.GetApiV1OrdersIdHistory500JSONResponse{
			ErrorCode: errorCode,
			Message:   msg,
		}, nil
	}

	return server.GetApiV1OrdersIdHistory200JSONResponse{
		OrderStatusHistoryListResponseJSONResponse: server.OrderStatusHistoryListResponseJSONResponse{
			Data: mapper.ToServerOrderStatusHistoryResponses(history),
		},
	}, nil
}

// PatchApiV1OrdersIdStatus transition order status.
func (h *OrderHandler) PatchApiV1OrdersIdStatus(ctx context.Context, request server.PatchApiV1OrdersIdStatusRequestObject) (server.PatchApiV1OrdersIdStatusResponseObject, error) {
	ginCtx, ok := ctx.(*gin.Context)
	if !ok {
		return server.PatchApiV1OrdersIdStatus500JSONResponse{
			ErrorCode: ptr("INTERNAL_ERROR"),
			Message:   ptr("cannot obtain gin context"),
		}, nil
	}

	role, _ := middleware.GetUserRole(ginCtx)
	if role != "ADMIN" {
		return server.PatchApiV1OrdersIdStatus403JSONResponse{
			ErrorCode: ptr("FORBIDDEN"),
			Message:   ptr("only ADMIN can transition order status"),
		}, nil
	}

	changedBy, _ := middleware.GetUserID(ginCtx)

	if request.Body == nil {
		return server.PatchApiV1OrdersIdStatus400JSONResponse{
			ErrorResponseJSONResponse: server.ErrorResponseJSONResponse{
				ErrorCode: ptr("BAD_REQUEST"),
				Message:   ptr("request body is required"),
			},
		}, nil
	}

	var reason string
	if request.Body.Reason != nil {
		reason = *request.Body.Reason
	}

	req := model.UpdateOrderStatusRequest{
		Status: string(request.Body.Status),
		Reason: reason,
	}

	_, err := h.service.TransitionStatus(ctx, uint(request.Id), req, changedBy)
	if err != nil {
		errorCode, msg := mapError(err)
		var appErr apperror.AppError
		if errors.As(err, &appErr) && appErr.StatusCode() == 404 {
			return server.PatchApiV1OrdersIdStatus404JSONResponse{
				ErrorCode: errorCode,
				Message:   msg,
			}, nil
		}
		return server.PatchApiV1OrdersIdStatus500JSONResponse{
			ErrorCode: errorCode,
			Message:   msg,
		}, nil
	}

	return server.PatchApiV1OrdersIdStatus200Response{}, nil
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
