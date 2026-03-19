package middleware

import (
	"net/http"
	"runtime/debug"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/example/gin-boilerplate/pkg/logger"
	"github.com/example/gin-boilerplate/pkg/response"
)

// Recovery 捕获 Handler 中的 panic，记录堆栈日志后返回 HTTP 500。
// 必须注册为第一个中间件，确保能捕获后续所有 panic。
func Recovery() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				logger.Error("捕获到 panic",
					zap.Any("错误", err),
					zap.String("路径", c.Request.URL.Path),
					zap.String("RequestID", c.GetString(RequestIDKey)),
					zap.String("堆栈", string(debug.Stack())),
				)
				c.AbortWithStatusJSON(http.StatusInternalServerError,
					response.R{Code: http.StatusInternalServerError, Message: "服务器内部错误"},
				)
			}
		}()
		c.Next()
	}
}
