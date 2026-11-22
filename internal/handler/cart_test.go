package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"github.com/idflxw0/shell-shop-golang/internal/domain"
)

// fakeCart is a scripted stand-in for the cart service.
type fakeCart struct {
	cart  domain.Cart
	err   error
	calls []string
}

func (f *fakeCart) Get(ctx context.Context, userID int64) (domain.Cart, error) {
	f.calls = append(f.calls, fmt.Sprintf("get:%d", userID))
	return f.cart, f.err
}

func (f *fakeCart) AddItem(ctx context.Context, userID, productID int64, qty int) (domain.Cart, error) {
	f.calls = append(f.calls, fmt.Sprintf("add:%d:%d:%d", userID, productID, qty))
	return f.cart, f.err
}

func (f *fakeCart) SetItemQty(ctx context.Context, userID, productID int64, qty int) (domain.Cart, error) {
	f.calls = append(f.calls, fmt.Sprintf("set:%d:%d:%d", userID, productID, qty))
	return f.cart, f.err
}

func (f *fakeCart) RemoveItem(ctx context.Context, userID, productID int64) (domain.Cart, error) {
	f.calls = append(f.calls, fmt.Sprintf("remove:%d:%d", userID, productID))
	return f.cart, f.err
}

var filledCart = domain.Cart{
	ID: 3, UserID: 1, BusinessID: "BSK-1KH8E7",
	Items: []domain.CartItem{
		{ProductID: 5, ProductBusinessID: "PDT-SF8X26", Name: "Keyboard", UnitHTCents: 8333, UnitTTCCents: 10000, Qty: 2},
		{ProductID: 6, ProductBusinessID: "PDT-S9P388", Name: "Monitor arm", UnitHTCents: 6500, UnitTTCCents: 7800, Qty: 1},
	},
}

func TestCartRoutesRequireAuthentication(t *testing.T) {
	routes := []struct{ method, path, body string }{
		{"GET", "/cart", ""},
		{"POST", "/cart/items", `{"product_id":1,"qty":1}`},
		{"PATCH", "/cart/items/1", `{"qty":2}`},
		{"DELETE", "/cart/items/1", ""},
	}
	for _, rt := range routes {
		cart := &fakeCart{}
		rec := newApp(&fakeAuth{}, &fakeCatalog{}, cart).do(t, rt.method, rt.path, rt.body, "")
		if rec.Code != http.StatusUnauthorized || len(cart.calls) != 0 {
			t.Errorf("%s %s: got %d, %d service calls", rt.method, rt.path, rec.Code, len(cart.calls))
		}
	}
}

func TestGetCartShape(t *testing.T) {
	rec := newApp(asClient, &fakeCatalog{}, &fakeCart{cart: filledCart}).do(t, "GET", "/cart", "", "tok")
	if rec.Code != http.StatusOK {
		t.Fatalf("status: got %d", rec.Code)
	}
	var got struct {
		BusinessID string `json:"business_id"`
		Items      []struct {
			ProductID    int64  `json:"product_id"`
			BusinessID   string `json:"business_id"`
			Name         string `json:"name"`
			UnitTTCCents int64  `json:"unit_ttc_cents"`
			Qty          int    `json:"qty"`
			LineTTCCents int64  `json:"line_ttc_cents"`
		} `json:"items"`
		TotalTTCCents int64 `json:"total_ttc_cents"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.BusinessID != "BSK-1KH8E7" || len(got.Items) != 2 {
		t.Fatalf("cart: %+v", got)
	}
	if first := got.Items[0]; first.ProductID != 5 || first.BusinessID != "PDT-SF8X26" || first.UnitTTCCents != 10000 || first.Qty != 2 || first.LineTTCCents != 20000 {
		t.Errorf("first line: %+v", first)
	}
	if got.TotalTTCCents != 20000+7800 {
		t.Errorf("total: got %d, want 27800", got.TotalTTCCents)
	}
}

func TestAnEmptyCartHasAnEmptyItemsList(t *testing.T) {
	rec := newApp(asClient, &fakeCatalog{}, &fakeCart{cart: domain.Cart{BusinessID: "BSK-EMPTY0"}}).do(t, "GET", "/cart", "", "tok")
	var got map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	items, ok := got["items"].([]any)
	if !ok || len(items) != 0 || got["total_ttc_cents"] != float64(0) {
		t.Errorf("an empty cart must have items [] and total 0: %v", got)
	}
}

func TestCartMutationsCallTheServiceForTheCurrentUser(t *testing.T) {
	tests := []struct {
		name, method, path, body, want string
	}{
		{"add", "POST", "/cart/items", `{"product_id":5,"qty":2}`, "add:1:5:2"},
		{"set quantity", "PATCH", "/cart/items/5", `{"qty":4}`, "set:1:5:4"},
		{"set quantity to 0", "PATCH", "/cart/items/5", `{"qty":0}`, "set:1:5:0"},
		{"remove", "DELETE", "/cart/items/5", "", "remove:1:5"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			cart := &fakeCart{cart: filledCart}
			rec := newApp(asClient, &fakeCatalog{}, cart).do(t, tc.method, tc.path, tc.body, "tok")
			if rec.Code != http.StatusOK {
				t.Fatalf("status: got %d (%s)", rec.Code, rec.Body.String())
			}
			if len(cart.calls) != 1 || cart.calls[0] != tc.want {
				t.Errorf("service calls: %v, want [%s]", cart.calls, tc.want)
			}
		})
	}
}

func TestCartErrors(t *testing.T) {
	tests := []struct {
		name, method, path, body string
		err                      error
		want                     int
	}{
		{"add: malformed body", "POST", "/cart/items", `{nope`, nil, http.StatusBadRequest},
		{"add: unknown field", "POST", "/cart/items", `{"product_id":1,"qty":1,"price":0}`, nil, http.StatusBadRequest},
		{"add: invalid quantity", "POST", "/cart/items", `{"product_id":1,"qty":0}`, domain.ErrInvalidInput, http.StatusBadRequest},
		{"add: unknown product", "POST", "/cart/items", `{"product_id":999,"qty":1}`, domain.ErrNotFound, http.StatusNotFound},
		{"set: product id is not a number", "PATCH", "/cart/items/abc", `{"qty":1}`, nil, http.StatusBadRequest},
		{"set: line not in the cart", "PATCH", "/cart/items/9", `{"qty":1}`, domain.ErrNotFound, http.StatusNotFound},
		{"set: malformed body", "PATCH", "/cart/items/9", `[`, nil, http.StatusBadRequest},
		{"remove: product id is not a number", "DELETE", "/cart/items/x", "", nil, http.StatusBadRequest},
		{"unexpected failure", "GET", "/cart", "", fmt.Errorf("db down"), http.StatusInternalServerError},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rec := newApp(asClient, &fakeCatalog{}, &fakeCart{err: tc.err}).do(t, tc.method, tc.path, tc.body, "tok")
			if rec.Code != tc.want {
				t.Errorf("status: got %d, want %d", rec.Code, tc.want)
			}
		})
	}
}
