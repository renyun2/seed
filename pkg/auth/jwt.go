package auth

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var (
	// ErrTokenExpired Token 已超过有效期
	ErrTokenExpired = errors.New("token 已过期")
	// ErrTokenInvalid Token 签名错误或格式非法
	ErrTokenInvalid = errors.New("token 无效")
)

// Claims 是写入 JWT Payload 的自定义字段，
// 嵌入标准 RegisteredClaims 以携带 exp、iss 等标准字段。
type Claims struct {
	UserID   uint   `json:"user_id"`
	Username string `json:"username"`
	Role     string `json:"role"`
	jwt.RegisteredClaims
}

// GenerateToken 使用 HS256 算法签发一个 JWT Token。
//
//   - userID / username / role：写入 Payload 的业务字段
//   - secret：HMAC 签名密钥
//   - expireHours：Token 有效时长（小时）
//   - issuer：签发方标识
func GenerateToken(userID uint, username, role, secret, issuer string, expireHours int) (string, error) {
	now := time.Now()
	claims := Claims{
		UserID:   userID,
		Username: username,
		Role:     role,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    issuer,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(time.Duration(expireHours) * time.Hour)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(secret))
}

// ParseToken 解析并验证 Token，返回 Claims。
// 签名错误、格式非法返回 ErrTokenInvalid；过期返回 ErrTokenExpired。
func ParseToken(tokenStr, secret string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenStr, &Claims{},
		func(token *jwt.Token) (any, error) {
			// 防止算法混淆攻击：严格要求 HMAC 系列算法
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, ErrTokenInvalid
			}
			return []byte(secret), nil
		},
	)

	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return nil, ErrTokenExpired
		}
		return nil, ErrTokenInvalid
	}

	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return nil, ErrTokenInvalid
	}

	return claims, nil
}
