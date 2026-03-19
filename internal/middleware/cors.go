package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// CORS 添加跨域响应头。
// 当前为开发模式的宽松配置（Allow-Origin: *）；
// 生产环境请将 * 替换为允许的具体域名列表，并视需要开启 credentials。
func CORS() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Origin, Content-Type, Accept, Authorization, X-Request-ID")
		c.Header("Access-Control-Expose-Headers", "Content-Length, X-Request-ID")
		c.Header("Access-Control-Max-Age", "86400") // 预检请求缓存 24 小时

		// OPTIONS 预检请求直接返回，不继续走业务链路
		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}
