package handler

import (
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/example/gin-boilerplate/config"
	"github.com/example/gin-boilerplate/internal/repository"
	pkgauth "github.com/example/gin-boilerplate/pkg/auth"
	"github.com/example/gin-boilerplate/pkg/response"
)

// AuthHandler 处理认证相关请求（登录、刷新 Token 等）。
type AuthHandler struct {
	userRepo repository.UserRepository
	cfg      *config.JWTConfig
}

func NewAuthHandler(userRepo repository.UserRepository, cfg *config.JWTConfig) *AuthHandler {
	return &AuthHandler{userRepo: userRepo, cfg: cfg}
}

// LoginRequest 登录请求体。
// account 支持用户名（admin）或邮箱（admin@admin.com）两种格式。
type LoginRequest struct {
	Account  string `json:"account"  binding:"required"` // 用户名或邮箱
	Password string `json:"password" binding:"required"` // 明文密码
}

// LoginResponse 登录成功后的响应体。
type LoginResponse struct {
	Token     string       `json:"token"`      // JWT Bearer Token
	ExpiresAt time.Time    `json:"expires_at"` // Token 过期时间
	User      loginUserDTO `json:"user"`       // 用户基本信息
}

// loginUserDTO 登录响应中返回的用户信息（不含敏感字段）。
type loginUserDTO struct {
	ID       uint   `json:"id"`
	Username string `json:"username"`
	Name     string `json:"name"`
	Email    string `json:"email"`
	Role     string `json:"role"`
}

// Login 处理登录请求，验证账号密码并签发 JWT Token。
//
// POST /api/v1/auth/login
func (h *AuthHandler) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数错误："+err.Error())
		return
	}

	// 通过用户名或邮箱查找用户
	user, err := h.userRepo.FindByAccount(c.Request.Context(), req.Account)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			// 不区分"用户不存在"和"密码错误"，防止账号枚举
			response.Fail(c, http.StatusUnauthorized, http.StatusUnauthorized, "用户名或密码错误")
			return
		}
		response.InternalError(c, "登录失败，请稍后重试")
		return
	}

	// 校验账号是否被封禁
	if user.Status == 0 {
		response.Fail(c, http.StatusForbidden, http.StatusForbidden, "账号已被封禁，请联系管理员")
		return
	}

	// 验证密码
	if err := pkgauth.CheckPassword(req.Password, user.Password); err != nil {
		response.Fail(c, http.StatusUnauthorized, http.StatusUnauthorized, "用户名或密码错误")
		return
	}

	// 签发 JWT Token
	token, err := pkgauth.GenerateToken(
		user.ID,
		user.Username,
		user.Role,
		h.cfg.Secret,
		h.cfg.Issuer,
		h.cfg.ExpireHours,
	)
	if err != nil {
		response.InternalError(c, "Token 签发失败")
		return
	}

	expiresAt := time.Now().Add(time.Duration(h.cfg.ExpireHours) * time.Hour)

	response.Success(c, LoginResponse{
		Token:     token,
		ExpiresAt: expiresAt,
		User: loginUserDTO{
			ID:       user.ID,
			Username: user.Username,
			Name:     user.Name,
			Email:    user.Email,
			Role:     user.Role,
		},
	})
}
