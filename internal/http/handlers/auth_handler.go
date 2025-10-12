// internal/http/handlers/auth_handler.go
package handlers

import (
	"encoding/json"
	"net/http"
	"context"
	"dms/internal/domain"
	"dms/internal/http/dto"
)

type UserService interface {
	Register(ctx context.Context, email, password string, role domain.Role) (*domain.User, error)
	Login(ctx context.Context, email, password string) (string, error)
}

type Handlers struct {
	Users  UserService
	Orders interface {
		Create(ctx context.Context, customerID, item string) (*domain.Order, error)
		Get(ctx context.Context, id string) (*domain.Order, error)
		ListMine(ctx context.Context, cid string) ([]domain.Order, error)
		ListAll(ctx context.Context, limit int) ([]domain.Order, error)
		Cancel(ctx context.Context, oid string) error
	}
}

func (h *Handlers) Register(w http.ResponseWriter, r *http.Request) {
	var in dto.RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		http.Error(w, "invalid body", http.StatusBadRequest)
		return
	}
	u, err := h.Users.Register(r.Context(), in.Email, in.Password, domain.Role(in.Role))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	_ = json.NewEncoder(w).Encode(map[string]any{"id": u.ID})
}

func (h *Handlers) Login(w http.ResponseWriter, r *http.Request) {
	var in dto.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		http.Error(w, "invalid body", http.StatusBadRequest)
		return
	}
	tok, err := h.Users.Login(r.Context(), in.Email, in.Password)
	if err != nil {
		http.Error(w, "invalid credentials", http.StatusUnauthorized)
		return
	}
	_ = json.NewEncoder(w).Encode(dto.LoginResponse{Token: tok})
}