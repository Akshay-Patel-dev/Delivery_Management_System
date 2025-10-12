// internal/service/order_service.go
package service

import (
  "context"
  "errors"

  "dms/internal/domain"
)

type OrderRepo interface {
  Create(ctx context.Context, o *domain.Order) error
  ByID(ctx context.Context, id string) (*domain.Order, error)
  ListByCustomer(ctx context.Context, cid string) ([]domain.Order, error)
  ListAll(ctx context.Context, limit int) ([]domain.Order, error)
  UpdateStatus(ctx context.Context, id string, new domain.OrderStatus) error
  Cancel(ctx context.Context, id string) error
}

type Cache interface {
  SetOrderStatus(ctx context.Context, orderID, status string, ttlSeconds int64) error
}

type RedisCache interface {
  SetOrderStatus(ctx context.Context, orderID, status string, ttlSeconds int64) error
}

type OrderService struct {
  repo      OrderRepo
  rcache    interface{ SetOrderStatus(ctx context.Context, orderID, status string, ttlSeconds int64) error }
}

func NewOrderService(repo OrderRepo, rcache interface{ SetOrderStatus(ctx context.Context, orderID, status string, ttlSeconds int64) error }) *OrderService {
  return &OrderService{repo: repo, rcache: rcache}
}

func (s *OrderService) Create(ctx context.Context, customerID, item string) (*domain.Order, error) {
  o := &domain.Order{CustomerID: customerID, ItemDesc: item, Status: domain.StatusCreated}
  if err := s.repo.Create(ctx, o); err != nil { return nil, err }
  if s.rcache != nil { _ = s.rcache.SetOrderStatus(ctx, o.ID, string(o.Status), 3600) }
  return o, nil
}

func (s *OrderService) Get(ctx context.Context, id string) (*domain.Order, error) {
  return s.repo.ByID(ctx, id)
}

func (s *OrderService) ListMine(ctx context.Context, cid string) ([]domain.Order, error) {
  return s.repo.ListByCustomer(ctx, cid)
}

func (s *OrderService) ListAll(ctx context.Context, limit int) ([]domain.Order, error) {
  return s.repo.ListAll(ctx, limit)
}

func (s *OrderService) Cancel(ctx context.Context, oid string) error {
  o, err := s.repo.ByID(ctx, oid)
  if err != nil { return err }
  if o.Cancelled { return domain.ErrAlreadyCancelled }
  if o.Status == domain.StatusDelivered { return domain.ErrInvalidState }
  return s.repo.Cancel(ctx, oid)
}

func NextStatus(cur domain.OrderStatus) (domain.OrderStatus, error) {
  switch cur {
  case domain.StatusCreated: return domain.StatusDispatched, nil
  case domain.StatusDispatched: return domain.StatusInTransit, nil
  case domain.StatusInTransit: return domain.StatusDelivered, nil
  default: return "", errors.New("no next status")
  }
}
