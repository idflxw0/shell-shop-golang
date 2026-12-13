package service

import (
	"context"
	"errors"
	"sort"
	"testing"

	"github.com/idflxw0/shell-shop-golang/internal/domain"
)

// fakeCartRepo keeps carts in memory. Products are a fixed catalog.
type fakeCartRepo struct {
	domain.CartRepository
	catalog map[int64]domain.Product
	cartIDs map[int64]int64         // user id -> cart id
	lines   map[int64]map[int64]int // cart id -> product id -> qty
	bids    map[int64]string        // cart id -> BSK- id, once it has been rotated
	// outsideTx counts GetOrCreate and WithItems calls made with a context that does not carry the transaction.
	outsideTx int
	locked    []int64 // the carts locked by a payment
}

// bid returns the current BSK- id of a cart.
func (f *fakeCartRepo) bid(cartID int64) string {
	if v, ok := f.bids[cartID]; ok {
		return v
	}
	return "BSK-TEST00"
}

func newFakeCartRepo() *fakeCartRepo {
	return &fakeCartRepo{
		catalog: map[int64]domain.Product{
			1: {ID: 1, BusinessID: "PDT-AAAAAA", Name: "Keyboard", PriceHTCents: 5000, PriceTTCCents: 6000},
			2: {ID: 2, BusinessID: "PDT-BBBBBB", Name: "Cable", PriceHTCents: 1000, PriceTTCCents: 1200},
		},
		cartIDs: map[int64]int64{},
		lines:   map[int64]map[int64]int{},
		bids:    map[int64]string{},
	}
}

func (f *fakeCartRepo) GetOrCreate(ctx context.Context, userID int64) (domain.Cart, error) {
	if !inFakeTx(ctx) {
		f.outsideTx++
	}
	id, ok := f.cartIDs[userID]
	if !ok {
		id = int64(len(f.cartIDs) + 1)
		f.cartIDs[userID] = id
		f.lines[id] = map[int64]int{}
	}
	return domain.Cart{ID: id, UserID: userID, BusinessID: f.bid(id)}, nil
}

func (f *fakeCartRepo) WithItems(ctx context.Context, cartID int64) (domain.Cart, error) {
	if !inFakeTx(ctx) {
		f.outsideTx++
	}
	cart := domain.Cart{ID: cartID, BusinessID: f.bid(cartID)}
	for productID, qty := range f.lines[cartID] {
		p := f.catalog[productID]
		cart.Items = append(cart.Items, domain.CartItem{
			ProductID: p.ID, ProductBusinessID: p.BusinessID, Name: p.Name,
			UnitHTCents: p.PriceHTCents, UnitTTCCents: p.PriceTTCCents, Qty: qty,
		})
	}
	sort.Slice(cart.Items, func(i, j int) bool { return cart.Items[i].Name < cart.Items[j].Name })
	return cart, nil
}

func (f *fakeCartRepo) AddItem(ctx context.Context, cartID, productID int64, qty int) error {
	if _, ok := f.catalog[productID]; !ok {
		return domain.ErrNotFound
	}
	f.lines[cartID][productID] += qty
	return nil
}

func (f *fakeCartRepo) SetItemQty(ctx context.Context, cartID, productID int64, qty int) error {
	if qty <= 0 {
		delete(f.lines[cartID], productID)
		return nil
	}
	if _, ok := f.lines[cartID][productID]; !ok {
		return domain.ErrNotFound
	}
	f.lines[cartID][productID] = qty
	return nil
}

func (f *fakeCartRepo) RemoveItem(ctx context.Context, cartID, productID int64) error {
	delete(f.lines[cartID], productID)
	return nil
}

func TestCartService_Flow(t *testing.T) {
	ctx := context.Background()
	svc := NewCartService(newFakeCartRepo())

	cart, err := svc.Get(ctx, 7)
	if err != nil || len(cart.Items) != 0 || cart.TotalTTC() != 0 {
		t.Fatalf("a new cart must be empty: %+v, %v", cart, err)
	}

	if _, err := svc.AddItem(ctx, 7, 1, 1); err != nil {
		t.Fatal(err)
	}
	cart, err = svc.AddItem(ctx, 7, 1, 2) // the line accumulates: 3 keyboards
	if err != nil {
		t.Fatal(err)
	}
	cart, err = svc.AddItem(ctx, 7, 2, 4)
	if err != nil {
		t.Fatal(err)
	}
	// 3 × 60.00 + 4 × 12.00 = 228.00
	if got := cart.TotalTTC(); got != 22800 || len(cart.Items) != 2 {
		t.Errorf("after adding: total %d, items %+v", got, cart.Items)
	}

	cart, err = svc.SetItemQty(ctx, 7, 1, 1)
	if err != nil || cart.TotalTTC() != 6000+4800 {
		t.Errorf("after SetItemQty: total %d, %v", cart.TotalTTC(), err)
	}

	cart, err = svc.SetItemQty(ctx, 7, 2, 0) // 0 removes the line
	if err != nil || len(cart.Items) != 1 || cart.Items[0].Name != "Keyboard" {
		t.Errorf("after qty 0: %+v, %v", cart.Items, err)
	}

	cart, err = svc.RemoveItem(ctx, 7, 1)
	if err != nil || len(cart.Items) != 0 {
		t.Errorf("after RemoveItem: %+v, %v", cart.Items, err)
	}
	if _, err := svc.RemoveItem(ctx, 7, 1); err != nil {
		t.Errorf("removing a line twice must not fail: %v", err)
	}
}

func TestCartService_IsPerUser(t *testing.T) {
	ctx := context.Background()
	svc := NewCartService(newFakeCartRepo())

	if _, err := svc.AddItem(ctx, 1, 1, 2); err != nil {
		t.Fatal(err)
	}
	other, err := svc.Get(ctx, 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(other.Items) != 0 {
		t.Errorf("a second user must see an independent cart, got %+v", other.Items)
	}
}

func TestCartService_Errors(t *testing.T) {
	ctx := context.Background()
	svc := NewCartService(newFakeCartRepo())

	for _, qty := range []int{0, -3, maxItemQty + 1} {
		if _, err := svc.AddItem(ctx, 1, 1, qty); !errors.Is(err, domain.ErrInvalidInput) {
			t.Errorf("AddItem qty %d: got %v, want ErrInvalidInput", qty, err)
		}
	}
	if _, err := svc.AddItem(ctx, 1, 99, 1); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("unknown product: got %v, want ErrNotFound", err)
	}
	if _, err := svc.SetItemQty(ctx, 1, 1, 2); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("line not in the cart: got %v, want ErrNotFound", err)
	}
	if _, err := svc.SetItemQty(ctx, 1, 1, maxItemQty+1); !errors.Is(err, domain.ErrInvalidInput) {
		t.Errorf("qty too large: got %v, want ErrInvalidInput", err)
	}
}
