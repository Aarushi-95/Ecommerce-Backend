package handler

import (
	"strconv"

	"github.com/ecommerce/backend/internal/common/middleware"
	"github.com/ecommerce/backend/internal/common/pagination"
	"github.com/ecommerce/backend/internal/common/response"
	"github.com/ecommerce/backend/internal/products/model"
	"github.com/ecommerce/backend/internal/products/service"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type ProductHandler struct {
	service service.ProductService
	logger  *zap.Logger
}

func NewProductHandler(svc service.ProductService, logger *zap.Logger) *ProductHandler {
	return &ProductHandler{service: svc, logger: logger}
}

func (h *ProductHandler) RegisterRoutes(rg *gin.RouterGroup) {
	products := rg.Group("/products")
	{
		products.GET("", h.ListProducts)
		products.GET("/:id", h.GetProduct)
		products.GET("/slug/:slug", h.GetProductBySlug)
		products.POST("", middleware.AuthRequired(), middleware.RoleRequired("ADMIN", "SELLER"), h.CreateProduct)
		products.PUT("/:id", middleware.AuthRequired(), middleware.RoleRequired("ADMIN", "SELLER"), h.UpdateProduct)
		products.DELETE("/:id", middleware.AuthRequired(), middleware.RoleRequired("ADMIN", "SELLER"), h.DeleteProduct)
	}
}

func (h *ProductHandler) ListProducts(c *gin.Context) {
	var query model.ListProductsQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	products, pageInfo, err := h.service.ListProducts(c.Request.Context(), query)
	if err != nil {
		response.Error(c, err)
		return
	}
	pageSize := pagination.DefaultPageSize
	if query.PageSize != nil {
		pageSize = *query.PageSize
	}
	response.OKWithMeta(c, products, map[string]interface{}{
		"page_size": pageSize, "page_tokens": pagination.ToPageTokens(pageInfo.Pages),
		"total_count_approx": pageInfo.TotalCountApprox,
	})
}

func (h *ProductHandler) GetProduct(c *gin.Context) {
	id, err := parseUint(c, "id")
	if err != nil {
		response.BadRequest(c, "invalid product id")
		return
	}
	p, err := h.service.GetProductByID(c.Request.Context(), id)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, p)
}

func (h *ProductHandler) GetProductBySlug(c *gin.Context) {
	p, err := h.service.GetProductBySlug(c.Request.Context(), c.Param("slug"))
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, p)
}

func (h *ProductHandler) CreateProduct(c *gin.Context) {
	sellerID, _ := middleware.GetUserID(c)
	var req model.CreateProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	p, err := h.service.CreateProduct(c.Request.Context(), sellerID, req)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Created(c, p)
}

func (h *ProductHandler) UpdateProduct(c *gin.Context) {
	id, err := parseUint(c, "id")
	if err != nil {
		response.BadRequest(c, "invalid product id")
		return
	}
	sellerID, _ := middleware.GetUserID(c)
	role, _ := middleware.GetUserRole(c)
	if role == "ADMIN" {
		sellerID = 0 // ADMINs bypass ownership check
	}
	var req model.UpdateProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	p, err := h.service.UpdateProduct(c.Request.Context(), id, sellerID, req)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, p)
}

func (h *ProductHandler) DeleteProduct(c *gin.Context) {
	id, err := parseUint(c, "id")
	if err != nil {
		response.BadRequest(c, "invalid product id")
		return
	}
	sellerID, _ := middleware.GetUserID(c)
	role, _ := middleware.GetUserRole(c)
	if role == "ADMIN" {
		sellerID = 0
	}
	if err := h.service.DeleteProduct(c.Request.Context(), id, sellerID); err != nil {
		response.Error(c, err)
		return
	}
	response.NoContent(c)
}

func parseUint(c *gin.Context, name string) (uint, error) {
	n, err := strconv.ParseUint(c.Param(name), 10, 64)
	return uint(n), err
}
