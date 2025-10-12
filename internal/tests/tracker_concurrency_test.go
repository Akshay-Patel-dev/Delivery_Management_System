// internal/worker/tracker_concurrency_test.go
package tests

import (
  "context"
  "sync"
  "testing"
  "time"

  "dms/internal/domain"
  "dms/internal/service"
  "dms/internal/worker"
)

func TestTrackerShutsDownGracefully(t *testing.T) {
  repo := &memTrackRepo{list: []*domain.Order{
    {ID: "1", Status: domain.StatusCreated},
    {ID: "2", Status: domain.StatusDispatched},
  }}
  svc := service.NewTrackingService(repo, nopCache{})
  tr := worker.NewTracker(svc, 5*time.Millisecond)

  ctx, cancel := context.WithCancel(context.Background())
  var wg sync.WaitGroup
  wg.Add(1)
  go func() { defer wg.Done(); tr.Run(ctx) }()
  time.Sleep(20 * time.Millisecond)
  cancel()
  done := make(chan struct{})
  go func(){ wg.Wait(); close(done) }()
  select {
  case <-done:
  case <-time.After(500 * time.Millisecond):
    t.Fatalf("tracker did not stop")
  }
}
