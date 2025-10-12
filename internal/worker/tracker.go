// internal/worker/tracker.go
package worker

import (
  "context"
  "log"
  "time"

  "dms/internal/service"
)

type Tracker struct {
  svc  *service.TrackingService
  tick time.Duration
}

func NewTracker(svc *service.TrackingService, tick time.Duration) *Tracker {
  return &Tracker{svc: svc, tick: tick}
}

func (t *Tracker) Run(ctx context.Context) {
  ticker := time.NewTicker(t.tick)
  defer ticker.Stop()
  for {
    select {
    case <-ctx.Done():
      return
    case <-ticker.C:
      if err := t.svc.Advance(ctx, 50); err != nil {
        log.Printf("tracker advance error: %v", err)
      }
    }
  }
}
