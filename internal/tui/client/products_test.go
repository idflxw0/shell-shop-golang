package client

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/idflxw0/shell-shop-golang/internal/apiclient"
)

const productsAnswer = `{"products":[
	{"id":1,"business_id":"PDT-SF8X26","name":"Mechanical keyboard","description":"Clicky switches","category":"Hardware","price_ht_cents":8333,"price_ttc_cents":10000,"created_at":"2026-11-22T10:00:00Z"},
	{"id":3,"business_id":"PDT-T9N0T8","name":"USB-C cable","description":"Braided, 1 m","category":"Hardware","price_ht_cents":1000,"price_ttc_cents":1200,"created_at":"2026-11-22T10:00:00Z"}]}`

// shop is a fake API that records what the TUI asks.
type shop struct {
	searches []string
	added    []map[string]int
	status   int
}

func newShop(t *testing.T) (*apiclient.Client, *shop) {
	t.Helper()
	s := &shop{status: http.StatusOK}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/products/search":
			s.searches = append(s.searches, r.URL.Query().Get("q"))
			if s.status != http.StatusOK {
				w.WriteHeader(s.status)
				w.Write([]byte(`{"error":"something went wrong"}`))
				return
			}
			if r.URL.Query().Get("q") == "nothing" {
				w.Write([]byte(`{"products":[]}`))
				return
			}
			w.Write([]byte(productsAnswer))
		case "/cart/items":
			var body map[string]int
			json.NewDecoder(r.Body).Decode(&body)
			s.added = append(s.added, body)
			w.Write([]byte(`{"business_id":"BSK-1","items":[{"product_id":1,"business_id":"PDT-SF8X26","name":"Mechanical keyboard","unit_ttc_cents":10000,"qty":2,"line_ttc_cents":20000}],"total_ttc_cents":20000}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(server.Close)
	return apiclient.New(server.URL), s
}

// openedProducts returns a model on the products screen with the catalog loaded.
func openedProducts(t *testing.T) (Model, *shop) {
	t.Helper()
	api, s := newShop(t)
	m := New(api)
	m.screen, m.role = screenHome, "client"
	m, cmd := update(m, key("enter")) // the first menu entry is Products
	if m.screen != screenProducts || !m.products.loading {
		t.Fatalf("Enter on Products must open the screen and start loading: screen %d, loading %v", m.screen, m.products.loading)
	}
	m, _ = settle(m, cmd)
	return m, s
}

func TestProductsScreenLoadsAndListsTheCatalog(t *testing.T) {
	m, s := openedProducts(t)

	if len(s.searches) != 1 || s.searches[0] != "" {
		t.Errorf("the whole catalog is loaded first: %v", s.searches)
	}
	view := m.View().Content
	for _, want := range []string{"Products", "Mechanical keyboard", "USB-C cable", "100,00 €", "12,00 €", "Hardware", "PDT-SF8X26", "Clicky switches"} {
		if !strings.Contains(view, want) {
			t.Errorf("the view must contain %q:\n%s", want, view)
		}
	}
	if !strings.Contains(view, "> Mechanical keyboard") {
		t.Errorf("the first product is selected:\n%s", view)
	}
	header := strings.Index(view, "Price TTC")
	if header < 0 || header > strings.Index(view, "Mechanical keyboard") || !strings.Contains(view, "Name") || !strings.Contains(view, "Category") {
		t.Errorf("a header (Name, Category, Price TTC) must come before the rows:\n%s", view)
	}
}

func TestProductsCursorMovesAndShowsTheSelectedDescription(t *testing.T) {
	m, _ := openedProducts(t)
	m, _ = update(m, key("down"))
	m, _ = update(m, key("down"))
	if m.products.cursor != 1 {
		t.Errorf("the cursor stays on the last item: %d", m.products.cursor)
	}
	view := m.View().Content
	if !strings.Contains(view, "> USB-C cable") || !strings.Contains(view, "Braided, 1 m") {
		t.Errorf("the second product and its description are shown:\n%s", view)
	}
	m, _ = update(m, key("k"))
	if m.products.cursor != 0 {
		t.Errorf("k moves up: %d", m.products.cursor)
	}
}

func TestSearchingSendsTheTypedText(t *testing.T) {
	m, s := openedProducts(t)

	m, _ = update(m, key("/"))
	if !m.products.typing {
		t.Fatal("/ must give the keyboard to the search box")
	}
	m = typeText(t, m, "nothing")
	m, cmd := update(m, enter)
	if m.products.typing || !m.products.loading {
		t.Fatal("Enter must run the search")
	}
	m, _ = settle(m, cmd)

	if got := s.searches[len(s.searches)-1]; got != "nothing" {
		t.Errorf("the API must receive the typed text, got %q", got)
	}
	if !strings.Contains(m.View().Content, "No product found.") {
		t.Errorf("an empty result is explained:\n%s", m.View().Content)
	}
}

func TestLettersAreTypedInTheSearchBoxAndNotTreatedAsCommands(t *testing.T) {
	m, s := openedProducts(t)
	m, _ = update(m, key("/"))
	m = typeText(t, m, "aqj")
	if m.screen != screenProducts || len(s.added) != 0 {
		t.Error("while typing, a, q and j are just letters")
	}
	if m.products.input.Value() != "aqj" {
		t.Errorf("typed text: %q", m.products.input.Value())
	}
	m, _ = update(m, key("esc"))
	if m.products.typing || m.screen != screenProducts {
		t.Error("Esc leaves the search box but stays on the screen")
	}
}

func TestAddingToTheCartSendsTheProductIDAndShowsTheTotal(t *testing.T) {
	m, s := openedProducts(t)
	m, cmd := update(m, key("a"))
	m, _ = settle(m, cmd)

	if len(s.added) != 1 || s.added[0]["product_id"] != 1 || s.added[0]["qty"] != 1 {
		t.Errorf("request body: %v (the internal product id and a quantity of 1)", s.added)
	}
	if !strings.Contains(m.View().Content, "Added Mechanical keyboard. Cart: 2 item(s), 200,00 €.") {
		t.Errorf("the cart summary is shown:\n%s", m.View().Content)
	}
	m, _ = update(m, key("down"))
	if strings.Contains(m.View().Content, "Added") {
		t.Error("the notice disappears on the next key")
	}
}

func TestEscGoesBackToTheMenu(t *testing.T) {
	m, _ := openedProducts(t)
	m, _ = update(m, key("esc"))
	if m.screen != screenHome {
		t.Errorf("screen %d, want the home menu", m.screen)
	}
}

func TestAPIErrorsAreShownInABannerAndTheScreenSurvives(t *testing.T) {
	api, s := newShop(t)
	s.status = http.StatusInternalServerError
	m := New(api)
	m.screen = screenHome
	m, cmd := update(m, key("enter"))
	m, _ = settle(m, cmd)

	if !strings.Contains(m.View().Content, "something went wrong") || m.products.loading {
		t.Errorf("the server's message is shown in a banner and loading stops:\n%s", m.View().Content)
	}
	m, _ = update(m, key("esc"))
	if m.screen != screenHome || m.err != "" {
		t.Error("the banner is cleared when leaving the screen")
	}
}

func TestALongCatalogIsShownInAWindow(t *testing.T) {
	m := homeModel()
	m.screen = screenProducts
	for i := 0; i < 30; i++ {
		m.products.items = append(m.products.items, apiclient.Product{ID: int64(i), Name: fmt.Sprintf("Item %02d", i), PriceTTCCents: 100})
	}
	m.products.cursor = 25
	view := m.View().Content
	if !strings.Contains(view, "> Item 25") || strings.Contains(view, "Item 00") || strings.Count(view, "Item ") > visibleProducts+1 {
		t.Errorf("only a window around the cursor is shown:\n%s", view)
	}
}
