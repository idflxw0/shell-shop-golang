package handler

import (
	"time"

	"github.com/idflxw0/shell-shop-golang/internal/domain"
)

// registerRequest is the body of the POST /auth/register request.
type registerRequest struct {
	Email     string `json:"email"`
	Password  string `json:"password"`
	Username  string `json:"username"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
}

// registerResponse is returned after a successful registration.
type registerResponse struct {
	UserID int64 `json:"user_id"`
}

// loginRequest is the body of POST /auth/login.
type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// loginResponse is returned after a successful login.
type loginResponse struct {
	Token string `json:"token"`
	Role  string `json:"role"`
}

// confirmRequest is the body of POST /auth/confirm.
type confirmRequest struct {
	Email string `json:"email"`
	Code  string `json:"code"`
}

// emailRequest is the body of POST /auth/confirm/resend and POST /auth/password/forgot.
type emailRequest struct {
	Email string `json:"email"`
}

// resetRequest is the body of POST /auth/password/reset.
type resetRequest struct {
	Email       string `json:"email"`
	Code        string `json:"code"`
	NewPassword string `json:"new_password"`
}

// messageResponse is a small acknowledgement returned by the account endpoints.
type messageResponse struct {
	Message string `json:"message"`
}

// createProductRequest is the body of POST /admin/products.
type createProductRequest struct {
	Name         string `json:"name"`
	Description  string `json:"description"`
	Category     string `json:"category"`
	PriceHTCents int64  `json:"price_ht_cents"`
}

// productResponse is the Product of the API contract.
type productResponse struct {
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
		BusinessID: p.BusinessID, Name: p.Name, Description: p.Description, Category: p.Category,
		PriceHTCents: p.PriceHTCents, PriceTTCCents: p.PriceTTCCents, CreatedAt: p.CreatedAt,
	}
}

// searchResponse is returned by GET /products/search.
type searchResponse struct {
	Products []productResponse `json:"products"`
}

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
