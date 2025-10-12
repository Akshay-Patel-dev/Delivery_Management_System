// internal/repository/postgres/user_repo.go
package postgres

import (
  "context"
  "database/sql"

  _ "github.com/lib/pq"
  "github.com/jmoiron/sqlx"
  "dms/internal/domain"
)

type UserRepo struct{ db *sqlx.DB }

func NewUserRepo(db *sqlx.DB) *UserRepo { return &UserRepo{db: db} }

func (r *UserRepo) Create(ctx context.Context, u *domain.User) error {
  q := `INSERT INTO users (email, password_hash, role) VALUES ($1,$2,$3) RETURNING id, created_at`
  return r.db.QueryRowContext(ctx, q, u.Email, u.PasswordHash, string(u.Role)).
    Scan(&u.ID, &u.CreatedAt)
}

func (r *UserRepo) ByEmail(ctx context.Context, email string) (*domain.User, error) {
  var u domain.User
  q := `SELECT id, email, password_hash, role, created_at FROM users WHERE email=$1`
  err := r.db.GetContext(ctx, &u, q, email)
  if err == sql.ErrNoRows { return nil, domain.ErrNotFound }
  return &u, err
}

func (r *UserRepo) ByID(ctx context.Context, id string) (*domain.User, error) {
  var u domain.User
  q := `SELECT id, email, password_hash, role, created_at FROM users WHERE id=$1`
  err := r.db.GetContext(ctx, &u, q, id)
  if err == sql.ErrNoRows { return nil, domain.ErrNotFound }
  return &u, err
}
