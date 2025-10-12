// cmd/server/main.go
package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"

	"dms/internal/config"
	httpapi "dms/internal/http"
	"dms/internal/http/handlers"
	"dms/internal/repository/postgres"
	redisrepo "dms/internal/repository/redis"
	"dms/internal/service"
	"dms/internal/worker"
)

func main() {
	cfg := config.FromEnv()


	db, err := sqlx.Connect("postgres", cfg.PGURL)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	rcache := redisrepo.New(cfg.RedisAddr, cfg.RedisPassword)
	userRepo := postgres.NewUserRepo(db)
	orderRepo := postgres.NewOrderRepo(db)

	userSvc := service.NewUserService(userRepo, cfg.JWTSecret)
	orderSvc := service.NewOrderService(orderRepo, rcache)
	trackSvc := service.NewTrackingService(orderRepo, rcache)

	h := handlers.Handlers{Users: userSvc, Orders: orderSvc}
	router := httpapi.NewRouter(cfg.JWTSecret, h)

	srv := &http.Server{Addr: cfg.HTTPAddr, Handler: router}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		tracker := worker.NewTracker(trackSvc, cfg.TrackingTick)
		tracker.Run(ctx)
	}()

	go func() {
		log.Printf("listening on %s", cfg.HTTPAddr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal(err)
		}
	}()

	<-ctx.Done()
	_ = srv.Shutdown(context.Background())
}	
