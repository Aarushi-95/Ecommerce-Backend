package handler

import (
	"strconv"

	"github.com/ecommerce/backend/internal/cart/model"
	"github.com/ecommerce/backend/internal/cart/service"
	"github.com/ecommerce/backend/internal/common/middleware"
	"github.com/ecommerce/backend/internal/common/response"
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

func (h *CartHandler) RegisterRoutes(rg *gin.RouterGroup) {
	cart := rg.Group("/cart", middleware.AuthRequired(), middleware.RoleRequired("CUSTOMER"))
	{
		cart.GET("", h.GetCart)
		cart.POST("/items", h.AddItem)
		cart.PUT("/items/:productId", h.UpdateItem)
		cart.DELETE("/items/:productId", h.RemoveItem)
		cart.DELETE("", h.ClearCart)
	}
}

func (h *CartHandler) GetCart(c *gin.Context) {
	userID, _ := middleware.GetUserID(c)
	resp, err := h.service.GetCart(c.Request.Context(), userID)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, resp)
}

func (h *CartHandler) AddItem(c *gin.Context) {
	userID, _ := middleware.GetUserID(c)
	var req model.AddToCartRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	resp, err := h.service.AddItem(c.Request.Context(), userID, req)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, resp)
}

func (h *CartHandler) UpdateItem(c *gin.Context) {
	userID, _ := middleware.GetUserID(c)
	productID, err := parseUint(c, "productId")
	if err != nil {
		response.BadRequest(c, "invalid product id")
		return
	}
	var req model.UpdateCartItemRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	resp, err := h.service.UpdateItem(c.Request.Context(), userID, productID, req)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, resp)
}

func (h *CartHandler) RemoveItem(c *gin.Context) {
	userID, _ := middleware.GetUserID(c)
	productID, err := parseUint(c, "productId")
	if err != nil {
		response.BadRequest(c, "invalid product id")
		return
	}
	resp, err := h.service.RemoveItem(c.Request.Context(), userID, productID)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, resp)
}

func (h *CartHandler) ClearCart(c *gin.Context) {
	userID, _ := middleware.GetUserID(c)
	if err := h.service.ClearCart(c.Request.Context(), userID); err != nil {
		response.Error(c, err)
		return
	}
	response.NoContent(c)
}

func parseUint(c *gin.Context, name string) (uint, error) {
	n, err := strconv.ParseUint(c.Param(name), 10, 64)
	return uint(n), err
}
