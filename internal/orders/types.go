package orders

import (
	"context"

	repo "github.com/3idey/ecom/internal/adapters/psql/sqlc"
)

type orderItem struct {
	ProductID int64 `json:"productId"`
	Quantity  int32 `json:"quantity"`
}

type createOrderParams struct {
	CustomerID int64       `json:"customerId"`
	Items      []orderItem `json:"items"`
}

type Service interface {
	PlaceOrder(ctx context.Context, tempOrder createOrderParams) (repo.Order, error)
	ListOrders(ctx context.Context) ([]repo.Order, error)
	FindOrderByID(ctx context.Context, id int64) (repo.Order, error)
	DeleteOrder(ctx context.Context, id int64) (repo.Order, error)
}
