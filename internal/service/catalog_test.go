package service

import (
	"context"
	"testing"

	"github.com/idflxw0/shell-shop-golang/internal/domain"
)

// fakeProducts keeps products in memory; it implements only what the seed uses.
type fakeProducts struct {
	domain.ProductRepository
	byName map[string]domain.Product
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
