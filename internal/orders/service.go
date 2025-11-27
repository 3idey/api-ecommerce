package orders

import (
	"context"
	"encoding/json"
	"fmt"

	repo "github.com/3idey/ecom/internal/adapters/psql/sqlc"
	"github.com/jackc/pgx/v5"
)

type svc struct {
	repo repo.Querier
	db   *pgx.Conn
}

func NewService(repo repo.Querier, db *pgx.Conn) Service {
	return &svc{repo: repo,
		db: db,
	}
}
func (s *svc) PlaceOrder(ctx context.Context, tempOrder createOrderParams) (repo.Order, error) {
	if tempOrder.CustomerID == 0 {
		return repo.Order{}, fmt.Errorf("customer ID is required ")
	}
	if len(tempOrder.Items) == 0 {
		return repo.Order{}, fmt.Errorf("at least one order item is required")
	}
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return repo.Order{}, err
	}
	defer tx.Rollback(ctx)
	qtx := repo.New(tx)
	order, err := qtx.CreateOrder(ctx, tempOrder.CustomerID)
	if err != nil {
		return repo.Order{}, err
	}
	for _, item := range tempOrder.Items {
		product, err := qtx.FindProductByID(ctx, item.ProductID)
		if err != nil {
			return repo.Order{}, fmt.Errorf("product not found")
		}
		if product.Quantity < item.Quantity {
			return repo.Order{}, fmt.Errorf("insufficient stock for product ID %d", item.ProductID)
		}
		_, err = qtx.CreateOrderItem(ctx, repo.CreateOrderItemParams{
			OrderID:      order.ID,
			ProductID:    item.ProductID,
			Quantity:     item.Quantity,
			PriceInCents: product.PriceInCents,
		})
		if err != nil {
			return repo.Order{}, err
		}
	}
	err = tx.Commit(ctx)
	if err != nil {
		return repo.Order{}, err
	}
	return order, nil
}
func (s *svc) ListOrders(ctx context.Context) ([]repo.Order, error) {
	rows, err := s.repo.ListOrders(ctx)
	if err != nil {
		return nil, err
	}

	// convert []repo.ListOrdersRow to []repo.Order via JSON marshal/unmarshal
	b, err := json.Marshal(rows)
	if err != nil {
		return nil, err
	}
	var orders []repo.Order
	if err := json.Unmarshal(b, &orders); err != nil {
		return nil, err
	}
	return orders, nil
}

func (s *svc) FindOrderByID(ctx context.Context, id int64) (repo.Order, error) {
	return s.repo.FindOrderByID(ctx, id)
}

func (s *svc) DeleteOrder(ctx context.Context, id int64) (repo.Order, error) {
	return s.repo.DeleteOrder(ctx, id)
}
