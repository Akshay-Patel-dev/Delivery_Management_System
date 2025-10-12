// internal/service/user_service.go
package service

import (
	"context"
	"fmt"
	"time"

	"dms/internal/auth"
	"dms/internal/domain"
)

type UserRepo interface {
  Create(ctx context.Context, u *domain.User) error
  ByEmail(ctx context.Context, email string) (*domain.User, error)
}

type UserService struct {
  repo     UserRepo
  jwtSecret string
}

func NewUserService(repo UserRepo, secret string) *UserService {
  return &UserService{repo: repo, jwtSecret: secret}
}

func (s *UserService) Register(ctx context.Context, email, password string, role domain.Role) (*domain.User, error) {
  hash, err := auth.Hash(password)
  if err != nil { return nil, err }
  u := &domain.User{Email: email, PasswordHash: hash, Role: role}
  if err := s.repo.Create(ctx, u); err != nil { return nil, err }
  return u, nil
}

func (s *UserService) Login(ctx context.Context, email, password string) (string, error) {
  u, err := s.repo.ByEmail(ctx, email)
  fmt.Println("u", u);
  if err != nil { return "", err }
  if !auth.Verify(u.PasswordHash, password) { return "", domain.ErrUnauthorized }
  return auth.Sign(u.ID, string(u.Role), s.jwtSecret, 24*time.Hour)
}
