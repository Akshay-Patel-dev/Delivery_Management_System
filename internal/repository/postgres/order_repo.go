// internal/repository/postgres/order_repo.go
package postgres

import (
  "context"
  "database/sql"
  "time"

  "github.com/jmoiron/sqlx"
  "dms/internal/domain"
)

type OrderRepo struct{ db *sqlx.DB }

func NewOrderRepo(db *sqlx.DB) *OrderRepo { return &OrderRepo{db: db} }

func (r *OrderRepo) Create(ctx context.Context, o *domain.Order) error {
  q := `INSERT INTO orders (customer_id, item_desc, status) VALUES ($1,$2,$3)
        RETURNING id, created_at, updated_at`
  return r.db.QueryRowContext(ctx, q, o.CustomerID, o.ItemDesc, string(o.Status)).
    Scan(&o.ID, &o.CreatedAt, &o.UpdatedAt)
}

func (r *OrderRepo) ByID(ctx context.Context, id string) (*domain.Order, error) {
  var o domain.Order
  q := `SELECT id, customer_id, item_desc, status, cancelled, created_at, updated_at FROM orders WHERE id=$1`
  err := r.db.GetContext(ctx, &o, q, id)
  if err == sql.ErrNoRows { return nil, domain.ErrNotFound }
  return &o, err
}

func (r *OrderRepo) ListByCustomer(ctx context.Context, cid string) ([]domain.Order, error) {
  var out []domain.Order
  q := `SELECT id, customer_id, item_desc, status, cancelled, created_at, updated_at FROM orders WHERE customer_id=$1 ORDER BY created_at DESC`
  return out, r.db.SelectContext(ctx, &out, q, cid)
}

func (r *OrderRepo) ListAll(ctx context.Context, limit int) ([]domain.Order, error) {
  var out []domain.Order
  q := `SELECT id, customer_id, item_desc, status, cancelled, created_at, updated_at FROM orders ORDER BY created_at DESC LIMIT $1`
  return out, r.db.SelectContext(ctx, &out, q, limit)
}

func (r *OrderRepo) UpdateStatus(ctx context.Context, id string, new domain.OrderStatus) error {
  q := `UPDATE orders SET status=$2, updated_at=$3 WHERE id=$1`
  _, err := r.db.ExecContext(ctx, q, id, string(new), time.Now().UTC())
  return err
}

func (r *OrderRepo) Cancel(ctx context.Context, id string) error {
  q := `UPDATE orders SET cancelled=true, updated_at=$2 WHERE id=$1`
  _, err := r.db.ExecContext(ctx, q, id, time.Now().UTC())
  return err
}

func (r *OrderRepo) NextActiveBatch(ctx context.Context, limit int) ([]domain.Order, error) {
  var out []domain.Order
  q := `SELECT id, customer_id, item_desc, status, cancelled, created_at, updated_at
        FROM orders WHERE cancelled=false AND status <> 'delivered' ORDER BY updated_at ASC LIMIT $1`
  return out, r.db.SelectContext(ctx, &out, q, limit)
}
