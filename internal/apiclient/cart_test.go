package apiclient

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

const cartJSON = `{"business_id":"BSK-1KH8E7","items":[
	{"product_id":5,"business_id":"PDT-SF8X26","name":"Keyboard","unit_ttc_cents":10000,"qty":2,"line_ttc_cents":20000},
	{"product_id":6,"business_id":"PDT-S9P388","name":"Monitor arm","unit_ttc_cents":7800,"qty":1,"line_ttc_cents":7800}],
	"total_ttc_cents":27800}`

type seen struct {
	method, path, body string
}

func cartServer(t *testing.T, status int, answer string) (*httptest.Server, *seen) {
	t.Helper()
	got := &seen{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		data, _ := io.ReadAll(r.Body)
		got.method, got.path, got.body = r.Method, r.URL.Path, string(data)
		w.WriteHeader(status)
		w.Write([]byte(answer))
	}))
	t.Cleanup(server.Close)
	return server, got
}

func checkCart(t *testing.T, cart Cart) {
	t.Helper()
	if cart.BusinessID != "BSK-1KH8E7" || cart.TotalTTCCents != 27800 || len(cart.Items) != 2 {
		t.Fatalf("cart: %+v", cart)
	}
	first := cart.Items[0]
	if first.ProductID != 5 || first.BusinessID != "PDT-SF8X26" || first.Name != "Keyboard" ||
		first.UnitTTCCents != 10000 || first.Qty != 2 || first.LineTTCCents != 20000 {
		t.Errorf("first line: %+v", first)
	}
}

func TestCartCallsSendTheRightRequestsAndDecodeTheCart(t *testing.T) {
	ctx := context.Background()
	tests := []struct {
		name       string
		call       func(c *Client) (Cart, error)
		wantMethod string
		wantPath   string
		wantBody   string
	}{
		{"GetCart", func(c *Client) (Cart, error) { return c.GetCart(ctx) }, "GET", "/cart", ""},
		{"AddCartItem", func(c *Client) (Cart, error) { return c.AddCartItem(ctx, 5, 2) }, "POST", "/cart/items", `{"product_id":5,"qty":2}`},
		{"SetCartItemQty", func(c *Client) (Cart, error) { return c.SetCartItemQty(ctx, 5, 4) }, "PATCH", "/cart/items/5", `{"qty":4}`},
		{"SetCartItemQty to zero", func(c *Client) (Cart, error) { return c.SetCartItemQty(ctx, 5, 0) }, "PATCH", "/cart/items/5", `{"qty":0}`},
		{"RemoveCartItem", func(c *Client) (Cart, error) { return c.RemoveCartItem(ctx, 5) }, "DELETE", "/cart/items/5", ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			server, got := cartServer(t, http.StatusOK, cartJSON)
			cart, err := tc.call(New(server.URL))
			if err != nil {
				t.Fatal(err)
			}
			if got.method != tc.wantMethod || got.path != tc.wantPath {
				t.Errorf("request: %s %s, want %s %s", got.method, got.path, tc.wantMethod, tc.wantPath)
			}
			if tc.wantBody == "" && got.body != "" {
				t.Errorf("no body expected, got %q", got.body)
			}
			if tc.wantBody != "" {
				var want, have map[string]int
				json.Unmarshal([]byte(tc.wantBody), &want)
				json.Unmarshal([]byte(got.body), &have)
				if len(want) != len(have) || have["qty"] != want["qty"] || have["product_id"] != want["product_id"] {
					t.Errorf("body: got %s, want %s", got.body, tc.wantBody)
				}
			}
			checkCart(t, cart)
		})
	}
}

func TestAnEmptyCartDecodesToNoItems(t *testing.T) {
	server, _ := cartServer(t, http.StatusOK, `{"business_id":"BSK-EMPTY0","items":[],"total_ttc_cents":0}`)
	cart, err := New(server.URL).GetCart(context.Background())
	if err != nil || len(cart.Items) != 0 || cart.TotalTTCCents != 0 {
		t.Errorf("got %+v, %v", cart, err)
	}
}

func TestCartCallsReportServerErrors(t *testing.T) {
	ctx := context.Background()
	for name, tc := range map[string]struct {
		status int
		answer string
		call   func(c *Client) (Cart, error)
	}{
		"unknown product":  {404, `{"error":"product 99: not found"}`, func(c *Client) (Cart, error) { return c.AddCartItem(ctx, 99, 1) }},
		"bad quantity":     {400, `{"error":"invalid input: qty must be between 1 and 99"}`, func(c *Client) (Cart, error) { return c.AddCartItem(ctx, 5, 0) }},
		"line not in cart": {404, `{"error":"not found"}`, func(c *Client) (Cart, error) { return c.SetCartItemQty(ctx, 7, 1) }},
		"not logged in":    {401, `{"error":"missing bearer token"}`, func(c *Client) (Cart, error) { return c.GetCart(ctx) }},
	} {
		t.Run(name, func(t *testing.T) {
			server, _ := cartServer(t, tc.status, tc.answer)
			cart, err := tc.call(New(server.URL))
			var apiErr *APIError
			if !errors.As(err, &apiErr) || apiErr.Status != tc.status || len(cart.Items) != 0 || cart.BusinessID != "" {
				t.Errorf("got %+v, %v", cart, err)
			}
		})
	}
}
