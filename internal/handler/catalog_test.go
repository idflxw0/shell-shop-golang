package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/idflxw0/shell-shop-golang/internal/domain"
)

// fakeCatalog is a scripted stand-in for the catalog service.
type fakeCatalog struct {
	product    domain.Product
	products   []domain.Product
	err        error
	lastSearch domain.ProductSearch
	created    []domain.NewProduct
	lookedUp   string
}

func (f *fakeCatalog) Create(ctx context.Context, in domain.NewProduct) (domain.Product, error) {
	f.created = append(f.created, in)
	return f.product, f.err
}

func (f *fakeCatalog) GetByBusinessID(ctx context.Context, businessID string) (domain.Product, error) {
	f.lookedUp = businessID
	return f.product, f.err
}

func (f *fakeCatalog) Search(ctx context.Context, q domain.ProductSearch) ([]domain.Product, error) {
	f.lastSearch = q
	return f.products, f.err
}

var (
	asClient = &fakeAuth{authUser: domain.User{ID: 1, Role: domain.RoleClient}}
	asAdmin  = &fakeAuth{authUser: domain.User{ID: 2, Role: domain.RoleAdmin}}
)

var keyboard = domain.Product{
	ID: 5, BusinessID: "PDT-SF8X26", Name: "Keyboard", Description: "Clicky", Category: "Hardware",
	PriceHTCents: 8333, PriceTTCCents: 10000, CreatedAt: time.Date(2026, 11, 22, 10, 0, 0, 0, time.UTC),
}

func TestSearchRequiresAuthentication(t *testing.T) {
	rec := newApp(&fakeAuth{}, &fakeCatalog{}, &fakeCart{}).do(t, "GET", "/products/search", "", "")
	if rec.Code != http.StatusUnauthorized {
		t.Errorf("status: got %d, want 401", rec.Code)
	}
}

