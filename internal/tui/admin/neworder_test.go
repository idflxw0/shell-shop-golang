package admin

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/idflxw0/shell-shop-golang/internal/apiclient"
	"github.com/idflxw0/shell-shop-golang/internal/tui/uitest"
)

type shopAPI struct {
	mu       sync.Mutex
	calls    []string
	created  []map[string]any
	failNext string // an error message for the next POST /admin/orders
}

var shopUsers = []map[string]any{
	{"id": 7, "username": "mia", "first_name": "Mia", "last_name": "Martin", "email": "mia@shop.local", "role": "client", "confirmed": true, "created_at": "2026-11-23T10:00:00Z"},
	{"id": 8, "username": "omar", "first_name": "Omar", "last_name": "Said", "email": "omar@shop.local", "role": "client", "confirmed": true, "created_at": "2026-11-23T10:00:00Z"},
}

var shopProducts = []map[string]any{
	{"id": 1, "business_id": "PDT-AAAAAA", "name": "Mechanical keyboard", "description": "Clicky", "category": "keyboards", "price_ht_cents": 8333, "price_ttc_cents": 10000, "created_at": "2026-11-23T10:00:00Z"},
	{"id": 2, "business_id": "PDT-BBBBBB", "name": "USB-C cable", "description": "1 m", "category": "cables", "price_ht_cents": 1000, "price_ttc_cents": 1200, "created_at": "2026-11-23T10:00:00Z"},
}

func filtered(rows []map[string]any, q string, fields ...string) []map[string]any {
	out := []map[string]any{}
	for _, r := range rows {
		match := q == ""
		for _, f := range fields {
			if strings.Contains(strings.ToLower(fmt.Sprint(r[f])), strings.ToLower(q)) {
				match = true
			}
		}
		if match {
			out = append(out, r)
		}
	}
	return out
}

func newShopAPI(t *testing.T) (*apiclient.Client, *shopAPI) {
	t.Helper()
	f := &shopAPI{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		defer f.mu.Unlock()
		f.calls = append(f.calls, r.Method+" "+r.URL.RequestURI())
		switch {
		case r.URL.Path == "/admin/users":
			json.NewEncoder(w).Encode(map[string]any{"users": filtered(shopUsers, r.URL.Query().Get("q"), "username", "email")})
		case r.URL.Path == "/products/search":
			json.NewEncoder(w).Encode(map[string]any{"products": filtered(shopProducts, r.URL.Query().Get("q"), "name", "category")})
		case r.Method == "POST" && r.URL.Path == "/admin/orders":
			var body map[string]any
			json.NewDecoder(r.Body).Decode(&body)
			f.created = append(f.created, body)
			if f.failNext != "" {
				w.WriteHeader(http.StatusNotFound)
				fmt.Fprintf(w, `{"error":%q}`, f.failNext)
				f.failNext = ""
				return
			}
			status, _ := body["status"].(string)
			if status == "" {
				status = "en attente"
			}
			w.WriteHeader(http.StatusCreated)
			json.NewEncoder(w).Encode(map[string]any{
				"business_id": "CMD-NEW001", "basket_id": nil, "user_id": body["user_id"], "status": status, "cancel_reason": nil,
				"total_ttc_cents": 21200, "created_at": time.Date(2026, 11, 27, 9, 0, 0, 0, time.UTC),
				"items":   []map[string]any{{"name_snapshot": "Mechanical keyboard", "unit_ht_cents": 8333, "unit_ttc_cents": 10000, "qty": 2}},
				"history": []map[string]any{{"from": nil, "to": status, "reason": nil, "changed_by": 1, "changed_at": time.Date(2026, 11, 27, 9, 0, 0, 0, time.UTC)}},
			})
		default:
			w.WriteHeader(http.StatusNotFound)
			w.Write([]byte(`{"error":"not found"}`))
		}
	}))
	t.Cleanup(server.Close)
	return apiclient.New(server.URL), f
}

