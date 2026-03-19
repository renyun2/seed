package middleware

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"

	"github.com/example/gin-boilerplate/pkg/response"
)

// RateLimit 基于 Redis 的滑动窗口限流中间件。
//
// 参数说明：
//   - limit  : 窗口内最大请求数
//   - window : 滑动窗口时长（例如 time.Minute）
//
// 限流维度默认为客户端 IP；若需按用户限流，
// 将 key 中的 c.ClientIP() 替换为 c.GetString(ContextUserID)。
//
// Redis 不可用时自动放行（fail-open），避免缓存故障影响正常业务。
func RateLimit(rdb *redis.Client, limit int, window time.Duration) gin.HandlerFunc {
	return func(c *gin.Context) {
		if rdb == nil {
			c.Next()
			return
		}

		key := fmt.Sprintf("rate:%s", c.ClientIP())
		ctx := context.Background()

		// Pipeline 保证 INCR + EXPIRE 的原子性（非事务，但减少 RTT）
		pipe := rdb.Pipeline()
		incr := pipe.Incr(ctx, key)
		pipe.Expire(ctx, key, window)

		if _, err := pipe.Exec(ctx); err != nil {
			// Redis 异常时放行，避免影响核心链路
			c.Next()
			return
		}

		c.Header("X-RateLimit-Limit", fmt.Sprintf("%d", limit))

		if incr.Val() > int64(limit) {
			c.Header("X-RateLimit-Remaining", "0")
			c.AbortWithStatusJSON(http.StatusTooManyRequests,
				response.R{Code: http.StatusTooManyRequests, Message: "请求过于频繁，请稍后再试"},
			)
			return
		}

		c.Header("X-RateLimit-Remaining", fmt.Sprintf("%d", int64(limit)-incr.Val()))
		c.Next()
	}
}
