package admin

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/idflxw0/shell-shop-golang/internal/apiclient"
	"github.com/idflxw0/shell-shop-golang/internal/domain"
	"github.com/idflxw0/shell-shop-golang/internal/tui/uitest"
)

type fakeOrder struct {
	id     string
	userID int64
	status string
	total  int64
	reason string
}

// ordersAPI is a fake order API with state. Status changes follow the real domain rules.
type ordersAPI struct {
	mu       sync.Mutex
	orders   []*fakeOrder // newest first
	calls    []string
	bodies   []map[string]string
	conflict bool // the next PATCH answers 409
}

func (f *ordersAPI) find(id string) *fakeOrder {
	for _, o := range f.orders {
		if o.id == id {
			return o
		}
	}
	return nil
}

func (f *ordersAPI) orderJSON(o *fakeOrder) map[string]any {
	created := time.Date(2026, 11, 23, 10, 0, 0, 0, time.UTC)
	out := map[string]any{
		"business_id": o.id, "basket_id": nil, "user_id": o.userID, "status": o.status, "cancel_reason": nil,
		"total_ttc_cents": o.total, "created_at": created,
		"items":   []map[string]any{{"name_snapshot": "Mechanical keyboard", "unit_ht_cents": 8333, "unit_ttc_cents": 10000, "qty": 2}},
		"history": []map[string]any{{"from": nil, "to": "en attente", "reason": nil, "changed_by": 1, "changed_at": created}},
	}
	if o.reason != "" {
		out["cancel_reason"] = o.reason
	}
	return out
}

func newOrdersAPI(t *testing.T) (*apiclient.Client, *ordersAPI) {
	t.Helper()
	f := &ordersAPI{orders: []*fakeOrder{
		{id: "CMD-AAAAAA", userID: 7, status: apiclient.StatusPaid, total: 21200},
		{id: "CMD-BBBBBB", userID: 8, status: apiclient.StatusDelivered, total: 1200},
		{id: "CMD-CCCCCC", userID: 7, status: apiclient.StatusPending, total: 5000},
	}}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		defer f.mu.Unlock()
		f.calls = append(f.calls, r.Method+" "+r.URL.RequestURI())
		fail := func(status int, msg string) {
			w.WriteHeader(status)
			fmt.Fprintf(w, `{"error":%q}`, msg)
		}
		switch {
		case r.Method == "GET" && r.URL.Path == "/admin/orders":
			list := []map[string]any{}
			for _, o := range f.orders {
				if u := r.URL.Query().Get("user_id"); u != "" && u != strconv.FormatInt(o.userID, 10) {
					continue
				}
				list = append(list, map[string]any{"business_id": o.id, "user_id": o.userID, "status": o.status, "total_ttc_cents": o.total, "created_at": time.Date(2026, 11, 23, 10, 0, 0, 0, time.UTC)})
			}
			json.NewEncoder(w).Encode(map[string]any{"orders": list})
		case r.Method == "GET" && strings.HasPrefix(r.URL.Path, "/orders/"):
			o := f.find(strings.TrimPrefix(r.URL.Path, "/orders/"))
			if o == nil {
				fail(404, "not found")
				return
			}
			json.NewEncoder(w).Encode(f.orderJSON(o))
		case r.Method == "PATCH" && strings.HasSuffix(r.URL.Path, "/status"):
			var body map[string]string
			json.NewDecoder(r.Body).Decode(&body)
			f.bodies = append(f.bodies, body)
			o := f.find(strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/admin/orders/"), "/status"))
			switch {
			case o == nil:
				fail(404, "not found")
			case f.conflict:
				f.conflict = false
				fail(409, "the order was changed by someone else")
			default:
				if err := domain.ValidateStatusChange(domain.Status(o.status), domain.Status(body["status"]), body["reason"]); err != nil {
					fail(400, err.Error())
					return
				}
				o.status, o.reason = body["status"], body["reason"]
				json.NewEncoder(w).Encode(f.orderJSON(o))
			}
		default:
			fail(404, "not found")
		}
	}))
	t.Cleanup(server.Close)
	return apiclient.New(server.URL), f
}

// ordersScreen returns a model on the orders screen with the list loaded.
func ordersScreen(t *testing.T) (tea.Model, *ordersAPI) {
	t.Helper()
	api, f := newOrdersAPI(t)
	m := New(api)
	m.screen = screenMenu
	return uitest.Press(m, "enter"), f
}

func view(m tea.Model) string { return uitest.Content(m) }

func expect(t *testing.T, m tea.Model, wants ...string) {
	t.Helper()
	for _, w := range wants {
		if !strings.Contains(view(m), w) {
			t.Errorf("the view must contain %q:\n%s", w, view(m))
		}
	}
}

func refuse(t *testing.T, m tea.Model, unwanted ...string) {
	t.Helper()
	for _, w := range unwanted {
		if strings.Contains(view(m), w) {
			t.Errorf("the view must not contain %q:\n%s", w, view(m))
		}
	}
}

