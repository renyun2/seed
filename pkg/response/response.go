package response

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// R 是所有接口的标准响应信封。
// code=0 表示业务成功；非 0 表示各类业务错误码。
type R struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
}

// PageData 封装分页查询结果。
type PageData struct {
	List     any   `json:"list"`
	Total    int64 `json:"total"`
	Page     int   `json:"page"`
	PageSize int   `json:"page_size"`
}

func ok(c *gin.Context, httpStatus, code int, msg string, data any) {
	c.JSON(httpStatus, R{Code: code, Message: msg, Data: data})
}

// Success 返回 HTTP 200，业务码 0。
func Success(c *gin.Context, data any) {
	ok(c, http.StatusOK, 0, "success", data)
}

// SuccessMsg 返回 HTTP 200，仅携带自定义消息，无 data。
func SuccessMsg(c *gin.Context, msg string) {
	ok(c, http.StatusOK, 0, msg, nil)
}

// Created 返回 HTTP 201，适用于资源创建成功。
func Created(c *gin.Context, data any) {
	ok(c, http.StatusCreated, 0, "created", data)
}

// Page 返回 HTTP 200，data 中包含分页元数据。
func Page(c *gin.Context, list any, total int64, page, pageSize int) {
	ok(c, http.StatusOK, 0, "success", PageData{
		List:     list,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	})
}

// BadRequest 返回 HTTP 400，用于参数校验失败。
func BadRequest(c *gin.Context, msg string) {
	ok(c, http.StatusBadRequest, http.StatusBadRequest, msg, nil)
}

// Unauthorized 返回 HTTP 401，用于未登录或 Token 失效。
func Unauthorized(c *gin.Context, msg string) {
	ok(c, http.StatusUnauthorized, http.StatusUnauthorized, msg, nil)
}

// Forbidden 返回 HTTP 403，用于权限不足。
func Forbidden(c *gin.Context, msg string) {
	ok(c, http.StatusForbidden, http.StatusForbidden, msg, nil)
}

// NotFound 返回 HTTP 404，用于资源不存在。
func NotFound(c *gin.Context, msg string) {
	ok(c, http.StatusNotFound, http.StatusNotFound, msg, nil)
}

// InternalError 返回 HTTP 500，用于未预期的服务端错误。
func InternalError(c *gin.Context, msg string) {
	ok(c, http.StatusInternalServerError, http.StatusInternalServerError, msg, nil)
}

// Fail 通用错误响应，允许自定义 HTTP 状态码和业务错误码。
func Fail(c *gin.Context, httpStatus, code int, msg string) {
	ok(c, httpStatus, code, msg, nil)
}
