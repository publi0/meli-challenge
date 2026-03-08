package service

import (
	"context"
	"database/sql"
	"errors"
	"slices"
	"time"

	"github.com/publio/meli-desafio/internal/model"
	"github.com/publio/meli-desafio/internal/repository"
)

// ProductService defines the interface for product operations
type ProductService interface {
	ListProducts(ctx context.Context) ([]model.Product, error)
	FindProductsByIDs(ctx context.Context, ids []string) ([]model.Product, []string, error)
}

// Product implements ProductService using repository queries
type Product struct {
	queries      *repository.Queries
	queryTimeout time.Duration
}

// NewProduct creates a new Product service
func NewProduct(queries *repository.Queries, queryTimeout time.Duration) *Product {
	return &Product{
		queries:      queries,
		queryTimeout: queryTimeout,
	}
}

// ListProducts returns all products from the database
func (s *Product) ListProducts(ctx context.Context) ([]model.Product, error) {
	ctx, cancel := context.WithTimeout(ctx, s.queryTimeout)
	defer cancel()

	rows, err := s.queries.ListProducts(ctx)
	if err != nil {
		if errors.Is(err, sql.ErrConnDone) || errors.Is(err, sql.ErrTxDone) {
			return nil, NewUnavailableError("database connection lost", err)
		}
		return nil, NewInternalError("failed to list products", err)
	}

	return slices.Collect(func(yield func(model.Product) bool) {
		for _, row := range rows {
			if !yield(rowToProduct(row)) {
				return
			}
		}
	}), nil
}

// FindProductsByIDs returns products by their IDs and a list of missing IDs
func (s *Product) FindProductsByIDs(ctx context.Context, ids []string) ([]model.Product, []string, error) {
	if len(ids) == 0 {
		return []model.Product{}, []string{}, nil
	}

	ctx, cancel := context.WithTimeout(ctx, s.queryTimeout)
	defer cancel()

	rows, err := s.queries.GetProductsByIDs(ctx, ids)
	if err != nil {
		if errors.Is(err, sql.ErrConnDone) || errors.Is(err, sql.ErrTxDone) {
			return nil, nil, NewUnavailableError("database connection lost", err)
		}
		return nil, nil, NewInternalError("failed to find products", err)
	}

	foundByID := make(map[string]model.Product, len(rows))
	for _, row := range rows {
		product := rowToProduct(row)
		foundByID[product.ID] = product
	}

	products := slices.Collect(func(yield func(model.Product) bool) {
		for _, id := range ids {
			if product, ok := foundByID[id]; ok {
				if !yield(product) {
					return
				}
			}
		}
	})

	missing := slices.Collect(func(yield func(string) bool) {
		for _, id := range ids {
			if _, ok := foundByID[id]; !ok {
				if !yield(id) {
					return
				}
			}
		}
	})

	return products, missing, nil
}

func rowToProduct(row repository.Item) model.Product {
	return model.Product{
		ID:          row.ID,
		Name:        row.Name,
		Price:       row.Price,
		Category:    row.Category,
		Image:       row.Image,
		URL:         row.Url,
		Description: row.Description,
		Rating:      row.Rating,
		Specs:       row.Specs,
	}
}
