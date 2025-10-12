// internal/service/order_service_test.go
package tests

import (
	"context"
	"strconv"
	"testing"
	"time"

	"dms/internal/domain"
	"dms/internal/service"
)

type memOrderRepo struct {
  byID map[string]*domain.Order
  seq  int
  list []*domain.Order
}

func (m *memOrderRepo) Create(ctx context.Context, o *domain.Order) error {
  if m.byID == nil { m.byID = map[string]*domain.Order{} }
  m.seq++
  o.ID = "O" + strconv.Itoa(m.seq)
  o.CreatedAt = time.Now(); o.UpdatedAt = o.CreatedAt
  m.byID[o.ID] = o
  m.list = append(m.list, o)
  return nil
}
func (m *memOrderRepo) ByID(ctx context.Context, id string) (*domain.Order, error) {
  if o, ok := m.byID[id]; ok { return o, nil }
  return nil, domain.ErrNotFound
}
func (m *memOrderRepo) ListByCustomer(ctx context.Context, cid string) ([]domain.Order, error) {
  var out []domain.Order
  for _, o := range m.list { if o.CustomerID == cid { out = append(out, *o) } }
  return out, nil
}
func (m *memOrderRepo) ListAll(ctx context.Context, limit int) ([]domain.Order, error) {
  var out []domain.Order
  for i, o := range m.list {
    if i >= limit { break }
    out = append(out, *o)
  }
  return out, nil
}
func (m *memOrderRepo) UpdateStatus(ctx context.Context, id string, new domain.OrderStatus) error {
  o := m.byID[id]; o.Status = new; o.UpdatedAt = time.Now(); return nil
}
func (m *memOrderRepo) Cancel(ctx context.Context, id string) error {
  o := m.byID[id]; o.Cancelled = true; o.UpdatedAt = time.Now(); return nil
}

type noCache struct{}
func (noCache) SetOrderStatus(ctx context.Context, orderID, status string, ttlSeconds int64) error { return nil }

func TestCreateAndCancel(t *testing.T) {
  repo := &memOrderRepo{}
  svc := service.NewOrderService(repo, noCache{})
  ctx := context.Background()

  o, err := svc.Create(ctx, "U1", "Laptop")
  if err != nil { t.Fatal(err) }
  if o.Status != domain.StatusCreated { t.Fatalf("unexpected status") }

  if err := svc.Cancel(ctx, o.ID); err != nil { t.Fatal(err) }
  got, _ := repo.ByID(ctx, o.ID)
  if !got.Cancelled { t.Fatalf("expected cancelled") }

  if err := svc.Cancel(ctx, o.ID); err == nil {
    t.Fatalf("second cancel should fail")
  }
}

func TestNextStatus(t *testing.T) {
  seq := []domain.OrderStatus{domain.StatusCreated, domain.StatusDispatched, domain.StatusInTransit}
  for i := 0; i < len(seq); i++ {
    next, err := service.NextStatus(seq[i])
    if err != nil && i < 2 { t.Fatalf("unexpected error") }
    if i < 2 && next != seq[i+1] { t.Fatalf("wrong next") }
  }
}
