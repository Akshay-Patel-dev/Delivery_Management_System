// internal/service/tracking_service_test.go
package tests

import (
  "context"
  "sync"
  "testing"

  "dms/internal/domain"
  "dms/internal/service"
)

type memTrackRepo struct {
  mu   sync.Mutex
  list []*domain.Order
}

func (m *memTrackRepo) NextActiveBatch(ctx context.Context, limit int) ([]domain.Order, error) {
  m.mu.Lock(); defer m.mu.Unlock()
  var out []domain.Order
  for _, o := range m.list {
    if !o.Cancelled && o.Status != domain.StatusDelivered {
      out = append(out, *o)
      if len(out) == limit { break }
    }
  }
  return out, nil
}
func (m *memTrackRepo) UpdateStatus(ctx context.Context, id string, new domain.OrderStatus) error {
  m.mu.Lock(); defer m.mu.Unlock()
  for _, o := range m.list { if o.ID == id { o.Status = new; break } }
  return nil
}
func (m *memTrackRepo) ByID(ctx context.Context, id string) (*domain.Order, error) {
  m.mu.Lock(); defer m.mu.Unlock()
  for _, o := range m.list { if o.ID == id { c := *o; return &c, nil } }
  return nil, domain.ErrNotFound
}

type nopCache struct{}
func (nopCache) SetOrderStatus(ctx context.Context, orderID, status string, ttlSeconds int64) error { return nil }

func TestAdvanceIgnoresCancelled(t *testing.T) {
  repo := &memTrackRepo{list: []*domain.Order{
    {ID: "1", Status: domain.StatusCreated},
    {ID: "2", Status: domain.StatusInTransit, Cancelled: true},
  }}
  svc := service.NewTrackingService(repo, nopCache{})
  if err := svc.Advance(context.Background(), 10); err != nil { t.Fatal(err) }
  o2, _ := repo.ByID(context.Background(), "2")
  if o2.Status != domain.StatusInTransit { t.Fatalf("cancelled should not advance") }
}
