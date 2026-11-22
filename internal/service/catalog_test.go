package service

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/idflxw0/shell-shop-golang/internal/domain"
)

// fakeProducts keeps products in memory; it implements only what the seed uses.
type fakeProducts struct {
	domain.ProductRepository
	byName       map[string]domain.Product
	lookedUpByID []string
	lastSearch   *domain.ProductSearch
}

func (f *fakeProducts) FindByBusinessID(ctx context.Context, businessID string) (domain.Product, error) {
	f.lookedUpByID = append(f.lookedUpByID, businessID)
	return domain.Product{BusinessID: businessID}, nil
}

func (f *fakeProducts) Search(ctx context.Context, q domain.ProductSearch) ([]domain.Product, error) {
	f.lastSearch = &q
	return nil, nil
}

func (f *fakeProducts) FindByName(ctx context.Context, name string) (domain.Product, error) {
	p, ok := f.byName[name]
	if !ok {
		return domain.Product{}, domain.ErrNotFound
	}
	return p, nil
}

func (f *fakeProducts) Create(ctx context.Context, np domain.NewProduct) (domain.Product, error) {
	p := domain.Product{ID: int64(len(f.byName) + 1), Name: np.Name, Category: np.Category, PriceHTCents: np.PriceHTCents}
	f.byName[np.Name] = p
	return p, nil
}

func TestSeedSamplesIsIdempotent(t *testing.T) {
	ctx := context.Background()
	products := &fakeProducts{byName: map[string]domain.Product{}}
	svc := NewCatalogService(products)

	n, err := svc.SeedSamples(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if n != len(sampleProducts) || len(products.byName) != len(sampleProducts) {
		t.Errorf("first run: created %d, stored %d, want %d", n, len(products.byName), len(sampleProducts))
	}

	n, err = svc.SeedSamples(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if n != 0 || len(products.byName) != len(sampleProducts) {
		t.Errorf("second run must add nothing: created %d, stored %d", n, len(products.byName))
	}
}

func TestSampleProductsAreDiverse(t *testing.T) {
	categories := map[string]bool{}
	names := map[string]bool{}
	for _, p := range sampleProducts {
		categories[p.Category] = true
		if names[p.Name] {
			t.Errorf("duplicate sample name %q (the seed matches by name)", p.Name)
		}
		names[p.Name] = true
		if p.PriceHTCents <= 0 {
			t.Errorf("%q has no price", p.Name)
		}
	}
	if len(categories) < 3 || len(sampleProducts) < 10 {
		t.Errorf("want at least 10 products in 3 categories, got %d in %d", len(sampleProducts), len(categories))
	}
}

func int64ptr(v int64) *int64 { return &v }

func TestCatalogCreateValidation(t *testing.T) {
	tests := []struct {
		name string
		in   domain.NewProduct
		ok   bool
	}{
		{"valid", domain.NewProduct{Name: "Mug", PriceHTCents: 1500}, true},
		{"free product is allowed", domain.NewProduct{Name: "Sticker", PriceHTCents: 0}, true},
		{"empty name", domain.NewProduct{Name: "   ", PriceHTCents: 100}, false},
		{"negative price", domain.NewProduct{Name: "Mug", PriceHTCents: -1}, false},
		{"absurd price", domain.NewProduct{Name: "Mug", PriceHTCents: maxPriceHTCents + 1}, false},
		{"name too long", domain.NewProduct{Name: strings.Repeat("x", maxProductNameLength+1)}, false},
		{"description too long", domain.NewProduct{Name: "Mug", Description: strings.Repeat("x", maxProductDescriptionLength+1)}, false},
		{"category too long", domain.NewProduct{Name: "Mug", Category: strings.Repeat("x", maxProductCategoryLength+1)}, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			products := &fakeProducts{byName: map[string]domain.Product{}}
			_, err := NewCatalogService(products).Create(context.Background(), tc.in)
			if tc.ok && err != nil {
				t.Errorf("unexpected error: %v", err)
			}
			if !tc.ok {
				if !errors.Is(err, domain.ErrInvalidInput) {
					t.Errorf("got %v, want ErrInvalidInput", err)
				}
				if len(products.byName) != 0 {
					t.Error("an invalid product must not be stored")
				}
			}
		})
	}
}

func TestCatalogCreateTrimsTheFields(t *testing.T) {
	products := &fakeProducts{byName: map[string]domain.Product{}}
	_, err := NewCatalogService(products).Create(context.Background(),
		domain.NewProduct{Name: "  Desk lamp ", Category: " Hardware  ", PriceHTCents: 2000})
	if err != nil {
		t.Fatal(err)
	}
	if p, ok := products.byName["Desk lamp"]; !ok || p.Category != "Hardware" {
		t.Errorf("stored products: %+v", products.byName)
	}
}

func TestCatalogSearchValidation(t *testing.T) {
	svc := NewCatalogService(&fakeProducts{byName: map[string]domain.Product{}})
	ctx := context.Background()

	bad := []domain.ProductSearch{
		{MinPriceTTC: int64ptr(-1)},
		{MaxPriceTTC: int64ptr(-5)},
		{MinPriceTTC: int64ptr(500), MaxPriceTTC: int64ptr(100)},
	}
	for _, q := range bad {
		if _, err := svc.Search(ctx, q); !errors.Is(err, domain.ErrInvalidInput) {
			t.Errorf("%+v: got %v, want ErrInvalidInput", q, err)
		}
	}

	good := domain.ProductSearch{Q: "mug", MinPriceTTC: int64ptr(100), MaxPriceTTC: int64ptr(100)}
	if _, err := svc.Search(ctx, good); err != nil {
		t.Errorf("min == max is a valid range: %v", err)
	}
}

func TestCatalogGetNormalizesTheBusinessID(t *testing.T) {
	products := &fakeProducts{byName: map[string]domain.Product{}}
	if _, err := NewCatalogService(products).GetByBusinessID(context.Background(), "  pdt-7d2k8n "); err != nil {
		t.Fatal(err)
	}
	if len(products.lookedUpByID) != 1 || products.lookedUpByID[0] != "PDT-7D2K8N" {
		t.Errorf("looked up %v", products.lookedUpByID)
	}
}
