package client

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/idflxw0/shell-shop-golang/internal/apiclient"
)

const ordersListJSON = `{"orders":[
	{"business_id":"CMD-GQJ3H7","status":"payé","total_ttc_cents":21200,"created_at":"2026-11-23T17:42:47Z"},
	{"business_id":"CMD-AAAAAA","status":"annulé","total_ttc_cents":1200,"created_at":"2026-11-22T10:00:00Z"}]}`

// ordersShop is a fake orders API that records the requests.
type ordersShop struct {
	list   string
	status int
	calls  []string
}

func newOrdersShop(t *testing.T) (*apiclient.Client, *ordersShop) {
	t.Helper()
	s := &ordersShop{list: ordersListJSON, status: http.StatusOK}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.calls = append(s.calls, r.Method+" "+r.URL.Path)
		if s.status != http.StatusOK {
			w.WriteHeader(s.status)
			w.Write([]byte(`{"error":"not found"}`))
			return
		}
		if r.URL.Path == "/orders" {
			w.Write([]byte(s.list))
			return
		}
		w.Write([]byte(receiptJSON))
	}))
	t.Cleanup(server.Close)
	return apiclient.New(server.URL), s
}

// openedOrders returns a model on the orders screen with the list loaded.
func openedOrders(t *testing.T) (Model, *ordersShop) {
	t.Helper()
	api, s := newOrdersShop(t)
	m := New(api)
	m.screen, m.role = screenHome, "client"
	m, _ = update(m, key("down"))
	m, _ = update(m, key("down"))
	m, cmd := update(m, key("enter")) // the third menu entry is Orders
	if m.screen != screenOrders || !m.orders.loading {
		t.Fatalf("Enter on Orders must open the screen and start loading: screen %d", m.screen)
	}
	m, _ = settle(m, cmd)
	return m, s
}

func TestOrdersScreenListsTheOrders(t *testing.T) {
	m, s := openedOrders(t)
	if len(s.calls) != 1 || s.calls[0] != "GET /orders" {
		t.Errorf("requests: %v", s.calls)
	}
	view := m.View().Content
	for _, want := range []string{"Orders", "CMD-GQJ3H7", "payé", "212,00 €", "CMD-AAAAAA", "annulé", "12,00 €", "2026-11-2"} {
		if !strings.Contains(view, want) {
			t.Errorf("the view must contain %q:\n%s", want, view)
		}
	}
	if !strings.Contains(view, "> CMD-GQJ3H7") {
		t.Errorf("the first order is selected:\n%s", view)
	}
}

func TestOrdersCursorStaysInBounds(t *testing.T) {
	m, _ := openedOrders(t)
	m, _ = update(m, key("up"))
	if m.orders.cursor != 0 {
		t.Errorf("up on the first: %d", m.orders.cursor)
	}
	for i := 0; i < 5; i++ {
		m, _ = update(m, key("down"))
	}
	if m.orders.cursor != 1 || !strings.Contains(m.View().Content, "> CMD-AAAAAA") {
		t.Errorf("cursor %d:\n%s", m.orders.cursor, m.View().Content)
	}
}

func TestNoOrdersSaysSo(t *testing.T) {
	api, s := newOrdersShop(t)
	s.list = `{"orders":[]}`
	m := New(api)
	m.screen = screenHome
	m, _ = update(m, key("down"))
	m, _ = update(m, key("down"))
	m, cmd := update(m, key("enter"))
	m, _ = settle(m, cmd)
	if !strings.Contains(m.View().Content, "You have no orders yet.") {
		t.Errorf("view:\n%s", m.View().Content)
	}
	before := len(s.calls)
	m, _ = update(m, enter)
	if len(s.calls) != before {
		t.Error("Enter on an empty list must not request anything")
	}
}

func TestEnterShowsTheOrderDetailAndEscGoesBackToTheList(t *testing.T) {
	m, s := openedOrders(t)
	m, _ = update(m, key("down"))
	m, _ = update(m, key("up"))
	m, cmd := update(m, enter)
	if !m.orders.loading {
		t.Fatal("Enter starts loading the detail")
	}
	m, _ = settle(m, cmd)

	if got := s.calls[len(s.calls)-1]; got != "GET /orders/CMD-GQJ3H7" {
		t.Errorf("last request: %q", got)
	}
	view := m.View().Content
	for _, want := range []string{"Order CMD-GQJ3H7", "payé", "BSK-1KH8E7", "Mechanical keyboard", "2 x", "200,00 €", "Total: 212,00 €", "History", "esc: back to the list"} {
		if !strings.Contains(view, want) {
			t.Errorf("the detail must contain %q:\n%s", want, view)
		}
	}

	m, _ = update(m, key("esc"))
	if m.orders.detail != nil || m.screen != screenOrders || !strings.Contains(m.View().Content, "CMD-AAAAAA") {
		t.Errorf("Esc on the detail returns to the list: screen %d", m.screen)
	}
	m, _ = update(m, key("esc"))
	if m.screen != screenHome {
		t.Errorf("Esc on the list returns to the menu: screen %d", m.screen)
	}
}

func TestOrdersErrorsAreShownInABanner(t *testing.T) {
	m, s := openedOrders(t)
	s.status = http.StatusNotFound
	m, cmd := update(m, enter)
	m, _ = settle(m, cmd)
	view := m.View().Content
	if !strings.Contains(view, "not found") || m.orders.loading || m.orders.detail != nil {
		t.Errorf("the server's message is shown and the list stays:\n%s", view)
	}
	if !strings.Contains(view, "CMD-GQJ3H7") {
		t.Error("the list stays visible after an error")
	}

	failing, fs := newOrdersShop(t)
	fs.status = http.StatusInternalServerError
	f := New(failing)
	f.screen = screenHome
	f, _ = update(f, key("down"))
	f, _ = update(f, key("down"))
	f, cmd = update(f, enter)
	f, _ = settle(f, cmd)
	if !strings.Contains(f.View().Content, "not found") || f.orders.loading {
		t.Errorf("a failing list shows the banner:\n%s", f.View().Content)
	}
}

func TestOrdersKeysAreIgnoredWhileLoading(t *testing.T) {
	m, s := openedOrders(t)
	m, cmd := update(m, enter)
	before := len(s.calls)
	m, other := update(m, key("down"))
	if other != nil || m.orders.cursor != 0 || len(s.calls) != before {
		t.Error("keys must be ignored while the detail is loading")
	}
	settle(m, cmd)
}

func TestALongOrderListIsShownInAWindow(t *testing.T) {
	m := newModel()
	m.screen = screenOrders
	for i := 0; i < 30; i++ {
		m.orders.items = append(m.orders.items, apiclient.OrderSummary{BusinessID: fmt.Sprintf("CMD-%02d", i), Status: "payé"})
	}
	m.orders.cursor = 25
	view := m.View().Content
	if !strings.Contains(view, "> CMD-25") || strings.Contains(view, "CMD-00") || strings.Count(view, "CMD-") > visibleOrders {
		t.Errorf("only a window around the cursor is shown:\n%s", view)
	}
}
