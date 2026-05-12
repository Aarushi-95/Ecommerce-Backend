package handler

import (
	"strconv"

	"github.com/ecommerce/backend/internal/categories/model"
	"github.com/ecommerce/backend/internal/categories/service"
	"github.com/ecommerce/backend/internal/common/middleware"
	"github.com/ecommerce/backend/internal/common/pagination"
	"github.com/ecommerce/backend/internal/common/response"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type CategoryHandler struct {
	service service.CategoryService
	logger  *zap.Logger
}

func NewCategoryHandler(svc service.CategoryService, logger *zap.Logger) *CategoryHandler {
	return &CategoryHandler{service: svc, logger: logger}
}

func (h *CategoryHandler) RegisterRoutes(rg *gin.RouterGroup) {
	cats := rg.Group("/categories")
	{
		cats.GET("", h.ListCategories)
		cats.GET("/tree", h.GetTree)
		cats.GET("/:id", h.GetCategory)
		cats.GET("/slug/:slug", h.GetCategoryBySlug)
		cats.POST("", middleware.AuthRequired(), middleware.RoleRequired("ADMIN"), h.CreateCategory)
		cats.PUT("/:id", middleware.AuthRequired(), middleware.RoleRequired("ADMIN"), h.UpdateCategory)
		cats.DELETE("/:id", middleware.AuthRequired(), middleware.RoleRequired("ADMIN"), h.DeleteCategory)
	}
}

func (h *CategoryHandler) ListCategories(c *gin.Context) {
	var query model.ListCategoriesQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	cats, pageInfo, err := h.service.ListCategories(c.Request.Context(), query)
	if err != nil {
		response.Error(c, err)
		return
	}
	pageSize := pagination.DefaultPageSize
	if query.PageSize != nil {
		pageSize = *query.PageSize
	}
	response.OKWithMeta(c, cats, map[string]interface{}{
		"page_size":          pageSize,
		"page_tokens":        pagination.ToPageTokens(pageInfo.Pages),
		"total_count_approx": pageInfo.TotalCountApprox,
	})
}

func (h *CategoryHandler) GetTree(c *gin.Context) {
	tree, err := h.service.GetTree(c.Request.Context())
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, tree)
}

func (h *CategoryHandler) GetCategory(c *gin.Context) {
	id, err := parseUint(c, "id")
	if err != nil {
		response.BadRequest(c, "invalid category id")
		return
	}
	cat, err := h.service.GetCategoryByID(c.Request.Context(), id)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, cat)
}

func (h *CategoryHandler) GetCategoryBySlug(c *gin.Context) {
	slug := c.Param("slug")
	cat, err := h.service.GetCategoryBySlug(c.Request.Context(), slug)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, cat)
}

func (h *CategoryHandler) CreateCategory(c *gin.Context) {
	var req model.CreateCategoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	cat, err := h.service.CreateCategory(c.Request.Context(), req)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Created(c, cat)
}

func (h *CategoryHandler) UpdateCategory(c *gin.Context) {
	id, err := parseUint(c, "id")
	if err != nil {
		response.BadRequest(c, "invalid category id")
		return
	}
	var req model.UpdateCategoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	cat, err := h.service.UpdateCategory(c.Request.Context(), id, req)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, cat)
}

func (h *CategoryHandler) DeleteCategory(c *gin.Context) {
	id, err := parseUint(c, "id")
	if err != nil {
		response.BadRequest(c, "invalid category id")
		return
	}
	if err := h.service.DeleteCategory(c.Request.Context(), id); err != nil {
		response.Error(c, err)
		return
	}
	response.NoContent(c)
}

func parseUint(c *gin.Context, name string) (uint, error) {
	n, err := strconv.ParseUint(c.Param(name), 10, 64)
	return uint(n), err
}