// newOrderScreen opens the new order screen from the menu, with the customers loaded.
func newOrderScreen(t *testing.T) (tea.Model, *shopAPI) {
	t.Helper()
	api, f := newShopAPI(t)
	m := New(api)
	m.screen, m.cursor = screenMenu, 1
	return uitest.Press(m, "enter"), f
}

// toProducts chooses the first customer.
func toProducts(t *testing.T) (tea.Model, *shopAPI) {
	m, f := newOrderScreen(t)
	return uitest.Press(m, "enter"), f
}

func search(m tea.Model, q string) tea.Model {
	m, _ = m.Update(uitest.Key("/"))
	m = uitest.Type(m, q)
	return uitest.Press(m, "enter")
}

func TestNewOrderStartsWithTheCustomers(t *testing.T) {
	m, f := newOrderScreen(t)
	if len(f.calls) != 1 || f.calls[0] != "GET /admin/users" {
		t.Errorf("requests: %v", f.calls)
	}
	expect(t, m, "New order - 1/3 Customer", "> 7", "mia@shop.local", "omar", "/: search")
}

func TestSearchingCustomers(t *testing.T) {
	m, f := newOrderScreen(t)
	m = search(m, "omar")
	if f.calls[len(f.calls)-1] != "GET /admin/users?q=omar" {
		t.Errorf("requests: %v", f.calls)
	}
	expect(t, m, "omar@shop.local")
	refuse(t, m, "mia@shop.local")

	m = search(m, "nobody")
	expect(t, m, "No user found.")
	m = uitest.Press(m, "enter") // nothing to choose
	expect(t, m, "1/3 Customer")
}

func TestChoosingACustomerOpensTheProducts(t *testing.T) {
	m, f := toProducts(t)
	if f.calls[len(f.calls)-1] != "GET /products/search" {
		t.Errorf("requests: %v", f.calls)
	}
	expect(t, m, "2/3 Products", "For mia (mia@shop.local)", "Mechanical keyboard", "USB-C cable", "100,00 €", "No product added yet.")
}

func TestAddingAndRemovingLines(t *testing.T) {
	m, _ := toProducts(t)
	m = uitest.Press(m, "enter") // keyboard
	m = uitest.Press(m, "enter") // keyboard again
	m = uitest.Press(m, "down")
	m = uitest.Press(m, "a") // cable
	expect(t, m, "2 x", "200,00 €", "1 x", "Total: 212,00 €")

	m = uitest.Press(m, "-") // the cable is highlighted: its line disappears
	refuse(t, m, "1 x")
	expect(t, m, "Total: 200,00 €")
	m = uitest.Press(m, "up")
	m = uitest.Press(m, "-")
	expect(t, m, "1 x", "Total: 100,00 €")
	m = uitest.Press(m, "-")
	expect(t, m, "No product added yet.")
	m = uitest.Press(m, "-") // nothing left: harmless
	expect(t, m, "No product added yet.")
}

func TestALineIsCappedAt99(t *testing.T) {
	m, _ := toProducts(t)
	for i := 0; i < 105; i++ {
		m, _ = m.Update(uitest.Enter)
	}
	expect(t, m, "99 x", "at most 99")
	refuse(t, m, "100 x")
}

func TestSearchingProductsKeepsTheLines(t *testing.T) {
	m, f := toProducts(t)
	m = uitest.Press(m, "enter")
	m = search(m, "cable")
	if f.calls[len(f.calls)-1] != "GET /products/search?q=cable" {
		t.Errorf("requests: %v", f.calls)
	}
	expect(t, m, "USB-C cable", "Mechanical keyboard") // the keyboard is in the lines
	if len(m.(Model).newOrder.products) != 1 {
		t.Errorf("the search narrows the products: %d", len(m.(Model).newOrder.products))
	}
	if len(m.(Model).newOrder.lines) != 1 {
		t.Error("the lines are kept")
	}
}

func TestContinuingNeedsAProduct(t *testing.T) {
	m, _ := toProducts(t)
	m = uitest.Press(m, "c")
	expect(t, m, "add at least one product first", "2/3 Products")
}

