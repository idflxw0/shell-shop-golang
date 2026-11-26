package client

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/idflxw0/shell-shop-golang/internal/apiclient"
)

type cartLine struct {
	ID    int64
	Name  string
	Price int64
	Qty   int
}

// cartShop is a fake cart API that keeps its lines and recomputes the totals, like the real one.
type cartShop struct {
	lines  []cartLine
	calls  []string
	status int
}

func (s *cartShop) json() string {
	type item struct {
		ProductID int64  `json:"product_id"`
		Business  string `json:"business_id"`
		Name      string `json:"name"`
		Unit      int64  `json:"unit_ttc_cents"`
		Qty       int    `json:"qty"`
		Line      int64  `json:"line_ttc_cents"`
	}
	items := []item{}
	var total int64
	for _, l := range s.lines {
		items = append(items, item{l.ID, fmt.Sprintf("PDT-%d", l.ID), l.Name, l.Price, l.Qty, l.Price * int64(l.Qty)})
		total += l.Price * int64(l.Qty)
	}
	out, _ := json.Marshal(map[string]any{"business_id": "BSK-1KH8E7", "items": items, "total_ttc_cents": total})
	return string(out)
}

func newCartShop(t *testing.T, lines ...cartLine) (*apiclient.Client, *cartShop) {
	t.Helper()
	s := &cartShop{lines: lines, status: http.StatusOK}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.calls = append(s.calls, r.Method+" "+r.URL.Path)
		if s.status != http.StatusOK {
			w.WriteHeader(s.status)
			w.Write([]byte(`{"error":"the cart is unavailable"}`))
			return
		}
		if strings.HasPrefix(r.URL.Path, "/cart/items/") {
			id, _ := strconv.ParseInt(strings.TrimPrefix(r.URL.Path, "/cart/items/"), 10, 64)
			var kept []cartLine
			for _, l := range s.lines {
				if l.ID == id {
					if r.Method == "PATCH" {
						var body map[string]int
						json.NewDecoder(r.Body).Decode(&body)
						l.Qty = body["qty"]
						s.calls[len(s.calls)-1] += fmt.Sprintf(" qty=%d", l.Qty)
						kept = append(kept, l)
					}
					continue
				}
				kept = append(kept, l)
			}
			s.lines = kept
		}
		w.Write([]byte(s.json()))
	}))
	t.Cleanup(server.Close)
	return apiclient.New(server.URL), s
}

var twoLines = []cartLine{
	{ID: 1, Name: "Mechanical keyboard", Price: 10000, Qty: 2},
	{ID: 3, Name: "USB-C cable", Price: 1200, Qty: 1},
}

// openedCart returns a model on the cart screen with the cart loaded.
func openedCart(t *testing.T, lines ...cartLine) (Model, *cartShop) {
	t.Helper()
	api, s := newCartShop(t, lines...)
	m := New(api)
	m.screen, m.role = screenHome, "client"
	m, _ = update(m, key("down"))
	m, cmd := update(m, key("enter")) // the second menu entry is Cart
	if m.screen != screenCart || !m.cart.loading {
		t.Fatalf("Enter on Cart must open the screen and start loading: screen %d", m.screen)
	}
	m, _ = settle(m, cmd)
	return m, s
}

// press sends a key and delivers the answer of the command it starts.
func press(t *testing.T, m Model, k string) Model {
	t.Helper()
	m, cmd := update(m, key(k))
	m, _ = settle(m, cmd)
	return m
}

func TestCartScreenShowsTheLinesAndTheTotal(t *testing.T) {
	m, s := openedCart(t, twoLines...)
	if len(s.calls) != 1 || s.calls[0] != "GET /cart" {
		t.Errorf("requests: %v", s.calls)
	}
	view := m.View().Content
	for _, want := range []string{"Cart", "BSK-1KH8E7", "Mechanical keyboard", "USB-C cable", "200,00 €", "12,00 €", "Total: 212,00 €"} {
		if !strings.Contains(view, want) {
			t.Errorf("the view must contain %q:\n%s", want, view)
		}
	}
	if !strings.Contains(view, "> Mechanical keyboard") {
		t.Errorf("the first line is selected:\n%s", view)
	}
}

func TestAnEmptyCartSaysSo(t *testing.T) {
	m, _ := openedCart(t)
	view := m.View().Content
	if !strings.Contains(view, "Your cart is empty") || strings.Contains(view, "Total") {
		t.Errorf("view:\n%s", view)
	}
	m, _ = update(m, key("p"))
	if !strings.Contains(m.View().Content, "Add a product before paying.") {
		t.Error("paying an empty cart is explained")
	}
}

