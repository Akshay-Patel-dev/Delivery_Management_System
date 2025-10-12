// internal/http/dto/order_dto.go
package dto
type CreateOrderRequest struct {
  ItemDesc string `json:"item_desc" validate:"required"`
}
type OrderResponse struct {
  ID         string `json:"id"`
  CustomerID string `json:"customer_id"`
  ItemDesc   string `json:"item_desc"`
  Status     string `json:"status"`
  Cancelled  bool   `json:"cancelled"`
}
