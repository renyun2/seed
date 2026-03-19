package service

import (
	"context"
	"errors"

	"github.com/example/gin-boilerplate/internal/model"
	"github.com/example/gin-boilerplate/internal/repository"
)

// ErrUserNotFound 是 Service 层对外暴露的用户不存在错误。
// Handler 层通过 errors.Is 判断并返回对应 HTTP 状态码。
var ErrUserNotFound = errors.New("用户不存在")

// UserService 定义 User 业务逻辑接口。
type UserService interface {
	GetUser(ctx context.Context, id uint) (*model.User, error)
	CreateUser(ctx context.Context, user *model.User) error
	UpdateUser(ctx context.Context, user *model.User) error
	DeleteUser(ctx context.Context, id uint) error
	ListUsers(ctx context.Context, page, pageSize int) ([]*model.User, int64, error)
}

type userService struct {
	repo repository.UserRepository
}

// NewUserService 将 UserService 与其依赖的 Repository 绑定。
func NewUserService(repo repository.UserRepository) UserService {
	return &userService{repo: repo}
}

func (s *userService) GetUser(ctx context.Context, id uint) (*model.User, error) {
	u, err := s.repo.FindByID(ctx, id)
	if errors.Is(err, repository.ErrNotFound) {
		return nil, ErrUserNotFound
	}
	return u, err
}

func (s *userService) CreateUser(ctx context.Context, user *model.User) error {
	return s.repo.Create(ctx, user)
}

func (s *userService) UpdateUser(ctx context.Context, user *model.User) error {
	if _, err := s.repo.FindByID(ctx, user.ID); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return ErrUserNotFound
		}
		return err
	}
	return s.repo.Update(ctx, user)
}

func (s *userService) DeleteUser(ctx context.Context, id uint) error {
	if _, err := s.repo.FindByID(ctx, id); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return ErrUserNotFound
		}
		return err
	}
	return s.repo.Delete(ctx, id)
}

func (s *userService) ListUsers(ctx context.Context, page, pageSize int) ([]*model.User, int64, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 20 // 最大 100 条，防止大分页拖垮数据库
	}
	return s.repo.List(ctx, page, pageSize)
}