func TestOrdersScreenListsEveryOrderWithItsOwner(t *testing.T) {
	m, f := ordersScreen(t)
	if len(f.calls) != 1 || f.calls[0] != "GET /admin/orders" {
		t.Errorf("requests: %v", f.calls)
	}
	expect(t, m, "Orders", "> CMD-AAAAAA", "user 7", "payé", "212,00 €", "CMD-BBBBBB", "user 8", "livré", "CMD-CCCCCC", "en attente", "2026-11-23", "f: filter by user")
}

func TestEnterOpensTheDetailWithTheCustomer(t *testing.T) {
	m, f := ordersScreen(t)
	m = uitest.Press(m, "enter")
	if f.calls[len(f.calls)-1] != "GET /orders/CMD-AAAAAA" {
		t.Errorf("requests: %v", f.calls)
	}
	expect(t, m, "Order CMD-AAAAAA", "payé", "Mechanical keyboard", "Total: 212,00 €", "History", "Customer id 7", "s: change the status", "esc: back to the list")
	m = uitest.Press(m, "esc")
	expect(t, m, "CMD-BBBBBB")
	refuse(t, m, "Customer id")
}

func TestEscWalksBackToTheMenu(t *testing.T) {
	m, _ := ordersScreen(t)
	m = uitest.Press(m, "enter")
	m = uitest.Press(m, "esc")
	m = uitest.Press(m, "esc")
	expect(t, m, "What would you like to manage?")
}

func TestFilterByUser(t *testing.T) {
	m, f := ordersScreen(t)
	m, _ = m.Update(uitest.Key("f"))
	expect(t, m, "User id:", "enter: apply")
	m = uitest.Type(m, "7")
	m = uitest.Press(m, "enter")

	if f.calls[len(f.calls)-1] != "GET /admin/orders?user_id=7" {
		t.Errorf("requests: %v", f.calls)
	}
	expect(t, m, "(user 7)", "CMD-AAAAAA", "CMD-CCCCCC")
	refuse(t, m, "CMD-BBBBBB", "User id:")

	// The box keeps its text for editing; erased, it shows everybody again.
	m, _ = m.Update(uitest.Key("f"))
	if got := m.(Model).orders.input.Value(); got != "7" {
		t.Errorf("the filter box keeps its text: %q", got)
	}
	m = uitest.Press(m, "backspace")
	m = uitest.Press(m, "enter")
	if f.calls[len(f.calls)-1] != "GET /admin/orders" {
		t.Errorf("requests: %v", f.calls)
	}
	expect(t, m, "CMD-BBBBBB")
	refuse(t, m, "(user")
}

func TestFilterWithNothingFound(t *testing.T) {
	m, _ := ordersScreen(t)
	m, _ = m.Update(uitest.Key("f"))
	m = uitest.Type(m, "99")
	m = uitest.Press(m, "enter")
	expect(t, m, "No orders.", "(user 99)")
}

func TestABadFilterIsRefusedWithoutARequest(t *testing.T) {
	m, f := ordersScreen(t)
	before := len(f.calls)
	for _, bad := range []string{"abc", "0", "-4"} {
		m, _ = m.Update(uitest.Key("f"))
		m = uitest.Type(m, bad)
		m = uitest.Press(m, "enter")
		expect(t, m, "must be a positive number")
		if len(f.calls) != before {
			t.Fatalf("%q: nothing must be requested, calls %v", bad, f.calls)
		}
		m = uitest.Press(m, "esc") // cancel
		expect(t, m, "CMD-AAAAAA")
		m = uitest.Press(m, "down") // the error goes away at the next key
	}
}

func TestEscCancelsTheFilterBoxOnly(t *testing.T) {
	m, _ := ordersScreen(t)
	m, _ = m.Update(uitest.Key("f"))
	m = uitest.Press(m, "esc")
	expect(t, m, "> CMD-AAAAAA", "f: filter by user")
	refuse(t, m, "User id:")
}

func TestTheStatusFormOffersOnlyAllowedTransitions(t *testing.T) {
	m, _ := ordersScreen(t)
	m = uitest.Press(m, "enter")
	m = uitest.Press(m, "s")
	expect(t, m, "Change the status of CMD-AAAAAA", "now: payé", "en cours de livraison", "annulé", "esc: cancel")
	refuse(t, m, "livré", "en attente")
}

