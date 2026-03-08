package handlers

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/publio/meli-desafio/internal/comparison"
	"github.com/publio/meli-desafio/internal/model"
	"github.com/publio/meli-desafio/internal/service"
)

// ProductService defines the interface for product operations
type ProductService interface {
	ListProducts(ctx context.Context) ([]model.Product, error)
	FindProductsByIDs(ctx context.Context, ids []string) ([]model.Product, []string, error)
}

// ProductsHandler handles HTTP requests for products
type ProductsHandler struct {
	service ProductService
}

// NewProductsHandler creates a new ProductsHandler
func NewProductsHandler(service ProductService) *ProductsHandler {
	return &ProductsHandler{service: service}
}

// RegisterRoutes registers all product routes
func (h *ProductsHandler) RegisterRoutes(router gin.IRouter) {
	router.GET("/items", h.listItems)
	router.GET("/items/compare", h.compareItems)
}

func (h *ProductsHandler) listItems(c *gin.Context) {
	products, err := h.service.ListProducts(c.Request.Context())
	if err != nil {
		h.handleServiceError(c, err)
		return
	}

	c.JSON(http.StatusOK, products)
}

// handleServiceError converts service errors to HTTP responses
func (h *ProductsHandler) handleServiceError(c *gin.Context, err error) {
	if svcErr, ok := service.IsServiceError(err); ok {
		switch svcErr.Code {
		case service.ErrUnavailable:
			c.JSON(http.StatusServiceUnavailable, map[string]string{"error": svcErr.Message})
		case service.ErrNotFound:
			c.JSON(http.StatusNotFound, map[string]string{"error": svcErr.Message})
		default:
			c.JSON(http.StatusInternalServerError, map[string]string{"error": svcErr.Message})
		}
		return
	}
	c.JSON(http.StatusInternalServerError, map[string]string{"error": "internal error"})
}

const maxCompareIDs = 20

func (h *ProductsHandler) compareItems(c *gin.Context) {
	var req comparison.Request
	if err := c.ShouldBindQuery(&req); err != nil {
		writeError(c, http.StatusBadRequest, "invalid query parameters")
		return
	}

	if len(req.IDs) < 2 {
		writeError(c, http.StatusBadRequest, "provide at least two ids: /items/compare?ids=id1&ids=id2")
		return
	}

	if len(req.IDs) > maxCompareIDs {
		writeError(c, http.StatusBadRequest, "too many ids, maximum is 20")
		return
	}

	if len(req.Fields) == 0 {
		writeError(c, http.StatusBadRequest, "provide at least one field: /items/compare?ids=id1&ids=id2&fields=price&fields=color")
		return
	}
	if invalid := comparison.InvalidFields(req.Fields); len(invalid) > 0 {
		c.JSON(http.StatusBadRequest, map[string]any{
			"error":          "invalid fields",
			"invalid_fields": invalid,
		})
		return
	}

	products, missing, err := h.service.FindProductsByIDs(c.Request.Context(), req.IDs)
	if err != nil {
		h.handleServiceError(c, err)
		return
	}

	if len(products) < 2 {
		c.JSON(http.StatusNotFound, map[string]any{
			"error":   "not enough valid products to compare",
			"missing": missing,
		})
		return
	}

	c.JSON(http.StatusOK, map[string]any{
		"fields":   req.Fields,
		"products": comparison.ProjectProducts(products, req.Fields),
		"missing":  missing,
	})
}

func writeError(c *gin.Context, status int, msg string) {
	c.JSON(status, map[string]string{"error": msg})
}
