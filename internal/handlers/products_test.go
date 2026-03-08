package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/publio/meli-desafio/internal/model"
)

type fakeProductService struct {
	listProductsFn      func(ctx context.Context) ([]model.Product, error)
	findProductsByIDsFn func(ctx context.Context, ids []string) ([]model.Product, []string, error)
}

func (f fakeProductService) ListProducts(ctx context.Context) ([]model.Product, error) {
	if f.listProductsFn == nil {
		return nil, nil
	}
	return f.listProductsFn(ctx)
}

func (f fakeProductService) FindProductsByIDs(ctx context.Context, ids []string) ([]model.Product, []string, error) {
	if f.findProductsByIDsFn == nil {
		return nil, nil, nil
	}
	return f.findProductsByIDsFn(ctx, ids)
}

func newTestRouter(svc ProductService) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	NewProductsHandler(svc).RegisterRoutes(r)
	return r
}

func TestListItemsOK(t *testing.T) {
	t.Parallel()

	svc := fakeProductService{
		listProductsFn: func(_ context.Context) ([]model.Product, error) {
			return []model.Product{
				{
					ID:          "phone-1",
					Name:        "Acme X1",
					Price:       699,
					Category:    "smartphone",
					Image:       "https://cdn.example/phone-1.png",
					URL:         "https://shop.example/phone-1",
					Description: "Entry level 5G smartphone",
					Rating:      4.4,
				},
			}, nil
		},
	}

	req := httptest.NewRequest(http.MethodGet, "/items", nil)
	rec := httptest.NewRecorder()
	newTestRouter(svc).ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	var got []map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("items len = %d, want 1", len(got))
	}
	if got[0]["id"] != "phone-1" {
		t.Fatalf("first item id = %#v, want %#v", got[0]["id"], "phone-1")
	}
	if got[0]["image"] != "https://cdn.example/phone-1.png" {
		t.Fatalf("first item image = %#v, want %#v", got[0]["image"], "https://cdn.example/phone-1.png")
	}
}

func TestListItemsInternalError(t *testing.T) {
	t.Parallel()

	svc := fakeProductService{
		listProductsFn: func(_ context.Context) ([]model.Product, error) {
			return nil, errors.New("db unavailable")
		},
	}

	req := httptest.NewRequest(http.MethodGet, "/items", nil)
	rec := httptest.NewRecorder()
	newTestRouter(svc).ServeHTTP(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
	}

	var got map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	if got["error"] != "internal error" {
		t.Fatalf("error message = %q, want %q", got["error"], "internal error")
	}
}

func TestCompareItemsValidationErrors(t *testing.T) {
	t.Parallel()

	r := newTestRouter(fakeProductService{})

	tests := []struct {
		name string
		url  string
		want int
	}{
		{
			name: "requires at least two ids",
			url:  "/items/compare?ids=phone-1&fields=name",
			want: http.StatusBadRequest,
		},
		{
			name: "requires at least one field",
			url:  "/items/compare?ids=phone-1&ids=phone-2",
			want: http.StatusBadRequest,
		},
		{
			name: "rejects invalid field specs dot",
			url:  "/items/compare?ids=phone-1&ids=phone-2&fields=specs.",
			want: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			req := httptest.NewRequest(http.MethodGet, tt.url, nil)
			rec := httptest.NewRecorder()
			r.ServeHTTP(rec, req)

			if rec.Code != tt.want {
				t.Fatalf("status = %d, want %d", rec.Code, tt.want)
			}
		})
	}
}

func TestCompareItemsNotFound(t *testing.T) {
	t.Parallel()

	svc := fakeProductService{
		findProductsByIDsFn: func(_ context.Context, _ []string) ([]model.Product, []string, error) {
			return []model.Product{
				{ID: "phone-1", Name: "Acme X1", Price: 699, Category: "smartphone", Description: "Entry level 5G smartphone", Rating: 4.4},
			}, []string{"missing-1"}, nil
		},
	}

	req := httptest.NewRequest(http.MethodGet, "/items/compare?ids=phone-1&ids=missing-1&fields=name", nil)
	rec := httptest.NewRecorder()
	newTestRouter(svc).ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusNotFound)
	}

	var got struct {
		Error   string   `json:"error"`
		Missing []string `json:"missing"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}

	if got.Error != "not enough valid products to compare" {
		t.Fatalf("error = %q, want %q", got.Error, "not enough valid products to compare")
	}
	if !reflect.DeepEqual(got.Missing, []string{"missing-1"}) {
		t.Fatalf("missing = %#v, want %#v", got.Missing, []string{"missing-1"})
	}
}

func TestCompareItemsOK(t *testing.T) {
	t.Parallel()

	var capturedIDs []string
	svc := fakeProductService{
		findProductsByIDsFn: func(_ context.Context, ids []string) ([]model.Product, []string, error) {
			capturedIDs = append([]string(nil), ids...)
			return []model.Product{
				{
					ID:          "phone-1",
					Name:        "Acme X1",
					Price:       699,
					Category:    "smartphone",
					Description: "Entry level 5G smartphone",
					Rating:      4.4,
					Specs:       model.Specs{"memory": "8GB"},
				},
				{
					ID:          "phone-2",
					Name:        "Acme X2",
					Price:       999,
					Category:    "smartphone",
					Description: "Flagship smartphone",
					Rating:      4.7,
					Specs:       model.Specs{},
				},
			}, []string{}, nil
		},
	}

	q := url.Values{}
	q.Add("ids", "phone-1")
	q.Add("ids", "phone-2")
	q.Add("fields", "name")
	q.Add("fields", "description")
	q.Add("fields", "rating")
	q.Add("fields", "specs.memory")

	req := httptest.NewRequest(http.MethodGet, "/items/compare?"+q.Encode(), nil)
	rec := httptest.NewRecorder()
	newTestRouter(svc).ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	if !reflect.DeepEqual(capturedIDs, []string{"phone-1", "phone-2"}) {
		t.Fatalf("captured ids = %#v, want %#v", capturedIDs, []string{"phone-1", "phone-2"})
	}

	var got struct {
		Fields   []string         `json:"fields"`
		Products []map[string]any `json:"products"`
		Missing  []string         `json:"missing"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}

	if !reflect.DeepEqual(got.Fields, []string{"name", "description", "rating", "specs.memory"}) {
		t.Fatalf("fields = %#v, want %#v", got.Fields, []string{"name", "description", "rating", "specs.memory"})
	}
	if len(got.Products) != 2 {
		t.Fatalf("products len = %d, want 2", len(got.Products))
	}

	if got.Products[0]["id"] != "phone-1" || got.Products[0]["name"] != "Acme X1" || got.Products[0]["description"] != "Entry level 5G smartphone" || got.Products[0]["rating"] != 4.4 || got.Products[0]["memory"] != "8GB" {
		t.Fatalf("first projected product = %#v", got.Products[0])
	}
	if got.Products[1]["id"] != "phone-2" || got.Products[1]["name"] != "Acme X2" || got.Products[1]["description"] != "Flagship smartphone" || got.Products[1]["rating"] != 4.7 || got.Products[1]["memory"] != nil {
		t.Fatalf("second projected product = %#v", got.Products[1])
	}
}