func TestSearchPassesTheCriteriaAndShapesTheResponse(t *testing.T) {
	catalog := &fakeCatalog{products: []domain.Product{keyboard}}
	rec := newApp(asClient, catalog, &fakeCart{}).do(t, "GET", "/products/search?q=key&category=Hardware&min_price=1000&max_price=20000", "", "tok")

	if rec.Code != http.StatusOK {
		t.Fatalf("status: got %d (%s)", rec.Code, rec.Body.String())
	}
	q := catalog.lastSearch
	if q.Q != "key" || q.Category != "Hardware" || q.MinPriceTTC == nil || *q.MinPriceTTC != 1000 || q.MaxPriceTTC == nil || *q.MaxPriceTTC != 20000 {
		t.Errorf("criteria: %+v", q)
	}

	var got struct {
		Products []map[string]any `json:"products"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if len(got.Products) != 1 {
		t.Fatalf("products: %v", got.Products)
	}
	p := got.Products[0]
	for key, want := range map[string]any{
		"id": float64(5), "business_id": "PDT-SF8X26", "name": "Keyboard", "description": "Clicky", "category": "Hardware",
		"price_ht_cents": float64(8333), "price_ttc_cents": float64(10000),
	} {
		if p[key] != want {
			t.Errorf("%s: got %v, want %v", key, p[key], want)
		}
	}
	if _, ok := p["created_at"]; !ok {
		t.Error("created_at is missing")
	}
}

func TestSearchWithoutResultsReturnsAnEmptyList(t *testing.T) {
	rec := newApp(asClient, &fakeCatalog{}, &fakeCart{}).do(t, "GET", "/products/search", "", "tok")
	if rec.Code != http.StatusOK || strings.TrimSpace(rec.Body.String()) != `{"products":[]}` {
		t.Errorf("got %d %s, want 200 {\"products\":[]}", rec.Code, rec.Body.String())
	}
}

func TestSearchRejectsBadPrices(t *testing.T) {
	for _, path := range []string{"/products/search?min_price=abc", "/products/search?max_price=1.5"} {
		rec := newApp(asClient, &fakeCatalog{}, &fakeCart{}).do(t, "GET", path, "", "tok")
		if rec.Code != http.StatusBadRequest {
			t.Errorf("%s: got %d, want 400", path, rec.Code)
		}
	}
	rec := newApp(asClient, &fakeCatalog{err: domain.ErrInvalidInput}, &fakeCart{}).do(t, "GET", "/products/search", "", "tok")
	if rec.Code != http.StatusBadRequest {
		t.Errorf("service validation error: got %d, want 400", rec.Code)
	}
}

func TestGetProduct(t *testing.T) {
	catalog := &fakeCatalog{product: keyboard}
	rec := newApp(asClient, catalog, &fakeCart{}).do(t, "GET", "/products/PDT-SF8X26", "", "tok")
	if rec.Code != http.StatusOK || catalog.lookedUp != "PDT-SF8X26" {
		t.Errorf("got %d, looked up %q", rec.Code, catalog.lookedUp)
	}

	rec = newApp(asClient, &fakeCatalog{err: domain.ErrNotFound}, &fakeCart{}).do(t, "GET", "/products/PDT-NOPE00", "", "tok")
	if rec.Code != http.StatusNotFound {
		t.Errorf("unknown product: got %d, want 404", rec.Code)
	}
	rec = newApp(&fakeAuth{}, &fakeCatalog{}, &fakeCart{}).do(t, "GET", "/products/PDT-SF8X26", "", "")
	if rec.Code != http.StatusUnauthorized {
		t.Errorf("no token: got %d, want 401", rec.Code)
	}
}

func TestSearchRouteWinsOverTheBusinessIDRoute(t *testing.T) {
	catalog := &fakeCatalog{}
	newApp(asClient, catalog, &fakeCart{}).do(t, "GET", "/products/search?q=x", "", "tok")
	if catalog.lookedUp != "" {
		t.Errorf("/products/search was handled as a product lookup of %q", catalog.lookedUp)
	}
}

func TestCreateProduct(t *testing.T) {
	body := `{"name":"Keyboard","description":"Clicky","category":"Hardware","price_ht_cents":8333}`

	t.Run("admin creates", func(t *testing.T) {
		catalog := &fakeCatalog{product: keyboard}
		rec := newApp(asAdmin, catalog, &fakeCart{}).do(t, "POST", "/admin/products", body, "tok")
		if rec.Code != http.StatusCreated {
			t.Fatalf("status: got %d (%s)", rec.Code, rec.Body.String())
		}
		if len(catalog.created) != 1 || catalog.created[0].Name != "Keyboard" || catalog.created[0].PriceHTCents != 8333 {
			t.Errorf("created: %+v", catalog.created)
		}
		if !strings.Contains(rec.Body.String(), `"business_id":"PDT-SF8X26"`) {
			t.Errorf("body: %s", rec.Body.String())
		}
	})
	t.Run("client is forbidden", func(t *testing.T) {
		catalog := &fakeCatalog{}
		rec := newApp(asClient, catalog, &fakeCart{}).do(t, "POST", "/admin/products", body, "tok")
		if rec.Code != http.StatusForbidden || len(catalog.created) != 0 {
			t.Errorf("got %d, created %d", rec.Code, len(catalog.created))
		}
	})
	t.Run("no token", func(t *testing.T) {
		rec := newApp(&fakeAuth{}, &fakeCatalog{}, &fakeCart{}).do(t, "POST", "/admin/products", body, "")
		if rec.Code != http.StatusUnauthorized {
			t.Errorf("got %d, want 401", rec.Code)
		}
	})
	t.Run("bad requests", func(t *testing.T) {
		for name, b := range map[string]string{
			"malformed": `{nope`,
			"unknown":   `{"name":"x","price_ht_cents":1,"hacker":true}`,
		} {
			rec := newApp(asAdmin, &fakeCatalog{}, &fakeCart{}).do(t, "POST", "/admin/products", b, "tok")
			if rec.Code != http.StatusBadRequest {
				t.Errorf("%s: got %d, want 400", name, rec.Code)
			}
		}
		rec := newApp(asAdmin, &fakeCatalog{err: domain.ErrInvalidInput}, &fakeCart{}).do(t, "POST", "/admin/products", body, "tok")
		if rec.Code != http.StatusBadRequest {
			t.Errorf("service validation: got %d, want 400", rec.Code)
		}
	})
}
