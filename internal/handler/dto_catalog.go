package handler

import (
	"time"

	"github.com/idflxw0/shell-shop-golang/internal/domain"
)

// createProductRequest is the body of POST /admin/products.
type createProductRequest struct {
	Name         string `json:"name"`
	Description  string `json:"description"`
	Category     string `json:"category"`
	PriceHTCents int64  `json:"price_ht_cents"`
}

// productResponse is the Product of the API contract.
type productResponse struct {
	ID            int64     `json:"id"`
	BusinessID    string    `json:"business_id"`
	Name          string    `json:"name"`
	Description   string    `json:"description"`
	Category      string    `json:"category"`
	PriceHTCents  int64     `json:"price_ht_cents"`
	PriceTTCCents int64     `json:"price_ttc_cents"`
	CreatedAt     time.Time `json:"created_at"`
}

func toProductResponse(p domain.Product) productResponse {
	return productResponse{
		ID: p.ID, BusinessID: p.BusinessID, Name: p.Name, Description: p.Description, Category: p.Category,
		PriceHTCents: p.PriceHTCents, PriceTTCCents: p.PriceTTCCents, CreatedAt: p.CreatedAt,
	}
}

// searchResponse is returned by GET /products/search.
type searchResponse struct {
	Products []productResponse `json:"products"`
}
