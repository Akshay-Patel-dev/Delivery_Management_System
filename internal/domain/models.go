// internal/domain/models.go
package domain

import "time"

type User struct {
	ID           string    `db:"id"`
	Email        string    `db:"email"`
	PasswordHash string    `db:"password_hash"`
	Role         Role      `db:"role"`
	CreatedAt    time.Time `db:"created_at"`
}

type Order struct {
	ID         string       `db:"id"`
	CustomerID string       `db:"customer_id"`
	ItemDesc   string       `db:"item_desc"`
	Status     OrderStatus  `db:"status"`
	Cancelled  bool         `db:"cancelled"`
	CreatedAt  time.Time    `db:"created_at"`
	UpdatedAt  time.Time    `db:"updated_at"`
}
