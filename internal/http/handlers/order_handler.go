// internal/http/handlers/order_handler.go
package handlers

import (
  "encoding/json"
  "net/http"

  "github.com/go-chi/chi/v5"
  "dms/internal/auth"
  "dms/internal/http/dto"
)

func userIDFromCtx(r *http.Request) (string, bool) {
  v := r.Context().Value(auth.CtxClaims)
  if v == nil { return "", false }
  return v.(*auth.Claims).UserID, true
}

func (h *Handlers) CreateOrder(w http.ResponseWriter, r *http.Request) {
  uid, ok := userIDFromCtx(r); if !ok { http.Error(w, "unauthorized", http.StatusUnauthorized); return }
  var in dto.CreateOrderRequest
  if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
    http.Error(w, "invalid body", http.StatusBadRequest); return
  }
  o, err := h.Orders.Create(r.Context(), uid, in.ItemDesc)
  if err != nil { http.Error(w, err.Error(), http.StatusBadRequest); return }
  _ = json.NewEncoder(w).Encode(dto.OrderResponse{
    ID: o.ID, CustomerID: o.CustomerID, ItemDesc: o.ItemDesc, Status: string(o.Status), Cancelled: o.Cancelled,
  })
}

func (h *Handlers) GetOrder(w http.ResponseWriter, r *http.Request) {
  uid, ok := userIDFromCtx(r); if !ok { http.Error(w, "unauthorized", http.StatusUnauthorized); return }
  id := chi.URLParam(r, "id")
  o, err := h.Orders.Get(r.Context(), id)
  if err != nil { http.Error(w, "not found", http.StatusNotFound); return }
  // Ownership enforcement for customer handled at admin routes; here ensure user sees only own
  if o.CustomerID != uid {
    http.Error(w, "forbidden", http.StatusForbidden); return
  }
  _ = json.NewEncoder(w).Encode(dto.OrderResponse{
    ID: o.ID, CustomerID: o.CustomerID, ItemDesc: o.ItemDesc, Status: string(o.Status), Cancelled: o.Cancelled,
  })
}

func (h *Handlers) ListMyOrders(w http.ResponseWriter, r *http.Request) {
  uid, ok := userIDFromCtx(r); if !ok { http.Error(w, "unauthorized", http.StatusUnauthorized); return }
  list, err := h.Orders.ListMine(r.Context(), uid)
  if err != nil { http.Error(w, err.Error(), http.StatusInternalServerError); return }
  _ = json.NewEncoder(w).Encode(list)
}

func (h *Handlers) CancelMyOrder(w http.ResponseWriter, r *http.Request) {
  uid, ok := userIDFromCtx(r); if !ok { http.Error(w, "unauthorized", http.StatusUnauthorized); return }
  id := chi.URLParam(r, "id")
  o, err := h.Orders.Get(r.Context(), id)
  if err != nil { http.Error(w, "not found", http.StatusNotFound); return }
  if o.CustomerID != uid { http.Error(w, "forbidden", http.StatusForbidden); return }
  if err := h.Orders.Cancel(r.Context(), id); err != nil { http.Error(w, err.Error(), http.StatusBadRequest); return }
  w.WriteHeader(http.StatusNoContent)
}
