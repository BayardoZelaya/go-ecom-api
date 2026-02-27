package products

import (
	"context"

	repo "github.com/BayardoZelaya/go-ecom-api/internal/adapters/postgresql/sqlc"
)

type Service interface {
	ListProducts(ctx context.Context) ([]repo.Product, error)
	FindProductByID(ctx context.Context, id int64) (repo.Product, error)
	CreateProduct(ctx context.Context, arg repo.CreateProductParams) error
	FindProductByName(ctx context.Context, name string) (repo.Product, error)
}

type svc struct {
	//repository
	repo repo.Querier
}

func NewService(repo repo.Querier) Service {
	return &svc{
		repo: repo,
	}
}

func (s *svc) ListProducts(ctx context.Context) ([]repo.Product, error) {
	return s.repo.ListProducts(ctx)
}

func (s *svc) FindProductByID(ctx context.Context, id int64) (repo.Product, error) {
	return s.repo.FindProductByID(ctx, id)
}

func (s *svc) FindProductByName(ctx context.Context, name string) (repo.Product, error) {
	return s.repo.FindProductByName(ctx, name)
}

func (s *svc) CreateProduct(ctx context.Context, arg repo.CreateProductParams) error {
	return s.repo.CreateProduct(ctx, arg)
}
