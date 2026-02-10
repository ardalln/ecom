package orders

import (
	"context"
	repo "first/internal/adapters/postgresql/sqlc"
)

type orderItem struct {
	ProductId int64 `json:"product_id"`
	Quantity  int32 `json:"quantity"`
}

type CreateOrderParams struct {
	CustemerId int64       `json:"customer_id"`
	Items      []orderItem `json:"items"`
}

type Service interface {
	PlaceOrder(ctx context.Context, tempOrder CreateOrderParams) (repo.Order, error)
}
