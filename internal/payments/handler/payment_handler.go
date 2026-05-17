package handler

import (
	"context"
	"errors"

	"github.com/ecommerce/backend/internal/common/apperror"
	"github.com/ecommerce/backend/internal/common/middleware"
	"github.com/ecommerce/backend/internal/payments/mapper"
	"github.com/ecommerce/backend/internal/payments/model"
	"github.com/ecommerce/backend/internal/payments/server"
	"github.com/ecommerce/backend/internal/payments/service"
	"github.com/gin-gonic/gin"
)

type PaymentHandler struct {
	service service.PaymentService
}

func NewPaymentHandler(svc service.PaymentService) *PaymentHandler {
	return &PaymentHandler{service: svc}
}

// Initiate Payment
// (POST /api/v1/payments/initiate)
func (h *PaymentHandler) PostApiV1PaymentsInitiate(ctx context.Context, request server.PostApiV1PaymentsInitiateRequestObject) (server.PostApiV1PaymentsInitiateResponseObject, error) {
	ginCtx, ok := ctx.(*gin.Context)
	if !ok {
		return server.PostApiV1PaymentsInitiate500JSONResponse{
			ErrorCode: ptr("INTERNAL_ERROR"),
			Message:   ptr("cannot obtain gin context"),
		}, nil
	}

	userID, ok := middleware.GetUserID(ginCtx)
	if !ok {
		return server.PostApiV1PaymentsInitiate401JSONResponse{
			ErrorCode: ptr("UNAUTHORIZED"),
			Message:   ptr("unauthorized"),
		}, nil
	}

	role, _ := middleware.GetUserRole(ginCtx)
	if role != "CUSTOMER" {
		return server.PostApiV1PaymentsInitiate403JSONResponse{
			ErrorCode: ptr("FORBIDDEN"),
			Message:   ptr("insufficient permissions"),
		}, nil
	}

	if request.Body == nil {
		return server.PostApiV1PaymentsInitiate400JSONResponse{
			ErrorResponseJSONResponse: server.ErrorResponseJSONResponse{
				ErrorCode: ptr("BAD_REQUEST"),
				Message:   ptr("request body is required"),
			},
		}, nil
	}

	var currency string
	if request.Body.Currency != nil {
		currency = *request.Body.Currency
	}
	var method string
	if request.Body.Method != nil {
		method = *request.Body.Method
	}

	req := model.InitiatePaymentRequest{
		OrderID:  uint(request.Body.OrderId),
		Provider: string(request.Body.Provider),
		Method:   method,
		Currency: currency,
	}

	resp, err := h.service.InitiatePayment(ctx, userID, req)
	if err != nil {
		errorCode, msg := mapError(err)
		var appErr apperror.AppError
		if errors.As(err, &appErr) && appErr.StatusCode() == 404 {
			return server.PostApiV1PaymentsInitiate404JSONResponse{
				ErrorCode: errorCode,
				Message:   msg,
			}, nil
		}
		if errors.As(err, &appErr) && appErr.StatusCode() == 409 {
			return server.PostApiV1PaymentsInitiate409JSONResponse{
				ErrorCode: errorCode,
				Message:   msg,
			}, nil
		}
		return server.PostApiV1PaymentsInitiate500JSONResponse{
			ErrorCode: errorCode,
			Message:   msg,
		}, nil
	}

	res := mapper.ToServerPaymentResponse(*resp)
	return server.PostApiV1PaymentsInitiate201JSONResponse{
		PaymentResponseJSONResponse: server.PaymentResponseJSONResponse(res),
	}, nil
}

