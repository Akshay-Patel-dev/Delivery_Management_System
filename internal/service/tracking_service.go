// internal/service/tracking_service.go
package service

import (
  "context"

  "dms/internal/domain"
)

type TrackingRepo interface {
  NextActiveBatch(ctx context.Context, limit int) ([]domain.Order, error)
  UpdateStatus(ctx context.Context, id string, new domain.OrderStatus) error
  ByID(ctx context.Context, id string) (*domain.Order, error)
}

type StatusCache interface {
  SetOrderStatus(ctx context.Context, orderID, status string, ttlSeconds int64) error
}

type TrackingService struct {
  repo  TrackingRepo
  cache StatusCache
}

func NewTrackingService(repo TrackingRepo, cache StatusCache) *TrackingService {
  return &TrackingService{repo: repo, cache: cache}
}

func (t *TrackingService) Advance(ctx context.Context, limit int) error {
  orders, err := t.repo.NextActiveBatch(ctx, limit)
  if err != nil { return err }
  for _, o := range orders {
    if o.Cancelled || o.Status == domain.StatusDelivered { continue }
    next, err := NextStatus(o.Status)
    if err != nil { continue }
    if err := t.repo.UpdateStatus(ctx, o.ID, next); err != nil { continue }
    if t.cache != nil { _ = t.cache.SetOrderStatus(ctx, o.ID, string(next), 3600) }
  }
  return nil
}
