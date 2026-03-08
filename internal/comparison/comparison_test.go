package comparison

import (
	"reflect"
	"testing"

	"github.com/publio/meli-desafio/internal/model"
)

func TestInvalidFields(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		fields []string
		want   []string
	}{
		{
			name:   "valid fixed and dynamic fields",
			fields: []string{"id", "name", "price", "category", "image", "url", "description", "rating", "specs.memory", "specs.battery"},
			want:   []string{},
		},
		{
			name:   "invalid empty and empty specs key",
			fields: []string{"", "  ", "specs.", " specs. "},
			want:   []string{"", "  ", "specs.", " specs. "},
		},
		{
			name:   "unknown field is invalid",
			fields: []string{"battery_capacity"},
			want:   []string{"battery_capacity"},
		},
		{
			name:   "spec without prefix is invalid",
			fields: []string{"memory", "color"},
			want:   []string{"memory", "color"},
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := InvalidFields(tt.fields)
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("InvalidFields() = %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestFilterProductFields(t *testing.T) {
	t.Parallel()

	product := model.Product{
		ID:          "phone-1",
		Name:        "Acme X1",
		Price:       699,
		Category:    "smartphone",
		Image:       "https://cdn.example/phone-1.png",
		URL:         "https://shop.example/phone-1",
		Description: "Entry level 5G smartphone",
		Rating:      4.4,
		Specs: model.Specs{
			"memory": "8GB",
			"color":  "Black",
		},
	}

	got := FilterProductFields(product, []string{
		"id",
		"name",
		"price",
		"category",
		"image",
		"url",
		"description",
		"rating",
		"specs.memory",
		"specs.color",
		"specs.battery", // spec that doesn't exist in product
		"specs.",        // invalid, should be skipped
		" ",             // empty, should be skipped
	})

	want := map[string]any{
		"id":          "phone-1",
		"name":        "Acme X1",
		"price":       699.0,
		"category":    "smartphone",
		"image":       "https://cdn.example/phone-1.png",
		"url":         "https://shop.example/phone-1",
		"description": "Entry level 5G smartphone",
		"rating":      4.4,
		"memory":      "8GB",
		"color":       "Black",
		"battery":     nil, // spec requested but not present
	}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("FilterProductFields() = %#v, want %#v", got, want)
	}
}

func TestProjectProducts(t *testing.T) {
	t.Parallel()

	products := []model.Product{
		{
			ID:       "phone-1",
			Name:     "Acme X1",
			Price:    699,
			Category: "smartphone",
			Specs: model.Specs{
				"memory": "8GB",
			},
		},
		{
			ID:       "speaker-1",
			Name:     "Boom Mini",
			Price:    149,
			Category: "speaker",
			Specs:    model.Specs{},
		},
	}

	got := ProjectProducts(products, []string{"name", "specs.memory"})
	if len(got) != 2 {
		t.Fatalf("ProjectProducts() returned %d products, want 2", len(got))
	}

	if got[0]["memory"] != "8GB" {
		t.Fatalf("first product memory = %#v, want %#v", got[0]["memory"], "8GB")
	}
	if got[1]["memory"] != nil {
		t.Fatalf("second product memory = %#v, want nil", got[1]["memory"])
	}
}
