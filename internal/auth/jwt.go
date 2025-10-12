// internal/auth/jwt.go
package auth

import (
  "time"
  "github.com/golang-jwt/jwt/v5"
)

type Claims struct {
  UserID string `json:"uid"`
  Role   string `json:"role"`
  jwt.RegisteredClaims
}

func Sign(userID, role, secret string, ttl time.Duration) (string, error) {
  c := Claims{
    UserID: userID,
    Role:   role,
    RegisteredClaims: jwt.RegisteredClaims{
      ExpiresAt: jwt.NewNumericDate(time.Now().Add(ttl)),
      IssuedAt:  jwt.NewNumericDate(time.Now()),
    },
  }
  token := jwt.NewWithClaims(jwt.SigningMethodHS256, c)
  return token.SignedString([]byte(secret))
}

func Parse(tokenStr, secret string) (*Claims, error) {
  token, err := jwt.ParseWithClaims(tokenStr, &Claims{}, func(t *jwt.Token) (interface{}, error) {
    return []byte(secret), nil
  })
  if err != nil { return nil, err }
  if c, ok := token.Claims.(*Claims); ok && token.Valid { return c, nil }
  return nil, jwt.ErrTokenInvalidClaims
}
