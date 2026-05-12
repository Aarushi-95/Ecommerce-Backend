package handler

import (
	"strconv"

	"github.com/ecommerce/backend/internal/common/middleware"
	"github.com/ecommerce/backend/internal/common/response"
	"github.com/ecommerce/backend/internal/payments/model"
	"github.com/ecommerce/backend/internal/payments/service"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type PaymentHandler struct {
	service service.PaymentService
	logger  *zap.Logger
}

func NewPaymentHandler(svc service.PaymentService, logger *zap.Logger) *PaymentHandler {
	return &PaymentHandler{service: svc, logger: logger}
}

func (h *PaymentHandler) RegisterRoutes(rg *gin.RouterGroup) {
	payments := rg.Group("/payments", middleware.AuthRequired())
	{
		// CUSTOMER only — initiates payments
		payments.POST("/initiate", middleware.RoleRequired("CUSTOMER"), h.InitiatePayment)
		// ADMIN or CUSTOMER — confirming and viewing payments
		payments.POST("/confirm", middleware.RoleRequired("ADMIN", "CUSTOMER"), h.ConfirmPayment)
		payments.GET("/:id", middleware.RoleRequired("ADMIN", "CUSTOMER"), h.GetPayment)
	}
}

func (h *PaymentHandler) InitiatePayment(c *gin.Context) {
	userID, _ := middleware.GetUserID(c)
	var req model.InitiatePaymentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	resp, err := h.service.InitiatePayment(c.Request.Context(), userID, req)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Created(c, resp)
}

func (h *PaymentHandler) ConfirmPayment(c *gin.Context) {
	var req model.ConfirmPaymentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	resp, err := h.service.ConfirmPayment(c.Request.Context(), req)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, resp)
}

func (h *PaymentHandler) GetPayment(c *gin.Context) {
	id, err := parseUint(c, "id")
	if err != nil {
		response.BadRequest(c, "invalid payment id")
		return
	}
	userID, _ := middleware.GetUserID(c)
	role, _ := middleware.GetUserRole(c)

	resp, err := h.service.GetPaymentByID(c.Request.Context(), id, userID, role)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, resp)
}

func parseUint(c *gin.Context, name string) (uint, error) {
	n, err := strconv.ParseUint(c.Param(name), 10, 64)
	return uint(n), err
}
