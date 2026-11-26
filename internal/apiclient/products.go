package apiclient

import (
	"context"
	"net/url"
	"strconv"
	"time"
)

// Product is an item of the catalog. Prices are in cents.
type Product struct {
	ID            int64     `json:"id"`
	BusinessID    string    `json:"business_id"`
	Name          string    `json:"name"`
	Description   string    `json:"description"`
	Category      string    `json:"category"`
	PriceHTCents  int64     `json:"price_ht_cents"`
	PriceTTCCents int64     `json:"price_ttc_cents"`
	CreatedAt     time.Time `json:"created_at"`
}

// ProductSearch holds the optional criteria of a search; a nil price means no bound.
type ProductSearch struct {
	Q           string
	Category    string
	MinPriceTTC *int64
	MaxPriceTTC *int64
}

// SearchProducts returns the products matching the criteria, ordered by name.
func (c *Client) SearchProducts(ctx context.Context, s ProductSearch) ([]Product, error) {
	query := url.Values{}
	if s.Q != "" {
		query.Set("q", s.Q)
	}
	if s.Category != "" {
		query.Set("category", s.Category)
	}
	if s.MinPriceTTC != nil {
		query.Set("min_price", strconv.FormatInt(*s.MinPriceTTC, 10))
	}
	if s.MaxPriceTTC != nil {
		query.Set("max_price", strconv.FormatInt(*s.MaxPriceTTC, 10))
	}

	path := "/products/search"
	if len(query) > 0 {
		path += "?" + query.Encode()
	}

	var res struct {
		Products []Product `json:"products"`
	}
	if err := c.do(ctx, "GET", path, nil, &res); err != nil {
		return nil, err
	}
	return res.Products, nil
}

// GetProduct returns a product by its PDT- business id.
func (c *Client) GetProduct(ctx context.Context, businessID string) (Product, error) {
	var p Product
	if err := c.do(ctx, "GET", "/products/"+url.PathEscape(businessID), nil, &p); err != nil {
		return Product{}, err
	}
	return p, nil
}
