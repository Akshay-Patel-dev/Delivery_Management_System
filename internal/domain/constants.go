// internal/domain/constants.go
package domain

type Role string
const (
  RoleCustomer Role = "customer"
  RoleAdmin    Role = "admin"
)

type OrderStatus string
const (
  StatusCreated    OrderStatus = "created"
  StatusDispatched OrderStatus = "dispatched"
  StatusInTransit  OrderStatus = "in_transit"
  StatusDelivered  OrderStatus = "delivered"
)

var StatusSequence = []OrderStatus{
  StatusCreated, StatusDispatched, StatusInTransit, StatusDelivered,
}
