package admin

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/idflxw0/shell-shop-golang/internal/apiclient"
	"github.com/idflxw0/shell-shop-golang/internal/tui/uitest"
)

func TestParseEuros(t *testing.T) {
	good := map[string]int64{
		"12": 1200, "12.5": 1250, "12,50": 1250, " 12,50 € ": 1250, "12.": 1200, "0.99": 99, "0,05": 5,
		"1 234.5": 123450, "007": 700, "9999999.99": 999999999,
	}
	for in, want := range good {
		if got, err := parseEuros(in); err != nil || got != want {
			t.Errorf("parseEuros(%q) = %d, %v; want %d", in, got, err, want)
		}
	}
	for _, in := range []string{"", " ", "abc", "12.345", "1.2.3", "-5", "+5", ".5", "0", "0.00", "10000000", "12e3", "1,2,3", "€"} {
		if got, err := parseEuros(in); err == nil {
			t.Errorf("parseEuros(%q) = %d, want an error", in, got)
		}
	}
}

// catalogAPI is a fake catalog that stores the products it is given.
type catalogAPI struct {
	mu       sync.Mutex
	products []map[string]any
	calls    []string
	created  []map[string]any
	failNext string // an error message for the next POST
}

func newCatalogAPI(t *testing.T) (*apiclient.Client, *catalogAPI) {
	t.Helper()
	f := &catalogAPI{products: append([]map[string]any(nil), shopProducts...)}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		defer f.mu.Unlock()
		f.calls = append(f.calls, r.Method+" "+r.URL.RequestURI())
		switch {
		case r.URL.Path == "/products/search":
			json.NewEncoder(w).Encode(map[string]any{"products": filtered(f.products, r.URL.Query().Get("q"), "name", "category")})
		case r.Method == "POST" && r.URL.Path == "/admin/products":
			var body map[string]any
			json.NewDecoder(r.Body).Decode(&body)
			f.created = append(f.created, body)
			if f.failNext != "" {
				w.WriteHeader(http.StatusBadRequest)
				fmt.Fprintf(w, `{"error":%q}`, f.failNext)
				f.failNext = ""
				return
			}
			ht := int64(body["price_ht_cents"].(float64))
			p := map[string]any{
				"id": 100 + len(f.products), "business_id": "PDT-NEW001", "name": body["name"], "description": body["description"],
				"category": body["category"], "price_ht_cents": ht, "price_ttc_cents": (ht*12 + 5) / 10, "created_at": "2026-11-27T09:00:00Z",
			}
			f.products = append(f.products, p)
			w.WriteHeader(http.StatusCreated)
			json.NewEncoder(w).Encode(p)
		default:
			w.WriteHeader(http.StatusNotFound)
			w.Write([]byte(`{"error":"not found"}`))
		}
	}))
	t.Cleanup(server.Close)
	return apiclient.New(server.URL), f
}

// catalogScreen opens the products screen from the menu, with the list loaded.
func catalogScreen(t *testing.T) (tea.Model, *catalogAPI) {
	t.Helper()
	api, f := newCatalogAPI(t)
	m := New(api)
	m.screen, m.cursor = screenMenu, 2
	return uitest.Press(m, "enter"), f
}

// categoriesInUse are the categories of shopProducts, in the order of the list.
var categoriesInUse = []string{"cables", "keyboards"}

// pickCategory chooses one of the categories in use from the list of the product form.
func pickCategory(m tea.Model, category string) tea.Model {
	for i, c := range categoriesInUse {
		if c == category {
			for range i {
				m = uitest.Press(m, "down")
			}
		}
	}
	return uitest.Press(m, "enter")
}

// openNewCategoryPage types a name, then goes down to "+ New category..." and chooses it.
func openNewCategoryPage(m tea.Model, name string) tea.Model {
	m = uitest.Type(m, name)
	m = uitest.Press(m, "enter")
	for range categoriesInUse {
		m = uitest.Press(m, "down")
	}
	return uitest.Press(m, "enter")
}

// fillProduct answers the four questions of the new product form; the category is one in use.
func fillProduct(m tea.Model, name, category, description, price string) tea.Model {
	m = uitest.Type(m, name)
	m = uitest.Press(m, "enter")
	m = pickCategory(m, category)
	m = uitest.Type(m, description)
	m = uitest.Press(m, "enter")
	m = uitest.Type(m, price)
	return uitest.Press(m, "enter")
}

