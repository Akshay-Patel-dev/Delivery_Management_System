// internal/http/dto/auth_dto.go
package dto
type RegisterRequest struct {
  Email    string `json:"email" validate:"required,email"`
  Password string `json:"password" validate:"required,min=8"`
  Role     string `json:"role" validate:"required,oneof=customer admin"`
}
type LoginRequest struct {
  Email    string `json:"email" validate:"required,email"`
  Password string `json:"password" validate:"required"`
}
type LoginResponse struct {
  Token string `json:"token"`
}
