package handler

import (
	"strconv"

	"github.com/ecommerce/backend/internal/common/middleware"
	"github.com/ecommerce/backend/internal/common/pagination"
	"github.com/ecommerce/backend/internal/common/response"
	"github.com/ecommerce/backend/internal/inventory/model"
	"github.com/ecommerce/backend/internal/inventory/service"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type InventoryHandler struct {
	service service.InventoryService
	logger  *zap.Logger
}

func NewInventoryHandler(svc service.InventoryService, logger *zap.Logger) *InventoryHandler {
	return &InventoryHandler{service: svc, logger: logger}
}

func (h *InventoryHandler) RegisterRoutes(rg *gin.RouterGroup) {
	inv := rg.Group("/inventory", middleware.AuthRequired())
	{
		// ADMIN or SELLER only — stock management
		inv.GET("", middleware.RoleRequired("ADMIN", "SELLER"), h.ListInventory)
		inv.GET("/product/:productId", middleware.RoleRequired("ADMIN", "SELLER"), h.GetByProduct)
		inv.POST("/set", middleware.RoleRequired("ADMIN", "SELLER"), h.SetStock)
		inv.POST("/product/:productId/adjust", middleware.RoleRequired("ADMIN", "SELLER"), h.AdjustStock)

		// ADMIN or CUSTOMER — stock reservation for orders
		inv.POST("/reserve", middleware.RoleRequired("ADMIN", "CUSTOMER"), h.ReserveStock)
	}
}

func (h *InventoryHandler) ListInventory(c *gin.Context) {
	var query model.ListInventoryQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	invs, pageInfo, err := h.service.ListInventory(c.Request.Context(), query)
	if err != nil {
		response.Error(c, err)
		return
	}
	pageSize := pagination.DefaultPageSize
	if query.PageSize != nil {
		pageSize = *query.PageSize
	}
	response.OKWithMeta(c, invs, map[string]interface{}{
		"page_size": pageSize, "page_tokens": pagination.ToPageTokens(pageInfo.Pages),
		"total_count_approx": pageInfo.TotalCountApprox,
	})
}

func (h *InventoryHandler) GetByProduct(c *gin.Context) {
	productID, err := parseUint(c, "productId")
	if err != nil {
		response.BadRequest(c, "invalid product id")
		return
	}
	inv, err := h.service.GetByProductID(c.Request.Context(), productID)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, inv)
}

func (h *InventoryHandler) SetStock(c *gin.Context) {
	var req model.SetStockRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	inv, err := h.service.SetStock(c.Request.Context(), req)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, inv)
}

func (h *InventoryHandler) AdjustStock(c *gin.Context) {
	productID, err := parseUint(c, "productId")
	if err != nil {
		response.BadRequest(c, "invalid product id")
		return
	}
	var req model.AdjustStockRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	inv, err := h.service.AdjustStock(c.Request.Context(), productID, req)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, inv)
}

func (h *InventoryHandler) ReserveStock(c *gin.Context) {
	var req model.ReserveStockRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	if err := h.service.ReserveStock(c.Request.Context(), req); err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, gin.H{"message": "stock reserved successfully"})
}

func parseUint(c *gin.Context, name string) (uint, error) {
	n, err := strconv.ParseUint(c.Param(name), 10, 64)
	return uint(n), err
}
