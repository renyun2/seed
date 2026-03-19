package middleware

import (
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	pkgauth "github.com/example/gin-boilerplate/pkg/auth"
	"github.com/example/gin-boilerplate/pkg/response"
)

const (
	ContextUserID   = "user_id"   // gin.Context 中存放用户 ID 的 key
	ContextUsername = "username"  // gin.Context 中存放用户名的 key
	ContextRole     = "role"      // gin.Context 中存放角色的 key
	ContextClaims   = "claims"    // gin.Context 中存放完整 Claims 的 key
)

// JWTAuth 验证请求头中的 Bearer Token，并将解析出的 Claims 注入 gin.Context。
// secret 从配置中传入，避免在中间件内部硬编码或访问全局变量。
//
// 使用方式：
//
//	users := r.Group("/users")
//	users.Use(middleware.JWTAuth(cfg.JWT.Secret))
func JWTAuth(secret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized,
				response.R{Code: http.StatusUnauthorized, Message: "缺少 Authorization 请求头"},
			)
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "bearer") {
			c.AbortWithStatusJSON(http.StatusUnauthorized,
				response.R{Code: http.StatusUnauthorized, Message: "Authorization 格式错误，期望: Bearer <token>"},
			)
			return
		}

		claims, err := pkgauth.ParseToken(parts[1], secret)
		if err != nil {
			msg := "token 无效"
			if errors.Is(err, pkgauth.ErrTokenExpired) {
				msg = "token 已过期，请重新登录"
			}
			c.AbortWithStatusJSON(http.StatusUnauthorized,
				response.R{Code: http.StatusUnauthorized, Message: msg},
			)
			return
		}

		// 将解析结果写入 Context，后续 Handler 可直接读取
		c.Set(ContextUserID, claims.UserID)
		c.Set(ContextUsername, claims.Username)
		c.Set(ContextRole, claims.Role)
		c.Set(ContextClaims, claims)
		c.Next()
	}
}

// AdminOnly 要求当前登录用户角色为 admin，必须在 JWTAuth 之后使用。
func AdminOnly() gin.HandlerFunc {
	return func(c *gin.Context) {
		role, _ := c.Get(ContextRole)
		if role != "admin" {
			c.AbortWithStatusJSON(http.StatusForbidden,
				response.R{Code: http.StatusForbidden, Message: "需要管理员权限"},
			)
			return
		}
		c.Next()
	}
}