func TestProductsScreenListsTheCatalogWithBothPrices(t *testing.T) {
	m, f := catalogScreen(t)
	if len(f.calls) != 1 || f.calls[0] != "GET /products/search" {
		t.Errorf("requests: %v", f.calls)
	}
	expect(t, m, "Products", "PDT-AAAAAA", "Mechanical keyboard", "keyboards", "83,33 €", "100,00 €", "PDT-BBBBBB", "12,00 €", "Clicky", "n: new product")

	view := m.View().Content
	header := strings.Index(view, "Price TTC")
	if header < 0 || header > strings.Index(view, "PDT-AAAAAA") {
		t.Errorf("a header must come before the rows:\n%s", view)
	}
	for _, col := range []string{"ID", "Name", "Category", "Price HT"} {
		if !strings.Contains(view[:header], col) {
			t.Errorf("header column %q missing:\n%s", col, view)
		}
	}
}

func TestSearchingProducts(t *testing.T) {
	m, f := catalogScreen(t)
	m = search(m, "cable")
	if f.calls[len(f.calls)-1] != "GET /products/search?q=cable" {
		t.Errorf("requests: %v", f.calls)
	}
	expect(t, m, "USB-C cable")
	refuse(t, m, "Mechanical keyboard")
	m = search(m, "nothing like this")
	expect(t, m, "No product found.")
}

func TestProductCursorStaysInBounds(t *testing.T) {
	m, _ := catalogScreen(t)
	m = uitest.Press(m, "up")
	expect(t, m, "> PDT-AAAAAA")
	for i := 0; i < 5; i++ {
		m = uitest.Press(m, "down")
	}
	expect(t, m, "> PDT-BBBBBB", "1 m")
}

func TestCreatingAProduct(t *testing.T) {
	m, f := catalogScreen(t)
	m = uitest.Press(m, "n")
	expect(t, m, "New product", "Name", "Category", "Description (optional)", "Price HT in euros", "esc: cancel")

	m = fillProduct(m, "Desk lamp", "cables", "Warm light", "12,50")
	if len(f.created) != 1 {
		t.Fatalf("calls: %v", f.calls)
	}
	body := f.created[0]
	if body["name"] != "Desk lamp" || body["category"] != "cables" || body["description"] != "Warm light" || body["price_ht_cents"] != float64(1250) {
		t.Errorf("body: %v", body)
	}
	expect(t, m, "PDT-NEW001 created: Desk lamp, 12,50 € HT (15,00 € with VAT)", "> PDT-NEW001", "Warm light")
	refuse(t, m, "New product")
	if f.calls[len(f.calls)-1] != "GET /products/search" {
		t.Errorf("the whole list is reloaded: %v", f.calls)
	}
}

func TestADescriptionIsOptional(t *testing.T) {
	m, f := catalogScreen(t)
	m = uitest.Press(m, "n")
	fillProduct(m, "Desk lamp", "cables", "", "9")
	if len(f.created) != 1 || f.created[0]["description"] != "" || f.created[0]["price_ht_cents"] != float64(900) {
		t.Errorf("created: %v", f.created)
	}
}

func TestTheFormChecksTheAnswersBeforeCallingTheAPI(t *testing.T) {
	m, f := catalogScreen(t)
	m = uitest.Press(m, "n")

	m = uitest.Press(m, "enter") // an empty name
	expect(t, m, "name is required")
	m = uitest.Type(m, "Desk lamp")
	m = uitest.Press(m, "enter")
	for range categoriesInUse {
		m = uitest.Press(m, "down")
	}
	m = uitest.Press(m, "tab") // "+ New category..." is not a category
	expect(t, m, "choose a category")
	m = uitest.Press(m, "up")
	m = uitest.Press(m, "enter")
	m = uitest.Press(m, "enter") // no description
	m = uitest.Type(m, "abc")
	m = uitest.Press(m, "enter")
	expect(t, m, "the price must look like 12.50")
	if len(f.created) != 0 {
		t.Errorf("nothing is sent while the form is invalid: %v", f.created)
	}
}

func TestEscCancelsTheFormAndForgetsIt(t *testing.T) {
	m, f := catalogScreen(t)
	m = uitest.Press(m, "n")
	m = uitest.Type(m, "Half typed")
	m = uitest.Press(m, "esc")
	expect(t, m, "Products", "n: new product")
	refuse(t, m, "Half typed")
	if len(f.created) != 0 {
		t.Error("nothing is sent")
	}
	m = uitest.Press(m, "n")
	refuse(t, m, "Half typed")
}

func TestARefusedProductKeepsTheAnswers(t *testing.T) {
	m, f := catalogScreen(t)
	m = uitest.Press(m, "n")
	f.failNext = "name must have at most 200 characters"
	m = fillProduct(m, "Desk lamp", "keyboards", "Warm light", "12.50")
	expect(t, m, "name must have at most 200 characters", "New product")
	v := m.(Model).catalog.values
	if v == nil || v.name != "Desk lamp" || v.category != "keyboards" || v.description != "Warm light" || v.price != "12.50" {
		t.Errorf("the answers are kept: %+v", v)
	}

	// Submitting the filled form again works.
	for i := 0; i < 4; i++ {
		m = uitest.Press(m, "enter")
	}
	if len(f.created) != 2 {
		t.Errorf("a second attempt: %v", f.created)
	}
	expect(t, m, "PDT-NEW001 created")
}