func TestPlusAndMinusChangeTheQuantity(t *testing.T) {
	m, s := openedCart(t, twoLines...)

	m = press(t, m, "+")
	if got := s.calls[len(s.calls)-1]; got != "PATCH /cart/items/1 qty=3" {
		t.Errorf("last request: %q", got)
	}
	if !strings.Contains(m.View().Content, "Total: 312,00 €") {
		t.Errorf("the total follows the server's answer:\n%s", m.View().Content)
	}

	m = press(t, m, "-")
	m = press(t, m, "-")
	if got := s.calls[len(s.calls)-1]; got != "PATCH /cart/items/1 qty=1" {
		t.Errorf("last request: %q", got)
	}

	before := len(s.calls)
	m = press(t, m, "-")
	if len(s.calls) != before {
		t.Error("- at a quantity of 1 must not send anything (d removes a line)")
	}
	if m.cart.cart.Items[0].Qty != 1 {
		t.Errorf("quantity: %d", m.cart.cart.Items[0].Qty)
	}
}

func TestTheQuantityIsCapped(t *testing.T) {
	m, s := openedCart(t, cartLine{ID: 1, Name: "Thing", Price: 100, Qty: maxQty})
	before := len(s.calls)
	m = press(t, m, "+")
	if len(s.calls) != before {
		t.Errorf("+ at %d must not send anything, calls %v", maxQty, s.calls[before:])
	}
	_ = m
}

func TestDRemovesTheSelectedLineAndTheCursorStaysValid(t *testing.T) {
	m, s := openedCart(t, twoLines...)
	m, _ = update(m, key("down")) // the cable
	m = press(t, m, "d")

	if got := s.calls[len(s.calls)-1]; got != "DELETE /cart/items/3" {
		t.Errorf("last request: %q", got)
	}
	if len(m.cart.cart.Items) != 1 || m.cart.cursor != 0 {
		t.Errorf("items %d, cursor %d: the cursor must move back onto an existing line", len(m.cart.cart.Items), m.cart.cursor)
	}
	if strings.Contains(m.View().Content, "USB-C cable") || !strings.Contains(m.View().Content, "Total: 200,00 €") {
		t.Errorf("view:\n%s", m.View().Content)
	}

	m = press(t, m, "d")
	if !strings.Contains(m.View().Content, "Your cart is empty") {
		t.Errorf("removing the last line empties the cart:\n%s", m.View().Content)
	}
	before := len(s.calls)
	m = press(t, m, "d")
	if len(s.calls) != before {
		t.Error("d on an empty cart must not send anything")
	}
}

func TestKeysAreIgnoredWhileARequestRuns(t *testing.T) {
	m, s := openedCart(t, twoLines...)
	m, cmd := update(m, key("+"))
	if !m.cart.loading || !strings.Contains(m.View().Content, "Updating") {
		t.Fatal("a spinner must show while the request runs")
	}
	before := len(s.calls)
	m, other := update(m, key("d"))
	if other != nil || len(s.calls) != before {
		t.Error("a second action must not start while the first one runs")
	}
	m, _ = settle(m, cmd)
	if m.cart.loading {
		t.Error("loading must stop when the answer arrives")
	}
}

func TestCartErrorsAreShownInABanner(t *testing.T) {
	m, s := openedCart(t, twoLines...)
	s.status = http.StatusInternalServerError
	m = press(t, m, "+")
	view := m.View().Content
	if !strings.Contains(view, "the cart is unavailable") || m.cart.loading {
		t.Errorf("the server's message is shown and loading stops:\n%s", view)
	}
	if !strings.Contains(view, "Mechanical keyboard") {
		t.Error("the cart stays visible after an error")
	}
	m, _ = update(m, key("esc"))
	if m.screen != screenHome || m.err != "" {
		t.Error("Esc goes back and clears the banner")
	}
}

func TestPayIsNotAvailableYet(t *testing.T) {
	m, _ := openedCart(t, twoLines...)
	m, _ = update(m, key("p"))
	if !strings.Contains(m.View().Content, "Payment is not available yet.") {
		t.Errorf("view:\n%s", m.View().Content)
	}
}

func TestEscLeavesTheCartEvenWhileLoading(t *testing.T) {
	api, _ := newCartShop(t, twoLines...)
	m := New(api)
	m.screen = screenHome
	m, _ = update(m, key("down"))
	m, _ = update(m, key("enter"))
	m, _ = update(m, key("esc"))
	if m.screen != screenHome {
		t.Errorf("screen %d", m.screen)
	}
}
