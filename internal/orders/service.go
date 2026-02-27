package orders

import (
	"context"
	"fmt"

	repo "github.com/BayardoZelaya/go-ecom-api/internal/adapters/postgresql/sqlc"
	"github.com/jackc/pgx/v5"
)

type Service interface {
	PlaceOrder(ctx context.Context, tempOrder createOrderParams) (repo.Order, error)
}

type svc struct {
	//repository
	repo *repo.Queries
	db   *pgx.Conn
}

func NewService(repo *repo.Queries, db *pgx.Conn) Service {
	return &svc{
		repo: repo,
		db:   db,
	}
}

func (s *svc) PlaceOrder(ctx context.Context, tempOrder createOrderParams) (repo.Order, error) {
	if tempOrder.CustomerID <= 0 {
		return repo.Order{}, fmt.Errorf("customer ID is required")
	}

	if len(tempOrder.Items) == 0 {
		return repo.Order{}, fmt.Errorf("at least one order item is required")
	}

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return repo.Order{}, fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	qtx := s.repo.WithTx(tx)

	// 1. Create an order
	order, err := qtx.PlaceOrder(ctx, tempOrder.CustomerID)
	if err != nil {
		return repo.Order{}, fmt.Errorf("failed to create order: %w", err)
	}
	// 2. look for products if exits
	for _, item := range tempOrder.Items {
		product, err := qtx.FindProductByID(ctx, item.ProductID)
		if err != nil {
			return repo.Order{}, fmt.Errorf("failed to find product: %w", err)
		}

		if product.Quantity < item.Quantity {
			return repo.Order{}, fmt.Errorf("not enough quantity for product ID %d", item.ProductID)
		}
	}
	// 3. create order item
	_, err = qtx.CreateOrderItem(ctx, repo.CreateOrderItemParams{
		OrderID:        order.ID,
		ProductID:      tempOrder.Items[0].ProductID,
		Quantity:       tempOrder.Items[0].Quantity,
		PriceInCenters: tempOrder.Items[0].PriceInCenters,
	})
	if err != nil {
		return repo.Order{}, fmt.Errorf("failed to create order item: %w", err)
	}

	err = tx.Commit(ctx)
	if err != nil {
		return repo.Order{}, fmt.Errorf("failed to commit transaction: %w", err)
	}

	return order, nil

}
