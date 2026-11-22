package handler

import (
	"context"
	"net/http"
	"strconv"

	"github.com/idflxw0/shell-shop-golang/internal/domain"
)

// catalogService is what the handlers need from the catalog use cases.
type catalogService interface {
	Create(ctx context.Context, in domain.NewProduct) (domain.Product, error)
	GetByBusinessID(ctx context.Context, businessID string) (domain.Product, error)
	Search(ctx context.Context, q domain.ProductSearch) ([]domain.Product, error)
}

// CatalogHandler serves the /products and /admin/products endpoints.
type CatalogHandler struct {
	catalog catalogService
}

// NewCatalogHandler builds a CatalogHandler around a catalog service.
func NewCatalogHandler(catalog catalogService) *CatalogHandler {
	return &CatalogHandler{catalog: catalog}
}

// CreateProduct handles POST /admin/products. It must be wrapped in RequireAuth and RequireAdmin.
func (h *CatalogHandler) CreateProduct(w http.ResponseWriter, r *http.Request) {
	var req createProductRequest
	if err := readJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	p, err := h.catalog.Create(r.Context(), domain.NewProduct{
		Name: req.Name, Description: req.Description, Category: req.Category, PriceHTCents: req.PriceHTCents,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, toProductResponse(p))
}

// GetProduct handles GET /products/{business_id}.
func (h *CatalogHandler) GetProduct(w http.ResponseWriter, r *http.Request) {
	p, err := h.catalog.GetByBusinessID(r.Context(), r.PathValue("business_id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toProductResponse(p))
}

// SearchProducts handles GET /products/search?q=&category=&min_price=&max_price=.
func (h *CatalogHandler) SearchProducts(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	minPrice, err := optionalInt64(query.Get("min_price"))
	if err != nil {
		writeErr(w, http.StatusBadRequest, "min_price must be an integer number of cents")
		return
	}
	maxPrice, err := optionalInt64(query.Get("max_price"))
	if err != nil {
		writeErr(w, http.StatusBadRequest, "max_price must be an integer number of cents")
		return
	}

	products, err := h.catalog.Search(r.Context(), domain.ProductSearch{
		Q: query.Get("q"), Category: query.Get("category"), MinPriceTTC: minPrice, MaxPriceTTC: maxPrice,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}

	out := make([]productResponse, 0, len(products)) // [] and not null when nothing matches
	for _, p := range products {
		out = append(out, toProductResponse(p))
	}
	writeJSON(w, http.StatusOK, searchResponse{Products: out})
}

// optionalInt64 parses an optional integer query parameter: "" means absent (nil).
func optionalInt64(raw string) (*int64, error) {
	if raw == "" {
		return nil, nil
	}
	v, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		return nil, err
	}
	return &v, nil
}
