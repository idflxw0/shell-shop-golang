package handler

import "github.com/idflxw0/shell-shop-golang/internal/domain"

// addItemRequest is the body of POST /cart/items.
type addItemRequest struct {
	ProductID int64 `json:"product_id"`
	Qty       int   `json:"qty"`
}

// setQtyRequest is the body of PATCH /cart/items/{product_id}.
type setQtyRequest struct {
	Qty int `json:"qty"`
}

// cartItemResponse is one line of the Cart of the API contract.
type cartItemResponse struct {
	ProductID    int64  `json:"product_id"`
	BusinessID   string `json:"business_id"`
	Name         string `json:"name"`
	UnitTTCCents int64  `json:"unit_ttc_cents"`
	Qty          int    `json:"qty"`
	LineTTCCents int64  `json:"line_ttc_cents"`
}

// cartResponse is the Cart of the API contract. The total is always recomputed, never stored.
type cartResponse struct {
	BusinessID    string             `json:"business_id"`
	Items         []cartItemResponse `json:"items"`
	TotalTTCCents int64              `json:"total_ttc_cents"`
}

func toCartResponse(c domain.Cart) cartResponse {
	items := make([]cartItemResponse, 0, len(c.Items)) // [] and not null when the cart is empty
	for _, it := range c.Items {
		items = append(items, cartItemResponse{
			ProductID: it.ProductID, BusinessID: it.ProductBusinessID, Name: it.Name,
			UnitTTCCents: it.UnitTTCCents, Qty: it.Qty, LineTTCCents: it.LineTTC(),
		})
	}
	return cartResponse{BusinessID: c.BusinessID, Items: items, TotalTTCCents: c.TotalTTC()}
}
