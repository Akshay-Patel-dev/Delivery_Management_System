// internal/http/handlers/admin_handler.go
package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
)

func (h *Handlers) ListAllOrders(w http.ResponseWriter, r *http.Request) {
  limit := 100
  if v := r.URL.Query().Get("limit"); v != "" {
    if n, err := strconv.Atoi(v); err == nil && n > 0 { limit = n }
  }
  list, err := h.Orders.ListAll(r.Context(), limit)
  if err != nil { http.Error(w, err.Error(), http.StatusInternalServerError); return }
  _ = json.NewEncoder(w).Encode(list)
}

func (h *Handlers) AdminCancel(w http.ResponseWriter, r *http.Request) {
  id := chi.URLParam(r, "id")
  if err := h.Orders.Cancel(r.Context(), id); err != nil {
    http.Error(w, err.Error(), http.StatusBadRequest); return
  }
  w.WriteHeader(http.StatusNoContent)
}

