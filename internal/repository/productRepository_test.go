package repository

import (
	"context"
	"errors"
	"regexp"
	"testing"

	"github.com/idflxw0/shell-shop-golang/internal/domain"
)

func int64p(v int64) *int64 { return &v }

func names(products []domain.Product) []string {
	out := make([]string, len(products))
	for i, p := range products {
		out[i] = p.Name
	}
	return out
}

func equalStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func TestProductRepo_CreateComputesTTCAndBusinessID(t *testing.T) {
	repo := NewProductRepo(newTestDB(t))
	ctx := context.Background()

	// HT cents → TTC cents (20% VAT, rounded half up).
	tests := []struct{ ht, ttc int64 }{
		{0, 0}, {1, 1}, {4, 5}, {1000, 1200}, {8333, 10000}, {1999, 2399},
	}
	for _, tc := range tests {
		p, err := repo.Create(ctx, domain.NewProduct{Name: "item", PriceHTCents: tc.ht})
		if err != nil {
			t.Fatal(err)
		}
		if p.PriceTTCCents != tc.ttc {
			t.Errorf("HT %d: got TTC %d, want %d", tc.ht, p.PriceTTCCents, tc.ttc)
		}
		if !regexp.MustCompile(`^PDT-[0-9A-HJKMNP-TV-Z]{6}$`).MatchString(p.BusinessID) {
			t.Errorf("bad business id %q", p.BusinessID)
		}
		if p.ID == 0 || p.CreatedAt.IsZero() {
			t.Errorf("id and created_at must be filled in: %+v", p)
		}
	}
}

func TestProductRepo_Find(t *testing.T) {
	repo := NewProductRepo(newTestDB(t))
	ctx := context.Background()

	created, err := repo.Create(ctx, domain.NewProduct{
		Name: "Keyboard", Description: "Clicky", Category: "Hardware", PriceHTCents: 5000,
	})
	if err != nil {
		t.Fatal(err)
	}

	byID, err := repo.FindByID(ctx, created.ID)
	if err != nil || byID.BusinessID != created.BusinessID || byID.Description != "Clicky" {
		t.Errorf("FindByID: got %+v, %v", byID, err)
	}
	byBID, err := repo.FindByBusinessID(ctx, created.BusinessID)
	if err != nil || byBID.ID != created.ID {
		t.Errorf("FindByBusinessID: got %+v, %v", byBID, err)
	}
	byName, err := repo.FindByName(ctx, "Keyboard")
	if err != nil || byName.ID != created.ID {
		t.Errorf("FindByName: got %+v, %v", byName, err)
	}

	if _, err := repo.FindByID(ctx, 999); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("unknown id: got %v, want ErrNotFound", err)
	}
	if _, err := repo.FindByBusinessID(ctx, "PDT-ZZZZZZ"); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("unknown business id: got %v, want ErrNotFound", err)
	}
	if _, err := repo.FindByName(ctx, "Nope"); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("unknown name: got %v, want ErrNotFound", err)
	}
}

func TestProductRepo_FindByIDs(t *testing.T) {
	repo := NewProductRepo(newTestDB(t))
	ctx := context.Background()

	a, _ := repo.Create(ctx, domain.NewProduct{Name: "a", PriceHTCents: 100})
	b, _ := repo.Create(ctx, domain.NewProduct{Name: "b", PriceHTCents: 200})
	repo.Create(ctx, domain.NewProduct{Name: "c", PriceHTCents: 300})

	got, err := repo.FindByIDs(ctx, []int64{b.ID, a.ID, 999})
	if err != nil {
		t.Fatal(err)
	}
	if !equalStrings(names(got), []string{"a", "b"}) {
		t.Errorf("got %v, want [a b] (unknown ids are skipped)", names(got))
	}
	if none, err := repo.FindByIDs(ctx, nil); err != nil || len(none) != 0 {
		t.Errorf("empty input: got %v, %v", none, err)
	}
}

func TestProductRepo_Search(t *testing.T) {
	repo := NewProductRepo(newTestDB(t))
	ctx := context.Background()

	seed := []domain.NewProduct{
		{Name: "Mechanical keyboard", Description: "Clicky switches", Category: "Hardware", PriceHTCents: 8333}, // 100.00 TTC
		{Name: "USB-C cable", Description: "1 m, braided", Category: "Hardware", PriceHTCents: 1000},            // 12.00 TTC
		{Name: "Hoodie", Description: "Hardware for your back", Category: "Clothing", PriceHTCents: 4000},       // 48.00 TTC
		{Name: "Discount 100% mug", Description: "Ceramic", Category: "Accessories", PriceHTCents: 1500},        // 18.00 TTC
	}
	for _, p := range seed {
		if _, err := repo.Create(ctx, p); err != nil {
			t.Fatal(err)
		}
	}

	tests := []struct {
		name   string
		search domain.ProductSearch
		want   []string
	}{
		{"no criteria lists everything by name", domain.ProductSearch{}, []string{"Discount 100% mug", "Hoodie", "Mechanical keyboard", "USB-C cable"}},
		{"text is case-insensitive on the name", domain.ProductSearch{Q: "KEYBOARD"}, []string{"Mechanical keyboard"}},
		{"text matches the description", domain.ProductSearch{Q: "braided"}, []string{"USB-C cable"}},
		{"text matches the category", domain.ProductSearch{Q: "cloth"}, []string{"Hoodie"}},
		{"text matches several fields", domain.ProductSearch{Q: "hardware"}, []string{"Hoodie", "Mechanical keyboard", "USB-C cable"}},
		{"a number matches the TTC price", domain.ProductSearch{Q: "10000"}, []string{"Mechanical keyboard"}},
		{"a number matches the HT price", domain.ProductSearch{Q: "1000"}, []string{"USB-C cable"}},
		{"category is exact", domain.ProductSearch{Category: "Hardware"}, []string{"Mechanical keyboard", "USB-C cable"}},
		{"category is not a substring match", domain.ProductSearch{Category: "Hard"}, nil},
		{"minimum TTC price", domain.ProductSearch{MinPriceTTC: int64p(4800)}, []string{"Hoodie", "Mechanical keyboard"}},
		{"maximum TTC price", domain.ProductSearch{MaxPriceTTC: int64p(1800)}, []string{"Discount 100% mug", "USB-C cable"}},
		{"price range", domain.ProductSearch{MinPriceTTC: int64p(1200), MaxPriceTTC: int64p(4800)}, []string{"Discount 100% mug", "Hoodie", "USB-C cable"}},
		{"criteria combine", domain.ProductSearch{Q: "hardware", MaxPriceTTC: int64p(1200)}, []string{"USB-C cable"}},
		{"a percent sign is searched literally", domain.ProductSearch{Q: "100%"}, []string{"Discount 100% mug"}},
		{"an underscore is not a wildcard", domain.ProductSearch{Q: "_"}, nil},
		{"no match", domain.ProductSearch{Q: "banana"}, nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := repo.Search(ctx, tc.search)
			if err != nil {
				t.Fatal(err)
			}
			if !equalStrings(names(got), tc.want) {
				t.Errorf("got %v, want %v", names(got), tc.want)
			}
		})
	}
}
