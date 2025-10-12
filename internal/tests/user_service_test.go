// internal/service/user_service_test.go
package tests

import (
  "context"
  "testing"
  "time"

  "dms/internal/domain"
  "dms/internal/service"
)

type memUserRepo struct {
  byEmail map[string]*domain.User
}
func (m *memUserRepo) Create(ctx context.Context, u *domain.User) error {
  if m.byEmail == nil { m.byEmail = map[string]*domain.User{} }
  u.ID = "U1"; u.CreatedAt = time.Now()
  m.byEmail[u.Email] = u
  return nil
}
func (m *memUserRepo) ByEmail(ctx context.Context, email string) (*domain.User, error) {
  if u, ok := m.byEmail[email]; ok { return u, nil }
  return nil, domain.ErrNotFound
}

func TestRegisterAndLogin(t *testing.T) {
  repo := &memUserRepo{}
  svc := service.NewUserService(repo, "secret")
  ctx := context.Background()

  u, err := svc.Register(ctx, "a@b.com", "Password!23", domain.RoleCustomer)
  if err != nil { t.Fatal(err) }
  if u.Role != domain.RoleCustomer { t.Fatalf("role mismatch") }

  tok, err := svc.Login(ctx, "a@b.com", "Password!23")
  if err != nil { t.Fatal(err) }
  if tok == "" { t.Fatalf("empty token") }

  if _, err := svc.Login(ctx, "a@b.com", "wrong"); err == nil {
    t.Fatalf("expected invalid credentials")
  }
}