func TestTheStartingStatusOffersNonFinalStatuses(t *testing.T) {
	m, _ := toProducts(t)
	m = uitest.Press(m, "enter")
	m = uitest.Press(m, "c")
	expect(t, m, "3/3 Confirm", "Customer: mia", "Mechanical keyboard", "Starting status", "en attente", "payé", "en cours de livraison", "enter: create the order")
	refuse(t, m, "livré", "annulé")
}

func TestCreatingTheOrderWithTheDefaultStatus(t *testing.T) {
	m, f := toProducts(t)
	m = uitest.Press(m, "enter")
	m = uitest.Press(m, "enter")
	m = uitest.Press(m, "down")
	m = uitest.Press(m, "enter")
	m = uitest.Press(m, "c")
	m = uitest.Press(m, "enter")

	if len(f.created) != 1 {
		t.Fatalf("calls: %v", f.calls)
	}
	body := f.created[0]
	items, _ := body["items"].([]any)
	if body["user_id"] != float64(7) || body["status"] != "en attente" || len(items) != 2 {
		t.Fatalf("body: %v", body)
	}
	first, second := items[0].(map[string]any), items[1].(map[string]any)
	if first["product_id"] != float64(1) || first["qty"] != float64(2) || second["product_id"] != float64(2) || second["qty"] != float64(1) {
		t.Errorf("items: %v", items)
	}
	expect(t, m, "New order - Done", "Order CMD-NEW001", "Order created.", "en attente", "enter: back to the menu")

	m = uitest.Press(m, "enter")
	expect(t, m, "What would you like to manage?")
	refuse(t, m, "Order created.")
}

func TestCreatingTheOrderWithAnotherStatus(t *testing.T) {
	m, f := toProducts(t)
	m = uitest.Press(m, "enter")
	m = uitest.Press(m, "c")
	m = uitest.Press(m, "down") // payé
	m = uitest.Press(m, "enter")
	if len(f.created) != 1 || f.created[0]["status"] != "payé" {
		t.Errorf("body: %v", f.created)
	}
}

func TestAFailedCreationShowsTheErrorAndKeepsEverything(t *testing.T) {
	m, f := toProducts(t)
	m = uitest.Press(m, "enter")
	m = uitest.Press(m, "c")
	f.failNext = "user 7: not found"
	m = uitest.Press(m, "enter")
	expect(t, m, "user 7: not found", "3/3 Confirm", "Starting status", "Mechanical keyboard")

	m = uitest.Press(m, "enter") // try again
	expect(t, m, "Order CMD-NEW001")
	if len(f.created) != 2 {
		t.Errorf("two attempts: %v", f.created)
	}
}

func TestEscWalksBackThroughTheSteps(t *testing.T) {
	m, _ := toProducts(t)
	m = uitest.Press(m, "enter")
	m = uitest.Press(m, "c")
	m = uitest.Press(m, "esc")
	expect(t, m, "2/3 Products", "1 x") // the lines are kept
	m = uitest.Press(m, "esc")
	expect(t, m, "1/3 Customer")
	m = uitest.Press(m, "esc")
	expect(t, m, "What would you like to manage?")
}

func TestEscCancelsTheSearchBoxOnly(t *testing.T) {
	m, _ := newOrderScreen(t)
	m, _ = m.Update(uitest.Key("/"))
	m = uitest.Press(m, "esc")
	expect(t, m, "1/3 Customer", "/: search")
}

func TestNewOrderKeysAreIgnoredWhileLoading(t *testing.T) {
	m, f := newOrderScreen(t)
	m, cmd := m.Update(uitest.Enter) // chooses the customer, starts loading the products
	before := len(f.calls)
	m, other := m.Update(uitest.Key("down"))
	if other != nil || len(f.calls) != before {
		t.Error("keys must be ignored while a request runs")
	}
	uitest.Settle(m, cmd, nil)
}

func TestNewOrderLoadErrors(t *testing.T) {
	down := New(apiclient.New("http://127.0.0.1:1"))
	down.screen, down.cursor = screenMenu, 1
	m := uitest.Press(down, "enter")
	expect(t, m, "cannot reach the server", "No user found.")
}
