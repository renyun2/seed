package handler

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/example/gin-boilerplate/internal/model"
	"github.com/example/gin-boilerplate/internal/service"
	"github.com/example/gin-boilerplate/pkg/response"
)

// UserHandler 处理 User 资源的 HTTP 请求。
// Handler 层保持轻量，仅负责参数绑定、调用 Service 和封装响应。
type UserHandler struct {
	svc service.UserService
}

func NewUserHandler(svc service.UserService) *UserHandler {
	return &UserHandler{svc: svc}
}

// GetUser 根据 ID 查询单个用户。
func (h *UserHandler) GetUser(c *gin.Context) {
	id, err := parseUintParam(c, "id")
	if err != nil {
		response.BadRequest(c, "用户 ID 格式错误")
		return
	}

	user, err := h.svc.GetUser(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, service.ErrUserNotFound) {
			response.NotFound(c, "用户不存在")
			return
		}
		response.InternalError(c, "查询用户失败")
		return
	}

	response.Success(c, user)
}

// CreateUser 创建新用户。
func (h *UserHandler) CreateUser(c *gin.Context) {
	var user model.User
	if err := c.ShouldBindJSON(&user); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	if err := h.svc.CreateUser(c.Request.Context(), &user); err != nil {
		response.InternalError(c, "创建用户失败")
		return
	}

	c.JSON(http.StatusCreated, response.R{Code: 0, Message: "创建成功", Data: user})
}

// ListUsers 分页查询用户列表。
// 查询参数：page（默认 1）、page_size（默认 20，最大 100）。
func (h *UserHandler) ListUsers(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	users, total, err := h.svc.ListUsers(c.Request.Context(), page, pageSize)
	if err != nil {
		response.InternalError(c, "查询用户列表失败")
		return
	}

	response.Page(c, users, total, page, pageSize)
}

// UpdateUser 更新指定 ID 的用户信息。
func (h *UserHandler) UpdateUser(c *gin.Context) {
	id, err := parseUintParam(c, "id")
	if err != nil {
		response.BadRequest(c, "用户 ID 格式错误")
		return
	}

	var user model.User
	if err := c.ShouldBindJSON(&user); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	user.ID = id

	if err := h.svc.UpdateUser(c.Request.Context(), &user); err != nil {
		if errors.Is(err, service.ErrUserNotFound) {
			response.NotFound(c, "用户不存在")
			return
		}
		response.InternalError(c, "更新用户失败")
		return
	}

	response.Success(c, user)
}

// DeleteUser 删除指定 ID 的用户（软删除）。
func (h *UserHandler) DeleteUser(c *gin.Context) {
	id, err := parseUintParam(c, "id")
	if err != nil {
		response.BadRequest(c, "用户 ID 格式错误")
		return
	}

	if err := h.svc.DeleteUser(c.Request.Context(), id); err != nil {
		if errors.Is(err, service.ErrUserNotFound) {
			response.NotFound(c, "用户不存在")
			return
		}
		response.InternalError(c, "删除用户失败")
		return
	}

	response.SuccessMsg(c, "删除成功")
}

// parseUintParam 从路由参数中解析无符号整数，格式错误时返回 error。
func parseUintParam(c *gin.Context, name string) (uint, error) {
	v, err := strconv.ParseUint(c.Param(name), 10, 64)
	if err != nil {
		return 0, err
	}
	return uint(v), nil
}
