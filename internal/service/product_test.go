package service

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/publio/meli-desafio/internal/repository"
	_ "modernc.org/sqlite"
)

func newTestProductService(t *testing.T) (*Product, *sql.DB) {
	t.Helper()

	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	db.SetMaxOpenConns(1)

	if _, err := db.Exec(`
		CREATE TABLE items (
			id TEXT PRIMARY KEY,
			name TEXT NOT NULL,
			price REAL NOT NULL,
			category TEXT NOT NULL,
			image TEXT NOT NULL,
			url TEXT NOT NULL,
			description TEXT NOT NULL,
			rating REAL NOT NULL CHECK (rating >= 0 AND rating <= 5),
			specs TEXT NOT NULL CHECK (json_valid(specs))
		);
	`); err != nil {
		_ = db.Close()
		t.Fatalf("create schema: %v", err)
	}

	if _, err := db.Exec(`
		INSERT INTO items (id, name, price, category, image, url, description, rating, specs) VALUES
			('phone-1', 'Acme X1', 699, 'smartphone', 'https://cdn.example/phone-1.png', 'https://shop.example/phone-1', 'Entry level 5G smartphone', 4.4, '{"memory":"8GB","color":"Black"}'),
			('phone-2', 'Acme X2', 999, 'smartphone', 'https://cdn.example/phone-2.png', 'https://shop.example/phone-2', 'Flagship smartphone', 4.7, '{"memory":"12GB","color":"Blue"}'),
			('speaker-1', 'Boom Mini', 149, 'speaker', 'https://cdn.example/speaker-1.png', 'https://shop.example/speaker-1', 'Portable bluetooth speaker', 4.2, '{"color":"Gray"}');
	`); err != nil {
		_ = db.Close()
		t.Fatalf("seed data: %v", err)
	}

	queries := repository.New(db)
	svc := NewProduct(queries, 5*time.Second)
	t.Cleanup(func() {
		_ = db.Close()
	})

	return svc, db
}

func TestFindProductsByIDsPreservesOrderAndMissing(t *testing.T) {
	t.Parallel()

	svc, _ := newTestProductService(t)

	products, missing, err := svc.FindProductsByIDs(
		context.Background(),
		[]string{"phone-2", "missing-1", "phone-1"},
	)
	if err != nil {
		t.Fatalf("FindProductsByIDs() error = %v", err)
	}

	if len(products) != 2 {
		t.Fatalf("products len = %d, want 2", len(products))
	}
	if products[0].ID != "phone-2" || products[1].ID != "phone-1" {
		t.Fatalf("product order = [%s, %s], want [phone-2, phone-1]", products[0].ID, products[1].ID)
	}
	if len(missing) != 1 || missing[0] != "missing-1" {
		t.Fatalf("missing = %#v, want %#v", missing, []string{"missing-1"})
	}
}

func TestFindProductsByIDsEmptyInput(t *testing.T) {
	t.Parallel()

	svc, _ := newTestProductService(t)

	products, missing, err := svc.FindProductsByIDs(context.Background(), []string{})
	if err != nil {
		t.Fatalf("FindProductsByIDs() error = %v", err)
	}
	if len(products) != 0 {
		t.Fatalf("products len = %d, want 0", len(products))
	}
	if len(missing) != 0 {
		t.Fatalf("missing len = %d, want 0", len(missing))
	}
}

func TestListProductsMapsNewFieldsAndDecodesSpecs(t *testing.T) {
	t.Parallel()

	svc, _ := newTestProductService(t)

	products, err := svc.ListProducts(context.Background())
	if err != nil {
		t.Fatalf("ListProducts() error = %v", err)
	}

	if len(products) != 3 {
		t.Fatalf("products len = %d, want 3", len(products))
	}

	var phone1Found bool
	for _, p := range products {
		if p.ID != "phone-1" {
			continue
		}
		phone1Found = true
		if p.Image != "https://cdn.example/phone-1.png" {
			t.Fatalf("phone-1 image = %q, want %q", p.Image, "https://cdn.example/phone-1.png")
		}
		if p.URL != "https://shop.example/phone-1" {
			t.Fatalf("phone-1 url = %q, want %q", p.URL, "https://shop.example/phone-1")
		}
		if p.Description != "Entry level 5G smartphone" {
			t.Fatalf("phone-1 description = %q, want %q", p.Description, "Entry level 5G smartphone")
		}
		if p.Rating != 4.4 {
			t.Fatalf("phone-1 rating = %v, want %v", p.Rating, 4.4)
		}
		if p.Specs["memory"] != "8GB" {
			t.Fatalf("phone-1 memory = %q, want %q", p.Specs["memory"], "8GB")
		}
	}

	if !phone1Found {
		t.Fatalf("phone-1 not found in listed products")
	}
}

func TestListProductsReturnsServiceError(t *testing.T) {
	t.Parallel()

	svc, db := newTestProductService(t)
	if err := db.Close(); err != nil {
		t.Fatalf("Close() error = %v", err)
	}

	_, err := svc.ListProducts(context.Background())
	if err == nil {
		t.Fatalf("ListProducts() error = nil, want error")
	}

	svcErr, ok := IsServiceError(err)
	if !ok {
		t.Fatalf("error should be ServiceError, got %T", err)
	}
	if svcErr.Code != ErrInternal && svcErr.Code != ErrUnavailable {
		t.Fatalf("error code = %q, want INTERNAL_ERROR or SERVICE_UNAVAILABLE", svcErr.Code)
	}
}
