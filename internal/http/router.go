// internal/http/router.go
package httpapi

import (
  "net/http"

  "github.com/go-chi/chi/v5"
  "github.com/go-chi/chi/v5/middleware"
  "dms/internal/auth"
  "dms/internal/http/handlers"
)

func NewRouter(secret string, h handlers.Handlers) http.Handler {
  r := chi.NewRouter()
  r.Use(middleware.Logger)
  r.Use(auth.JWTMiddleware(secret))

  r.Post("/v1/auth/register", h.Register)
  r.Post("/v1/auth/login", h.Login)

  r.Group(func(pr chi.Router) {
    pr.Use(auth.RequireAuth)
    pr.Post("/v1/orders", h.CreateOrder)
    pr.Get("/v1/orders", h.ListMyOrders)
    pr.Get("/v1/orders/{id}", h.GetOrder)
    pr.Post("/v1/orders/{id}/cancel", h.CancelMyOrder)
  })

  r.Group(func(ar chi.Router) {
    ar.Use(auth.RequireAuth) 
    ar.Use(func(next http.Handler) http.Handler {
      return auth.RequireRole("admin", func(w http.ResponseWriter, r *http.Request) { next.ServeHTTP(w, r) })
    })
    ar.Get("/v1/admin/orders", h.ListAllOrders)
    ar.Post("/v1/admin/orders/{id}/cancel", h.AdminCancel)
  })

  r.Get("/health", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusOK) })

  return r
}
