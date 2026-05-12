package handler

import (
	"strconv"

	"github.com/ecommerce/backend/internal/common/middleware"
	"github.com/ecommerce/backend/internal/common/pagination"
	"github.com/ecommerce/backend/internal/common/response"
	"github.com/ecommerce/backend/internal/orders/model"
	"github.com/ecommerce/backend/internal/orders/service"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type OrderHandler struct {
	service service.OrderService
	logger  *zap.Logger
}

func NewOrderHandler(svc service.OrderService, logger *zap.Logger) *OrderHandler {
	return &OrderHandler{service: svc, logger: logger}
}

func (h *OrderHandler) RegisterRoutes(rg *gin.RouterGroup) {
	orders := rg.Group("/orders", middleware.AuthRequired())
	{
		// CUSTOMER only — places orders
		orders.POST("", middleware.RoleRequired("CUSTOMER"), h.CreateOrder)
		// All authenticated roles — scoping applied in service layer
		orders.GET("", h.ListOrders)
		orders.GET("/:id", h.GetOrder)
		orders.POST("/:id/cancel", h.CancelOrder)
		orders.GET("/:id/history", h.GetStatusHistory)
		// ADMIN only — state machine transitions
		orders.PUT("/:id/status", middleware.RoleRequired("ADMIN"), h.TransitionStatus)
	}
}

func (h *OrderHandler) CreateOrder(c *gin.Context) {
	userID, _ := middleware.GetUserID(c)
	var req model.CreateOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	order, err := h.service.CreateOrder(c.Request.Context(), userID, req)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Created(c, order)
}

func (h *OrderHandler) ListOrders(c *gin.Context) {
	var query model.ListOrdersQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	callerID, _ := middleware.GetUserID(c)
	role, _ := middleware.GetUserRole(c)

	orders, pageInfo, err := h.service.ListOrders(c.Request.Context(), query, callerID, role)
	if err != nil {
		response.Error(c, err)
		return
	}
	pageSize := pagination.DefaultPageSize
	if query.PageSize != nil {
		pageSize = *query.PageSize
	}
	response.OKWithMeta(c, orders, map[string]interface{}{
		"page_size": pageSize, "page_tokens": pagination.ToPageTokens(pageInfo.Pages),
		"total_count_approx": pageInfo.TotalCountApprox,
	})
}

func (h *OrderHandler) GetOrder(c *gin.Context) {
	id, err := parseUint(c, "id")
	if err != nil {
		response.BadRequest(c, "invalid order id")
		return
	}
	userID, _ := middleware.GetUserID(c)
	role, _ := middleware.GetUserRole(c)

	order, err := h.service.GetOrderByID(c.Request.Context(), id, userID, role)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, order)
}

func (h *OrderHandler) TransitionStatus(c *gin.Context) {
	id, err := parseUint(c, "id")
	if err != nil {
		response.BadRequest(c, "invalid order id")
		return
	}
	var req model.UpdateOrderStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	changedBy, _ := middleware.GetUserID(c)
	order, err := h.service.TransitionStatus(c.Request.Context(), id, req, changedBy)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, order)
}

func (h *OrderHandler) CancelOrder(c *gin.Context) {
	id, err := parseUint(c, "id")
	if err != nil {
		response.BadRequest(c, "invalid order id")
		return
	}
	userID, _ := middleware.GetUserID(c)
	var body struct {
		Reason string `json:"reason"`
	}
	_ = c.ShouldBindJSON(&body)

	order, err := h.service.CancelOrder(c.Request.Context(), id, userID, body.Reason)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, order)
}

func (h *OrderHandler) GetStatusHistory(c *gin.Context) {
	id, err := parseUint(c, "id")
	if err != nil {
		response.BadRequest(c, "invalid order id")
		return
	}
	history, err := h.service.GetStatusHistory(c.Request.Context(), id)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, history)
}

func parseUint(c *gin.Context, name string) (uint, error) {
	n, err := strconv.ParseUint(c.Param(name), 10, 64)
	return uint(n), err
}
