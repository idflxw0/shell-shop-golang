package apiclient

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

const userJSON = `{"id":21,"username":"mia","first_name":"Mia","last_name":"Man","email":"mia@shop.local",
	"role":"admin","confirmed":true,"created_at":"2026-11-23T10:00:00Z"}`

func bodyKeys(t *testing.T, raw string) map[string]any {
	t.Helper()
	var m map[string]any
	if raw == "" {
		return m
	}
	if err := json.Unmarshal([]byte(raw), &m); err != nil {
		t.Fatalf("the body is not JSON: %q", raw)
	}
	return m
}

func TestAdminCallsSendTheRightRequests(t *testing.T) {
	ctx := context.Background()
	tests := []struct {
		name       string
		answer     string
		call       func(c *Client) error
		wantMethod string
		wantPath   string
		wantBody   map[string]any
	}{
		{"AdminCreateProduct", `{"business_id":"PDT-NEW000"}`,
			func(c *Client) error {
				_, err := c.AdminCreateProduct(ctx, NewProduct{Name: "Lamp", Category: "Home", PriceHTCents: 8333})
				return err
			},
			"POST", "/admin/products", map[string]any{"name": "Lamp", "description": "", "category": "Home", "price_ht_cents": 8333.0}},
		{"AdminChangeOrderStatus", orderJSON,
			func(c *Client) error {
				_, err := c.AdminChangeOrderStatus(ctx, "CMD-1F2S8B", StatusCancelled, "out of stock")
				return err
			},
			"PATCH", "/admin/orders/CMD-1F2S8B/status", map[string]any{"status": "annulé", "reason": "out of stock"}},
		{"AdminChangeOrderStatus without a reason", orderJSON,
			func(c *Client) error {
				_, err := c.AdminChangeOrderStatus(ctx, "CMD-1F2S8B", StatusShipping, "")
				return err
			},
			"PATCH", "/admin/orders/CMD-1F2S8B/status", map[string]any{"status": "en cours de livraison"}},
		{"AdminCreateOrder", orderJSON,
			func(c *Client) error {
				_, err := c.AdminCreateOrder(ctx, AdminOrder{UserID: 7, Items: []AdminOrderItem{{ProductID: 1, Qty: 2}}})
				return err
			},
			"POST", "/admin/orders", map[string]any{"user_id": 7.0, "items": []any{map[string]any{"product_id": 1.0, "qty": 2.0}}}},
		{"AdminCreateUser", userJSON,
			func(c *Client) error {
				_, err := c.AdminCreateUser(ctx, NewUser{Email: "a@b.co", Password: "long-enough", Username: "a", FirstName: "A", LastName: "B", Confirmed: true})
				return err
			},
			"POST", "/admin/users", map[string]any{"email": "a@b.co", "password": "long-enough", "username": "a", "first_name": "A", "last_name": "B", "confirmed": true}},
		{"AdminDeleteUser", ``,
			func(c *Client) error { return c.AdminDeleteUser(ctx, 21) },
			"DELETE", "/admin/users/21", nil},
		{"AdminConfirmUser", userJSON,
			func(c *Client) error { _, err := c.AdminConfirmUser(ctx, 21); return err },
			"POST", "/admin/users/21/confirm", nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			status := http.StatusOK
			if tc.name == "AdminDeleteUser" {
				status = http.StatusNoContent
			}
			server, got := cartServer(t, status, tc.answer)

			if err := tc.call(New(server.URL)); err != nil {
				t.Fatal(err)
			}
			if got.method != tc.wantMethod || got.path != tc.wantPath {
				t.Errorf("request: %s %s, want %s %s", got.method, got.path, tc.wantMethod, tc.wantPath)
			}
			sent := bodyKeys(t, got.body)
			if len(sent) != len(tc.wantBody) {
				t.Errorf("body: got %v, want %v", sent, tc.wantBody)
			}
			for k, want := range tc.wantBody {
				if wantJSON, _ := json.Marshal(want); string(wantJSON) != mustJSON(sent[k]) {
					t.Errorf("body[%q]: got %v, want %v", k, sent[k], want)
				}
			}
		})
	}
}

func mustJSON(v any) string {
	b, _ := json.Marshal(v)
	return string(b)
}

func TestAdminListUsersSendsTheFilter(t *testing.T) {
	var rawQuery string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rawQuery = r.URL.RawQuery
		w.Write([]byte(`{"users":[]}`))
	}))
	defer server.Close()

	if _, err := New(server.URL).AdminListUsers(context.Background(), "mia & co"); err != nil {
		t.Fatal(err)
	}
	if rawQuery != "q=mia+%26+co" {
		t.Errorf("query: %q (special characters must be escaped)", rawQuery)
	}
}

