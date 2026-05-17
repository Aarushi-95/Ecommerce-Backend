package handler

import (
	"context"
	"errors"

	"github.com/ecommerce/backend/internal/cart/mapper"
	"github.com/ecommerce/backend/internal/cart/model"
	"github.com/ecommerce/backend/internal/cart/server"
	"github.com/ecommerce/backend/internal/cart/service"
	"github.com/ecommerce/backend/internal/common/apperror"
	"github.com/ecommerce/backend/internal/common/middleware"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type CartHandler struct {
	service service.CartService
	logger  *zap.Logger
}

func NewCartHandler(svc service.CartService, logger *zap.Logger) *CartHandler {
	return &CartHandler{service: svc, logger: logger}
}

// GetApiV1Cart retrieves the user's shopping cart.
func (h *CartHandler) GetApiV1Cart(ctx context.Context, request server.GetApiV1CartRequestObject) (server.GetApiV1CartResponseObject, error) {
	ginCtx, ok := ctx.(*gin.Context)
	if !ok {
		return server.GetApiV1Cart500JSONResponse{
			ErrorCode: ptr("INTERNAL_ERROR"),
			Message:   ptr("cannot obtain gin context"),
		}, nil
	}
	userID, ok := middleware.GetUserID(ginCtx)
	if !ok {
		return server.GetApiV1Cart401JSONResponse{
			ErrorResponseJSONResponse: server.ErrorResponseJSONResponse{
				ErrorCode: ptr("UNAUTHORIZED"),
				Message:   ptr("authentication required"),
			},
		}, nil
	}

	resp, err := h.service.GetCart(ctx, userID)
	if err != nil {
		errorCode, msg := mapError(err)
		return server.GetApiV1Cart500JSONResponse{
			ErrorCode: errorCode,
			Message:   msg,
		}, nil
	}

	return server.GetApiV1Cart200JSONResponse{
		CartResponseJSONResponse: server.CartResponseJSONResponse(mapper.ToCartResponse(resp)),
	}, nil
}

// PostApiV1CartItems adds an item to the shopping cart.
func (h *CartHandler) PostApiV1CartItems(ctx context.Context, request server.PostApiV1CartItemsRequestObject) (server.PostApiV1CartItemsResponseObject, error) {
	ginCtx, ok := ctx.(*gin.Context)
	if !ok {
		return server.PostApiV1CartItems500JSONResponse{
			ErrorCode: ptr("INTERNAL_ERROR"),
			Message:   ptr("cannot obtain gin context"),
		}, nil
	}
	userID, ok := middleware.GetUserID(ginCtx)
	if !ok {
		return server.PostApiV1CartItems401JSONResponse{
			ErrorCode: ptr("UNAUTHORIZED"),
			Message:   ptr("authentication required"),
		}, nil
	}

	if request.Body == nil {
		return server.PostApiV1CartItems400JSONResponse{
			ErrorResponseJSONResponse: server.ErrorResponseJSONResponse{
				ErrorCode: ptr("BAD_REQUEST"),
				Message:   ptr("request body is required"),
			},
		}, nil
	}

	svcReq := model.AddToCartRequest{
		ProductID: uint(request.Body.ProductId),
		Quantity:  request.Body.Quantity,
	}

	resp, err := h.service.AddItem(ctx, userID, svcReq)
	if err != nil {
		errorCode, msg := mapError(err)
		var appErr apperror.AppError
		if errors.As(err, &appErr) {
			if appErr.StatusCode() == 400 {
				return server.PostApiV1CartItems400JSONResponse{
					ErrorResponseJSONResponse: server.ErrorResponseJSONResponse{
						ErrorCode: errorCode,
						Message:   msg,
					},
				}, nil
			}
			if appErr.StatusCode() == 404 {
				return server.PostApiV1CartItems404JSONResponse{
					ErrorCode: errorCode,
					Message:   msg,
				}, nil
			}
		}
		return server.PostApiV1CartItems500JSONResponse{
			ErrorCode: errorCode,
			Message:   msg,
		}, nil
	}

	return server.PostApiV1CartItems200JSONResponse{
		CartResponseJSONResponse: server.CartResponseJSONResponse(mapper.ToCartResponse(resp)),
	}, nil
}

// PatchApiV1CartItemsProductId updates the quantity of an item in the cart.
func (h *CartHandler) PatchApiV1CartItemsProductId(ctx context.Context, request server.PatchApiV1CartItemsProductIdRequestObject) (server.PatchApiV1CartItemsProductIdResponseObject, error) {
	ginCtx, ok := ctx.(*gin.Context)
	if !ok {
		return server.PatchApiV1CartItemsProductId500JSONResponse{
			ErrorCode: ptr("INTERNAL_ERROR"),
			Message:   ptr("cannot obtain gin context"),
		}, nil
	}
	userID, ok := middleware.GetUserID(ginCtx)
	if !ok {
		return server.PatchApiV1CartItemsProductId401JSONResponse{
			ErrorCode: ptr("UNAUTHORIZED"),
			Message:   ptr("authentication required"),
		}, nil
	}

	if request.Body == nil {
		return server.PatchApiV1CartItemsProductId400JSONResponse{
			ErrorResponseJSONResponse: server.ErrorResponseJSONResponse{
				ErrorCode: ptr("BAD_REQUEST"),
				Message:   ptr("request body is required"),
			},
		}, nil
	}

	svcReq := model.UpdateCartItemRequest{
		Quantity: request.Body.Quantity,
	}

	resp, err := h.service.UpdateItem(ctx, userID, uint(request.ProductId), svcReq)
	if err != nil {
		errorCode, msg := mapError(err)
		var appErr apperror.AppError
		if errors.As(err, &appErr) {
			if appErr.StatusCode() == 400 {
				return server.PatchApiV1CartItemsProductId400JSONResponse{
					ErrorResponseJSONResponse: server.ErrorResponseJSONResponse{
						ErrorCode: errorCode,
						Message:   msg,
					},
				}, nil
			}
			if appErr.StatusCode() == 404 {
				return server.PatchApiV1CartItemsProductId404JSONResponse{
					ErrorCode: errorCode,
					Message:   msg,
				}, nil
			}
		}
		return server.PatchApiV1CartItemsProductId500JSONResponse{
			ErrorCode: errorCode,
			Message:   msg,
		}, nil
	}

	return server.PatchApiV1CartItemsProductId200JSONResponse{
		CartResponseJSONResponse: server.CartResponseJSONResponse(mapper.ToCartResponse(resp)),
	}, nil
}

// DeleteApiV1CartItemsProductId removes an item from the cart.
func (h *CartHandler) DeleteApiV1CartItemsProductId(ctx context.Context, request server.DeleteApiV1CartItemsProductIdRequestObject) (server.DeleteApiV1CartItemsProductIdResponseObject, error) {
	ginCtx, ok := ctx.(*gin.Context)
	if !ok {
		return server.DeleteApiV1CartItemsProductId500JSONResponse{
			ErrorCode: ptr("INTERNAL_ERROR"),
			Message:   ptr("cannot obtain gin context"),
		}, nil
	}
	userID, ok := middleware.GetUserID(ginCtx)
	if !ok {
		return server.DeleteApiV1CartItemsProductId401JSONResponse{
			ErrorResponseJSONResponse: server.ErrorResponseJSONResponse{
				ErrorCode: ptr("UNAUTHORIZED"),
				Message:   ptr("authentication required"),
			},
		}, nil
	}

	resp, err := h.service.RemoveItem(ctx, userID, uint(request.ProductId))
	if err != nil {
		errorCode, msg := mapError(err)
		var appErr apperror.AppError
		if errors.As(err, &appErr) {
			if appErr.StatusCode() == 404 {
				return server.DeleteApiV1CartItemsProductId404JSONResponse{
					ErrorCode: errorCode,
					Message:   msg,
				}, nil
			}
		}
		return server.DeleteApiV1CartItemsProductId500JSONResponse{
			ErrorCode: errorCode,
			Message:   msg,
		}, nil
	}

	return server.DeleteApiV1CartItemsProductId200JSONResponse{
		CartResponseJSONResponse: server.CartResponseJSONResponse(mapper.ToCartResponse(resp)),
	}, nil
}

// DeleteApiV1Cart clears the entire shopping cart.
func (h *CartHandler) DeleteApiV1Cart(ctx context.Context, request server.DeleteApiV1CartRequestObject) (server.DeleteApiV1CartResponseObject, error) {
	ginCtx, ok := ctx.(*gin.Context)
	if !ok {
		return server.DeleteApiV1Cart500JSONResponse{
			ErrorCode: ptr("INTERNAL_ERROR"),
			Message:   ptr("cannot obtain gin context"),
		}, nil
	}
	userID, ok := middleware.GetUserID(ginCtx)
	if !ok {
		return server.DeleteApiV1Cart401JSONResponse{
			ErrorResponseJSONResponse: server.ErrorResponseJSONResponse{
				ErrorCode: ptr("UNAUTHORIZED"),
				Message:   ptr("authentication required"),
			},
		}, nil
	}

	err := h.service.ClearCart(ctx, userID)
	if err != nil {
		errorCode, msg := mapError(err)
		return server.DeleteApiV1Cart500JSONResponse{
			ErrorCode: errorCode,
			Message:   msg,
		}, nil
	}

	return server.DeleteApiV1Cart200Response{}, nil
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
