// internal/auth/rbac.go
package auth

import (
  "net/http"
)

func RequireRole(role string, next http.HandlerFunc) http.HandlerFunc {
  return func(w http.ResponseWriter, r *http.Request) {
    v := r.Context().Value(CtxClaims)
    if v == nil { http.Error(w, "unauthorized", http.StatusUnauthorized); return }
    c := v.(*Claims)
    if c.Role != role {
      http.Error(w, "forbidden", http.StatusForbidden)
      return
    }
    next(w, r)
  }
}
