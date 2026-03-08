package comparison

import (
	"slices"
	"strings"

	"github.com/publio/meli-desafio/internal/model"
)

// Request represents a product comparison request
type Request struct {
	IDs    []string `form:"ids"`
	Fields []string `form:"fields"`
}

// ValidFields defines all allowed product fields
var ValidFields = map[string]bool{
	"id":          true,
	"name":        true,
	"price":       true,
	"category":    true,
	"image":       true,
	"url":         true,
	"description": true,
	"rating":      true,
}

// IsValidField checks if a field is valid (either a known field or a specs.* field)
func IsValidField(field string) bool {
	if ValidFields[field] {
		return true
	}
	specKey, ok := strings.CutPrefix(field, "specs.")
	return ok && specKey != ""
}

// InvalidFields returns a list of invalid field names
func InvalidFields(fields []string) []string {
	invalid := slices.Collect(func(yield func(string) bool) {
		for _, raw := range fields {
			field := strings.TrimSpace(raw)
			if field == "" || !IsValidField(field) {
				if !yield(raw) {
					return
				}
			}
		}
	})
	if invalid == nil {
		return []string{}
	}
	return invalid
}

// ProjectProducts projects the specified fields from all products
func ProjectProducts(products []model.Product, fields []string) []map[string]any {
	return slices.Collect(func(yield func(map[string]any) bool) {
		for _, product := range products {
			if !yield(FilterProductFields(product, fields)) {
				return
			}
		}
	})
}

// FilterProductFields filters a product to only include the requested fields
func FilterProductFields(product model.Product, requestedFields []string) map[string]any {
	out := map[string]any{"id": product.ID}

	for _, rawField := range requestedFields {
		field := strings.TrimSpace(rawField)
		if field == "" || field == "id" {
			continue
		}

		// Skip invalid fields (should have been caught by validation, but defensive)
		if !IsValidField(field) {
			continue
		}

		switch field {
		case "name":
			out["name"] = product.Name
		case "price":
			out["price"] = product.Price
		case "category":
			out["category"] = product.Category
		case "image":
			out["image"] = product.Image
		case "url":
			out["url"] = product.URL
		case "description":
			out["description"] = product.Description
		case "rating":
			out["rating"] = product.Rating
		default:
			specKey, _ := strings.CutPrefix(field, "specs.")
			if value, ok := product.Specs[specKey]; ok {
				out[specKey] = value
				continue
			}

			// Spec exists in request but product doesn't have it - return null for comparison grids
			out[specKey] = nil
		}
	}

	return out
}

