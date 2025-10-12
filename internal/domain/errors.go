// internal/domain/errors.go
package domain

import "errors"

var (
  ErrUnauthorized     = errors.New("unauthorized")
  ErrForbidden        = errors.New("forbidden")
  ErrNotFound         = errors.New("not found")
  ErrInvalidState     = errors.New("invalid state")
  ErrAlreadyCancelled = errors.New("already cancelled")
)
