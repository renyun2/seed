package router

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"

	"github.com/example/gin-boilerplate/config"
	"github.com/example/gin-boilerplate/internal/handler"
	"github.com/example/gin-boilerplate/internal/middleware"
	"github.com/example/gin-boilerplate/internal/repository"
	"github.com/example/gin-boilerplate/internal/service"
	"github.com/example/gin-boilerplate/pkg/database"
)

// Setup 构建并返回配置好的 gin.Engine。
// 所有 Handler 的依赖注入在此完成，保持 main.go 简洁。
func Setup(rdb *redis.Client, cfg *config.Config) *gin.Engine {
	if cfg.App.IsProd() {
		gin.SetMode(gin.ReleaseMode) // 生产模式关闭 debug 输出
	}

	r := gin.New() // 不使用 gin.Default()，手动注册中间件以统一日志

	// ── 全局中间件（注册顺序即执行顺序）──────────────────────────────────
	r.Use(middleware.Recovery())  // 第一位：捕获后续所有 panic
	r.Use(middleware.RequestID()) // 注入 X-Request-ID
	r.Use(middleware.Logger())    // 结构化访问日志
	r.Use(middleware.CORS())      // CORS 头

	// 全局限流：每 IP 每分钟最多 100 次（Redis 可用时生效）
	if rdb != nil {
		r.Use(middleware.RateLimit(rdb, 100, time.Minute))
	}

	// ── 探针接口（不需要鉴权）────────────────────────────────────────────
	health := handler.NewHealthHandler()
	r.GET("/healthz", health.Liveness)
	r.GET("/readyz", health.Readiness)

	// ── API v1 路由组 ────────────────────────────────────────────────────
	v1 := r.Group("/api/v1")
	{
		registerAuthRoutes(v1, cfg)
		registerUserRoutes(v1, cfg)
		// 在此添加更多资源路由，例如：
		// registerOrderRoutes(v1, cfg)
	}

	return r
}

// registerAuthRoutes 注册认证路由（无需鉴权）。
func registerAuthRoutes(rg *gin.RouterGroup, cfg *config.Config) {
	userRepo := repository.NewUserRepository(database.GetMySQL())
	h := handler.NewAuthHandler(userRepo, &cfg.JWT)

	auth := rg.Group("/auth")
	{
		auth.POST("/login", h.Login) // POST /api/v1/auth/login
	}
}

// registerUserRoutes 注册 User 相关路由，所有路由需要 JWT 鉴权。
func registerUserRoutes(rg *gin.RouterGroup, cfg *config.Config) {
	userRepo := repository.NewUserRepository(database.GetMySQL())
	userSvc := service.NewUserService(userRepo)
	h := handler.NewUserHandler(userSvc)

	users := rg.Group("/users")
	users.Use(middleware.JWTAuth(cfg.JWT.Secret)) // User 资源全部需要登录
	{
		users.GET("", h.ListUsers)           // GET    /api/v1/users
		users.POST("", h.CreateUser)         // POST   /api/v1/users
		users.GET("/:id", h.GetUser)         // GET    /api/v1/users/:id
		users.PUT("/:id", h.UpdateUser)      // PUT    /api/v1/users/:id
		users.DELETE("/:id", h.DeleteUser)   // DELETE /api/v1/users/:id
	}
}