func TestChangingTheStatus(t *testing.T) {
	m, f := ordersScreen(t)
	m = uitest.Press(m, "enter")
	m = uitest.Press(m, "s")
	m = uitest.Press(m, "enter") // the first choice: en cours de livraison

	if len(f.bodies) != 1 || f.bodies[0]["status"] != apiclient.StatusShipping {
		t.Fatalf("request bodies: %v", f.bodies)
	}
	if f.find("CMD-AAAAAA").status != apiclient.StatusShipping {
		t.Error("the fake server must have the new status")
	}
	expect(t, m, "CMD-AAAAAA: payé -> en cours de livraison", "en cours de livraison")

	m = uitest.Press(m, "esc")
	expect(t, m, "en cours de livraison") // the list is up to date without a reload
	refuse(t, m, "-> en cours")
}

func TestCancellingAsksForAReason(t *testing.T) {
	m, f := ordersScreen(t)
	m = uitest.Press(m, "enter")
	m = uitest.Press(m, "s")
	m = uitest.Press(m, "down") // annulé
	m = uitest.Press(m, "enter")
	expect(t, m, "Reason for the cancellation")

	m = uitest.Press(m, "enter") // an empty reason
	expect(t, m, "reason is required")
	if len(f.bodies) != 0 {
		t.Fatalf("nothing is sent without a reason: %v", f.bodies)
	}

	m = uitest.Type(m, "out of stock")
	m = uitest.Press(m, "enter")
	if len(f.bodies) != 1 || f.bodies[0]["status"] != apiclient.StatusCancelled || f.bodies[0]["reason"] != "out of stock" {
		t.Fatalf("request bodies: %v", f.bodies)
	}
	expect(t, m, "payé -> annulé", "Cancelled: out of stock")
}

func TestMovingForwardDoesNotAskForAReason(t *testing.T) {
	m, f := ordersScreen(t)
	m = uitest.Press(m, "enter")
	m = uitest.Press(m, "s")
	m = uitest.Press(m, "enter")
	refuse(t, m, "Reason for the cancellation")
	if f.bodies[0]["reason"] != "" {
		t.Errorf("no reason is sent: %v", f.bodies[0])
	}
}

func TestEscLeavesTheStatusFormWithoutChanging(t *testing.T) {
	m, f := ordersScreen(t)
	m = uitest.Press(m, "enter")
	m = uitest.Press(m, "s")
	m = uitest.Press(m, "esc")
	expect(t, m, "Order CMD-AAAAAA", "s: change the status")
	if len(f.bodies) != 0 {
		t.Errorf("nothing is sent: %v", f.bodies)
	}
}

func TestAFinishedOrderCannotChange(t *testing.T) {
	m, _ := ordersScreen(t)
	m = uitest.Press(m, "down") // CMD-BBBBBB, livré
	m = uitest.Press(m, "enter")
	m = uitest.Press(m, "s")
	expect(t, m, "its status can no longer change", "Order CMD-BBBBBB")
	refuse(t, m, "->")
	refuse(t, m, "Move the order to")
}

func TestAConflictIsShownAndTheDetailStays(t *testing.T) {
	m, f := ordersScreen(t)
	m = uitest.Press(m, "enter")
	m = uitest.Press(m, "s")
	f.conflict = true
	m = uitest.Press(m, "enter")
	expect(t, m, "the order was changed by someone else", "Order CMD-AAAAAA", "payé")
	if f.find("CMD-AAAAAA").status != apiclient.StatusPaid {
		t.Error("the order must be unchanged")
	}
}

func TestNoOrdersAndLoadErrors(t *testing.T) {
	api, f := newOrdersAPI(t)
	f.orders = nil
	start := New(api)
	start.screen = screenMenu
	m := uitest.Press(start, "enter")
	expect(t, m, "No orders.")
	m = uitest.Press(m, "enter") // nothing to open
	if len(f.calls) != 1 {
		t.Errorf("Enter on an empty list requests nothing: %v", f.calls)
	}

	down := New(apiclient.New("http://127.0.0.1:1"))
	down.screen = screenMenu
	expect(t, uitest.Press(down, "enter"), "cannot reach the server")
}

func TestKeysAreIgnoredWhileLoading(t *testing.T) {
	m, f := ordersScreen(t)
	m2, cmd := m.Update(uitest.Enter) // starts loading the detail
	before := len(f.calls)
	m2, other := m2.Update(uitest.Key("down"))
	if other != nil || len(f.calls) != before {
		t.Error("keys must be ignored while a request runs")
	}
	uitest.Settle(m2, cmd, nil)
}

func TestALongListIsShownInAWindow(t *testing.T) {
	m := New(apiclient.New("http://example.invalid"))
	m.screen, m.orders = screenOrders, newOrdersState()
	for i := 0; i < 30; i++ {
		m.orders.items = append(m.orders.items, apiclient.OrderSummary{BusinessID: fmt.Sprintf("CMD-%02d", i), Status: "payé"})
	}
	m.orders.cursor = 25
	v := view(m)
	if !strings.Contains(v, "> CMD-25") || strings.Contains(v, "CMD-00") || strings.Count(v, "CMD-") > visibleOrders {
		t.Errorf("only a window around the cursor is shown:\n%s", v)
	}
}
