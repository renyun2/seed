package model

import (
	"time"

	"gorm.io/gorm"
)

// 角色常量
const (
	RoleAdmin = "admin" // 超级管理员
	RoleUser  = "user"  // 普通用户
)

// User 是核心用户模型。按实际业务增删字段。
type User struct {
	ID       uint   `gorm:"primarykey"                            json:"id"`
	Username string `gorm:"size:50;uniqueIndex;not null"          json:"username"   binding:"required,min=3,max=50"`
	Name     string `gorm:"size:100;not null"                     json:"name"       binding:"required,max=100"`
	Email    string `gorm:"size:255;uniqueIndex;not null"         json:"email"      binding:"required,email"`
	// Password 使用 bcrypt 哈希存储，JSON 序列化时忽略
	Password  string         `gorm:"size:255;not null"                     json:"-"`
	Role      string         `gorm:"size:20;default:user;not null"         json:"role"`   // admin | user
	Status    int8           `gorm:"default:1;comment:1=正常 0=封禁"         json:"status"`
	CreatedAt time.Time      `                                             json:"created_at"`
	UpdatedAt time.Time      `                                             json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index"                                 json:"-"` // 软删除
}

func (User) TableName() string {
	return "users"
}
