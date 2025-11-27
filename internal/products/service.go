package products

import (
	"context"

	repo "github.com/3idey/ecom/internal/adapters/psql/sqlc"
)

type Service interface {
	ListProducts(ctx context.Context) ([]repo.Product, error)
	FindProductByID(ctx context.Context, id int64) (repo.Product, error)
	AddProduct(ctx context.Context, name string, priceInCents int32) (repo.Product, error)
	UpdateProduct(ctx context.Context, id int64, name string, priceInCents int32) (repo.Product, error)
	DeleteProduct(ctx context.Context, id int64) (repo.Product, error)
}

type svc struct {
	repo repo.Querier
}

func NewService(repo repo.Querier) Service {
	return &svc{repo: repo}
}
func (s *svc) ListProducts(ctx context.Context) ([]repo.Product, error) {
	return s.repo.ListProducts(ctx)
}
func (s *svc) FindProductByID(ctx context.Context, id int64) (repo.Product, error) {
	return s.repo.FindProductByID(ctx, id)
}
func (s *svc) AddProduct(ctx context.Context, name string, priceInCents int32) (repo.Product, error) {
	return s.repo.AddProduct(ctx, repo.AddProductParams{
		Name:         name,
		PriceInCents: priceInCents,
	})
}
func (s *svc) UpdateProduct(ctx context.Context, id int64, name string, priceInCents int32) (repo.Product, error) {
	return s.repo.UpdateProduct(ctx, repo.UpdateProductParams{
		ID:           id,
		Name:         name,
		PriceInCents: priceInCents,
	})
}
func (s *svc) DeleteProduct(ctx context.Context, id int64) (repo.Product, error) {
	return s.repo.DeleteProduct(ctx, id)
}