// Confirm Payment
// (POST /api/v1/payments/confirm)
func (h *PaymentHandler) PostApiV1PaymentsConfirm(ctx context.Context, request server.PostApiV1PaymentsConfirmRequestObject) (server.PostApiV1PaymentsConfirmResponseObject, error) {
	ginCtx, ok := ctx.(*gin.Context)
	if !ok {
		return server.PostApiV1PaymentsConfirm500JSONResponse{
			ErrorCode: ptr("INTERNAL_ERROR"),
			Message:   ptr("cannot obtain gin context"),
		}, nil
	}

	_, ok = middleware.GetUserID(ginCtx)
	if !ok {
		return server.PostApiV1PaymentsConfirm401JSONResponse{
			ErrorCode: ptr("UNAUTHORIZED"),
			Message:   ptr("unauthorized"),
		}, nil
	}

	role, _ := middleware.GetUserRole(ginCtx)
	if role != "ADMIN" && role != "CUSTOMER" {
		return server.PostApiV1PaymentsConfirm403JSONResponse{
			ErrorCode: ptr("FORBIDDEN"),
			Message:   ptr("insufficient permissions"),
		}, nil
	}

	if request.Body == nil {
		return server.PostApiV1PaymentsConfirm400JSONResponse{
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

	req := model.ConfirmPaymentRequest{
		ProviderRef: request.Body.ProviderRef,
		Status:      string(request.Body.Status),
		Reason:      reason,
	}

	resp, err := h.service.ConfirmPayment(ctx, req)
	if err != nil {
		errorCode, msg := mapError(err)
		var appErr apperror.AppError
		if errors.As(err, &appErr) && appErr.StatusCode() == 404 {
			return server.PostApiV1PaymentsConfirm404JSONResponse{
				ErrorCode: errorCode,
				Message:   msg,
			}, nil
		}
		return server.PostApiV1PaymentsConfirm500JSONResponse{
			ErrorCode: errorCode,
			Message:   msg,
		}, nil
	}

	res := mapper.ToServerPaymentResponse(*resp)
	return server.PostApiV1PaymentsConfirm200JSONResponse{
		PaymentResponseJSONResponse: server.PaymentResponseJSONResponse(res),
	}, nil
}

// Get Payment by ID
// (GET /api/v1/payments/{id})
func (h *PaymentHandler) GetApiV1PaymentsId(ctx context.Context, request server.GetApiV1PaymentsIdRequestObject) (server.GetApiV1PaymentsIdResponseObject, error) {
	ginCtx, ok := ctx.(*gin.Context)
	if !ok {
		return server.GetApiV1PaymentsId500JSONResponse{
			ErrorCode: ptr("INTERNAL_ERROR"),
			Message:   ptr("cannot obtain gin context"),
		}, nil
	}

	userID, ok := middleware.GetUserID(ginCtx)
	if !ok {
		return server.GetApiV1PaymentsId401JSONResponse{
			ErrorResponseJSONResponse: server.ErrorResponseJSONResponse{
				ErrorCode: ptr("UNAUTHORIZED"),
				Message:   ptr("unauthorized"),
			},
		}, nil
	}

	role, _ := middleware.GetUserRole(ginCtx)
	if role != "ADMIN" && role != "CUSTOMER" {
		return server.GetApiV1PaymentsId403JSONResponse{
			ErrorCode: ptr("FORBIDDEN"),
			Message:   ptr("insufficient permissions"),
		}, nil
	}

	resp, err := h.service.GetPaymentByID(ctx, uint(request.Id), userID, role)
	if err != nil {
		errorCode, msg := mapError(err)
		var appErr apperror.AppError
		if errors.As(err, &appErr) && appErr.StatusCode() == 404 {
			return server.GetApiV1PaymentsId404JSONResponse{
				ErrorCode: errorCode,
				Message:   msg,
			}, nil
		}
		return server.GetApiV1PaymentsId500JSONResponse{
			ErrorCode: errorCode,
			Message:   msg,
		}, nil
	}

	res := mapper.ToServerPaymentResponse(*resp)
	return server.GetApiV1PaymentsId200JSONResponse{
		PaymentResponseJSONResponse: server.PaymentResponseJSONResponse(res),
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