func TestProductsEscGoesBackToTheMenu(t *testing.T) {
	m, _ := catalogScreen(t)
	m, _ = m.Update(uitest.Key("/"))
	m = uitest.Press(m, "esc") // only closes the search box
	expect(t, m, "Products")
	m = uitest.Press(m, "esc")
	expect(t, m, "What would you like to manage?")
}

func TestProductsLoadErrorsAndKeysWhileLoading(t *testing.T) {
	down := New(apiclient.New("http://127.0.0.1:1"))
	down.screen, down.cursor = screenMenu, 2
	expect(t, uitest.Press(down, "enter"), "cannot reach the server", "No product found.")

	m, f := catalogScreen(t)
	m, cmd := m.Update(uitest.Key("/"))
	m = uitest.Type(m, "cable")
	m, cmd = m.Update(uitest.Enter) // starts a search
	before := len(f.calls)
	m, other := m.Update(uitest.Key("n"))
	if other != nil || len(f.calls) != before || m.(Model).catalog.form != nil {
		t.Error("keys must be ignored while a request runs")
	}
	uitest.Settle(m, cmd, nil)
}

func TestTheCategoryListOffersTheCategoriesInUseAndANewOne(t *testing.T) {
	m, _ := catalogScreen(t)
	m = uitest.Press(m, "n")
	m = uitest.Type(m, "Desk lamp")
	m = uitest.Press(m, "enter")
	expect(t, m, "cables", "keyboards", "+ New category...")
}

func TestTheCategoryListIgnoresASearch(t *testing.T) {
	m, _ := catalogScreen(t)
	m = search(m, "cable") // only one product is listed now
	m = uitest.Press(m, "n")
	m = uitest.Type(m, "Desk lamp")
	m = uitest.Press(m, "enter")
	expect(t, m, "cables", "keyboards")
}

func TestAddingANewCategoryOnItsOwnPage(t *testing.T) {
	m, f := catalogScreen(t)
	m = uitest.Press(m, "n")
	m = openNewCategoryPage(m, "Desk lamp")
	expect(t, m, "New category", "A category exists as soon as a product uses it.", "Name of the new category", "esc: back to the product")
	refuse(t, m, "Price HT in euros")

	m = uitest.Type(m, "Lighting")
	m = uitest.Press(m, "enter")
	expect(t, m, "New product", "Description (optional)", "Desk lamp")
	refuse(t, m, "Name of the new category")

	// The new category is now in the list, and the next question is the description.
	m = uitest.Press(m, "up")
	expect(t, m, "Lighting")
	m = uitest.Press(m, "enter")
	m = uitest.Type(m, "Warm light")
	m = uitest.Press(m, "enter")
	m = uitest.Type(m, "12")
	m = uitest.Press(m, "enter")

	if len(f.created) != 1 || f.created[0]["category"] != "Lighting" || f.created[0]["description"] != "Warm light" || f.created[0]["name"] != "Desk lamp" {
		t.Errorf("created: %v", f.created)
	}
}

func TestEscOnTheNewCategoryPageGoesBackToTheCategoryList(t *testing.T) {
	m, f := catalogScreen(t)
	m = uitest.Press(m, "n")
	m = openNewCategoryPage(m, "Desk lamp")
	m = uitest.Type(m, "Half typed")
	m = uitest.Press(m, "esc")
	expect(t, m, "New product", "Desk lamp", "+ New category...")
	refuse(t, m, "Name of the new category", "Lighting", "Half typed")

	m = uitest.Press(m, "enter") // the first category of the list
	m = uitest.Press(m, "enter")
	m = uitest.Type(m, "9")
	m = uitest.Press(m, "enter")
	if len(f.created) != 1 || f.created[0]["category"] != "cables" || f.created[0]["name"] != "Desk lamp" {
		t.Errorf("created: %v", f.created)
	}
}

func TestANewCategoryNameIsCheckedAndMatchedToTheExistingSpelling(t *testing.T) {
	m, f := catalogScreen(t)
	m = uitest.Press(m, "n")
	m = openNewCategoryPage(m, "Desk lamp")

	m = uitest.Press(m, "enter") // nothing typed
	expect(t, m, "category is required", "Name of the new category")
	m = uitest.Type(m, "  KEYBOARDS ")
	m = uitest.Press(m, "enter")
	expect(t, m, "New product")

	m = uitest.Press(m, "enter") // description
	m = uitest.Type(m, "9")
	m = uitest.Press(m, "enter")
	if len(f.created) != 1 || f.created[0]["category"] != "keyboards" {
		t.Errorf("an existing category must keep its spelling: %v", f.created)
	}
}