func TestAdminListUsers(t *testing.T) {
	server, got := cartServer(t, http.StatusOK, `{"users":[`+userJSON+`]}`)
	users, err := New(server.URL).AdminListUsers(context.Background(), "mia & co")
	if err != nil || len(users) != 1 {
		t.Fatalf("got %+v, %v", users, err)
	}
	u := users[0]
	if u.ID != 21 || u.Email != "mia@shop.local" || u.Role != RoleAdmin || !u.Confirmed || u.FirstName != "Mia" || u.CreatedAt.Year() != 2026 {
		t.Errorf("user: %+v", u)
	}
	if got.path != "/admin/users" {
		t.Errorf("path: %q", got.path)
	}

	plain, gotPlain := cartServer(t, http.StatusOK, `{"users":[]}`)
	if users, err := New(plain.URL).AdminListUsers(context.Background(), ""); err != nil || len(users) != 0 {
		t.Errorf("got %+v, %v", users, err)
	}
	if gotPlain.path != "/admin/users" {
		t.Errorf("path: %q", gotPlain.path)
	}
}

func TestAdminUpdateUserOnlySendsTheGivenFields(t *testing.T) {
	server, got := cartServer(t, http.StatusOK, userJSON)

	role, no := RoleAdmin, false
	user, err := New(server.URL).AdminUpdateUser(context.Background(), 21, UserUpdate{Role: &role, Confirmed: &no})
	if err != nil || user.ID != 21 {
		t.Fatalf("got %+v, %v", user, err)
	}
	if got.method != "PATCH" || got.path != "/admin/users/21" {
		t.Errorf("request: %s %s", got.method, got.path)
	}

	sent := bodyKeys(t, got.body)
	if len(sent) != 2 || sent["role"] != "admin" {
		t.Errorf("only the given fields may be sent, got %v", sent)
	}
	if v, ok := sent["confirmed"]; !ok || v != false {
		t.Errorf("an explicit false must be sent, got %v", sent)
	}
}

func TestAdminCallsReportServerErrors(t *testing.T) {
	ctx := context.Background()
	for name, tc := range map[string]struct {
		status int
		answer string
		call   func(c *Client) error
	}{
		"a client on an admin route": {403, `{"error":"administrator access required"}`,
			func(c *Client) error { _, err := c.AdminListUsers(ctx, ""); return err }},
		"a user with orders": {409, `{"error":"conflict: the user has orders or order history and cannot be deleted"}`,
			func(c *Client) error { return c.AdminDeleteUser(ctx, 5) }},
		"a forbidden transition": {400, `{"error":"invalid status transition: \"payé\" → \"livré\""}`,
			func(c *Client) error {
				_, err := c.AdminChangeOrderStatus(ctx, "CMD-1F2S8B", StatusDelivered, "")
				return err
			}},
		"an unknown user": {404, `{"error":"not found"}`,
			func(c *Client) error { _, err := c.AdminConfirmUser(ctx, 99); return err }},
	} {
		t.Run(name, func(t *testing.T) {
			server, _ := cartServer(t, tc.status, tc.answer)
			err := tc.call(New(server.URL))
			var apiErr *APIError
			if !errors.As(err, &apiErr) || apiErr.Status != tc.status || apiErr.Message == "" {
				t.Errorf("got %v", err)
			}
		})
	}
}

func TestAdminListOrders(t *testing.T) {
	var gotPath, gotQuery, gotMethod string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod, gotPath, gotQuery = r.Method, r.URL.Path, r.URL.RawQuery
		w.Write([]byte(`{"orders":[{"business_id":"CMD-GQJ3H7","user_id":7,"status":"payé","total_ttc_cents":21200,"created_at":"2026-11-23T17:42:47Z"}]}`))
	}))
	defer server.Close()
	c := New(server.URL)

	orders, err := c.AdminListOrders(context.Background(), nil)
	if err != nil || len(orders) != 1 {
		t.Fatalf("got %+v, %v", orders, err)
	}
	if o := orders[0]; o.BusinessID != "CMD-GQJ3H7" || o.UserID != 7 || o.Status != StatusPaid || o.TotalTTCCents != 21200 {
		t.Errorf("order: %+v", o)
	}
	if gotMethod != "GET" || gotPath != "/admin/orders" || gotQuery != "" {
		t.Errorf("without a filter: %s %s ?%s", gotMethod, gotPath, gotQuery)
	}

	id := int64(7)
	if _, err := c.AdminListOrders(context.Background(), &id); err != nil || gotQuery != "user_id=7" {
		t.Errorf("with a filter: query %q, %v", gotQuery, err)
	}
}

func TestAdminListOrdersReportsServerErrors(t *testing.T) {
	server, _ := cartServer(t, http.StatusForbidden, `{"error":"forbidden"}`)
	_, err := New(server.URL).AdminListOrders(context.Background(), nil)
	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.Status != http.StatusForbidden {
		t.Errorf("got %v", err)
	}
}
