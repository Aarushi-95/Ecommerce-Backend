package handler

import (
	"strconv"

	"github.com/ecommerce/backend/internal/common/middleware"
	"github.com/ecommerce/backend/internal/common/pagination"
	"github.com/ecommerce/backend/internal/common/response"
	"github.com/ecommerce/backend/internal/users/model"
	"github.com/ecommerce/backend/internal/users/service"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// UserHandler groups all HTTP handlers for the /users resource.
type UserHandler struct {
	service service.UserService
	logger  *zap.Logger
}

// NewUserHandler constructs a UserHandler.
func NewUserHandler(svc service.UserService, logger *zap.Logger) *UserHandler {
	return &UserHandler{service: svc, logger: logger}
}

// RegisterRoutes wires the handler into the given router group.
func (h *UserHandler) RegisterRoutes(rg *gin.RouterGroup) {
	users := rg.Group("/users")
	{
		// ADMIN only
		users.GET("", middleware.AuthRequired(), middleware.RoleRequired("ADMIN"), h.ListUsers)
		users.PATCH("/:id/role", middleware.AuthRequired(), middleware.RoleRequired("ADMIN"), h.UpdateUserRole)
		users.DELETE("/:id", middleware.AuthRequired(), middleware.RoleRequired("ADMIN"), h.DeleteUser)

		// Any authenticated user (ownership enforced in handler)
		users.GET("/me", middleware.AuthRequired(), h.GetMe)
		users.GET("/:id", middleware.AuthRequired(), h.GetUser)
		users.PUT("/:id", middleware.AuthRequired(), h.UpdateUser)
		users.PUT("/:id/password", middleware.AuthRequired(), h.ChangePassword)
	}
}

func (h *UserHandler) ListUsers(c *gin.Context) {
	var query model.ListUsersQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	users, pageInfo, err := h.service.ListUsers(c.Request.Context(), query)
	if err != nil {
		response.Error(c, err)
		return
	}

	pageSize := pagination.DefaultPageSize
	if query.PageSize != nil {
		pageSize = *query.PageSize
	}

	response.OKWithMeta(c, users, map[string]interface{}{
		"page_size":          pageSize,
		"page_tokens":        pagination.ToPageTokens(pageInfo.Pages),
		"total_count_approx": pageInfo.TotalCountApprox,
	})
}

func (h *UserHandler) GetUser(c *gin.Context) {
	id, err := parseUintParam(c, "id")
	if err != nil {
		response.BadRequest(c, "invalid user id")
		return
	}

	// Resource-level ownership check: ADMIN can view anyone, others only themselves.
	callerID, _ := middleware.GetUserID(c)
	role, _ := middleware.GetUserRole(c)
	if role != "ADMIN" && callerID != id {
		response.Forbidden(c, "you may only view your own profile")
		return
	}

	user, err := h.service.GetUserByID(c.Request.Context(), id)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, user)
}

func (h *UserHandler) GetMe(c *gin.Context) {
	callerID, ok := middleware.GetUserID(c)
	if !ok {
		response.Unauthorized(c, "not authenticated")
		return
	}
	user, err := h.service.GetUserByID(c.Request.Context(), callerID)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, user)
}

func (h *UserHandler) UpdateUser(c *gin.Context) {
	id, err := parseUintParam(c, "id")
	if err != nil {
		response.BadRequest(c, "invalid user id")
		return
	}

	// Resource-level ownership check: ADMIN can update anyone, others only themselves.
	callerID, _ := middleware.GetUserID(c)
	role, _ := middleware.GetUserRole(c)
	if role != "ADMIN" && callerID != id {
		response.Forbidden(c, "you may only update your own profile")
		return
	}

	var req model.UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	user, err := h.service.UpdateUser(c.Request.Context(), id, req)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, user)
}

func (h *UserHandler) DeleteUser(c *gin.Context) {
	id, err := parseUintParam(c, "id")
	if err != nil {
		response.BadRequest(c, "invalid user id")
		return
	}
	if err := h.service.DeleteUser(c.Request.Context(), id); err != nil {
		response.Error(c, err)
		return
	}
	response.NoContent(c)
}

func (h *UserHandler) ChangePassword(c *gin.Context) {
	id, err := parseUintParam(c, "id")
	if err != nil {
		response.BadRequest(c, "invalid user id")
		return
	}

	// Resource-level ownership check: users can only change their own password.
	callerID, _ := middleware.GetUserID(c)
	if callerID != id {
		response.Forbidden(c, "you may only change your own password")
		return
	}

	var body struct {
		OldPassword string `json:"old_password" binding:"required"`
		NewPassword string `json:"new_password" binding:"required,min=8"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	if err := h.service.ChangePassword(c.Request.Context(), id, body.OldPassword, body.NewPassword); err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, gin.H{"message": "password updated successfully"})
}

func (h *UserHandler) UpdateUserRole(c *gin.Context) {
	id, err := parseUintParam(c, "id")
	if err != nil {
		response.BadRequest(c, "invalid user id")
		return
	}

	var req model.UpdateUserRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	resp, err := h.service.UpdateUserRole(c.Request.Context(), id, req)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, resp)
}

// parseUintParam extracts and parses a URL path parameter as uint.
func parseUintParam(c *gin.Context, name string) (uint, error) {
	raw := c.Param(name)
	n, err := strconv.ParseUint(raw, 10, 64)
	return uint(n), err
}
