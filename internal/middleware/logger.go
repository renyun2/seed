package middleware

import (
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/example/gin-boilerplate/pkg/logger"
)

// Logger 是 Gin 的结构化访问日志中间件，底层使用 zap 输出。
// 刻意不使用 gin.Default()，确保所有日志流经统一的 zap 实例（含文件轮转）。
// 记录字段：状态码、方法、路径、查询参数、客户端 IP、UserAgent、耗时、RequestID。
func Logger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		query := c.Request.URL.RawQuery

		c.Next()

		latency := time.Since(start)
		status := c.Writer.Status()

		fields := []zap.Field{
			zap.Int("状态码", status),
			zap.String("方法", c.Request.Method),
			zap.String("路径", path),
			zap.String("查询参数", query),
			zap.String("客户端IP", c.ClientIP()),
			zap.String("UserAgent", c.Request.UserAgent()),
			zap.Duration("耗时", latency),
			zap.String("RequestID", c.GetString(RequestIDKey)),
		}

		switch {
		case len(c.Errors) > 0:
			// 业务主动调用 c.Error() 挂载的错误
			for _, e := range c.Errors.Errors() {
				logger.Error(e, fields...)
			}
		case status >= 500:
			logger.Error("服务端错误", fields...)
		case status >= 400:
			logger.Warn("客户端错误", fields...)
		default:
			logger.Info("请求", fields...)
		}
	}
}
