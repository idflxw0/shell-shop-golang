package repository

import (
	"context"
	"errors"
	"regexp"
	"testing"

	"github.com/idflxw0/shell-shop-golang/internal/domain"
)

// cartFixture creates a user, two products and a cart.
type cartFixture struct {
	repo            *CartRepo
	cart            domain.Cart
	keyboard, cable domain.Product
}

func newCartFixture(t *testing.T) cartFixture {
	t.Helper()
	db := newTestDB(t)
	ctx := context.Background()

	u, err := NewUserRepo(db).Create(ctx, domain.NewUser{
		Username: "shopper", FirstName: "Sam", LastName: "Hop", Email: "sam@example.com",
		Role: domain.RoleClient, PasswordHash: []byte("h"), PasswordSalt: []byte("s"),
	})
	if err != nil {
		t.Fatal(err)
	}
	products := NewProductRepo(db)
	keyboard, err := products.Create(ctx, domain.NewProduct{Name: "Keyboard", PriceHTCents: 5000}) // 60.00 TTC
	if err != nil {
		t.Fatal(err)
	}
	cable, err := products.Create(ctx, domain.NewProduct{Name: "Cable", PriceHTCents: 1000}) // 12.00 TTC
	if err != nil {
		t.Fatal(err)
	}

	repo := NewCartRepo(db)
	cart, err := repo.GetOrCreate(ctx, u.ID)
	if err != nil {
		t.Fatal(err)
	}
	return cartFixture{repo: repo, cart: cart, keyboard: keyboard, cable: cable}
}

func TestCartRepo_GetOrCreateIsIdempotent(t *testing.T) {
	f := newCartFixture(t)
	ctx := context.Background()

	if !regexp.MustCompile(`^BSK-[0-9A-HJKMNP-TV-Z]{6}$`).MatchString(f.cart.BusinessID) {
		t.Errorf("bad business id %q", f.cart.BusinessID)
	}
	again, err := f.repo.GetOrCreate(ctx, f.cart.UserID)
	if err != nil {
		t.Fatal(err)
	}
	if again.ID != f.cart.ID || again.BusinessID != f.cart.BusinessID {
		t.Errorf("the second call must return the same cart: %+v vs %+v", again, f.cart)
	}
}

func TestCartRepo_ItemsLifecycle(t *testing.T) {
	f := newCartFixture(t)
	ctx := context.Background()

	// Add, then add again: the quantity accumulates.
	if err := f.repo.AddItem(ctx, f.cart.ID, f.keyboard.ID, 1); err != nil {
		t.Fatal(err)
	}
	if err := f.repo.AddItem(ctx, f.cart.ID, f.keyboard.ID, 2); err != nil {
		t.Fatal(err)
	}
	if err := f.repo.AddItem(ctx, f.cart.ID, f.cable.ID, 4); err != nil {
		t.Fatal(err)
	}

	cart, err := f.repo.WithItems(ctx, f.cart.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(cart.Items) != 2 || cart.Items[0].Name != "Cable" || cart.Items[1].Name != "Keyboard" {
		t.Fatalf("unexpected items (ordered by name): %+v", cart.Items)
	}
	if cart.Items[1].Qty != 3 || cart.Items[0].Qty != 4 {
		t.Errorf("quantities: %+v", cart.Items)
	}
	if cart.Items[1].UnitTTCCents != 6000 || cart.Items[1].UnitHTCents != 5000 {
		t.Errorf("prices: %+v", cart.Items[1])
	}
	// 3 × 60.00 + 4 × 12.00 = 228.00
	if got := cart.TotalTTC(); got != 22800 {
		t.Errorf("TotalTTC: got %d, want 22800", got)
	}

	// Change a quantity.
	if err := f.repo.SetItemQty(ctx, f.cart.ID, f.keyboard.ID, 1); err != nil {
		t.Fatal(err)
	}
	cart, _ = f.repo.WithItems(ctx, f.cart.ID)
	if got := cart.TotalTTC(); got != 6000+4800 {
		t.Errorf("TotalTTC after SetItemQty: got %d", got)
	}

	// A quantity of 0 removes the line.
	if err := f.repo.SetItemQty(ctx, f.cart.ID, f.cable.ID, 0); err != nil {
		t.Fatal(err)
	}
	cart, _ = f.repo.WithItems(ctx, f.cart.ID)
	if len(cart.Items) != 1 || cart.Items[0].Name != "Keyboard" {
		t.Errorf("after removing the cable: %+v", cart.Items)
	}

	// Removing again (or a product that was never there) is harmless.
	if err := f.repo.RemoveItem(ctx, f.cart.ID, f.cable.ID); err != nil {
		t.Errorf("RemoveItem of a missing line: %v", err)
	}
	if err := f.repo.RemoveItem(ctx, f.cart.ID, f.keyboard.ID); err != nil {
		t.Fatal(err)
	}
	cart, _ = f.repo.WithItems(ctx, f.cart.ID)
	if len(cart.Items) != 0 || cart.TotalTTC() != 0 {
		t.Errorf("the cart should be empty: %+v", cart)
	}
}

func TestCartRepo_Errors(t *testing.T) {
	f := newCartFixture(t)
	ctx := context.Background()

	if err := f.repo.AddItem(ctx, f.cart.ID, 99999, 1); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("adding an unknown product: got %v, want ErrNotFound", err)
	}
	if err := f.repo.SetItemQty(ctx, f.cart.ID, f.keyboard.ID, 2); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("setting the quantity of a line that is not in the cart: got %v, want ErrNotFound", err)
	}
	if _, err := f.repo.WithItems(ctx, 99999); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("unknown cart: got %v, want ErrNotFound", err)
	}
	if _, err := f.repo.RotateBusinessID(ctx, 99999); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("rotating an unknown cart: got %v, want ErrNotFound", err)
	}
	// The database refuses a zero quantity too.
	if err := f.repo.AddItem(ctx, f.cart.ID, f.keyboard.ID, 0); err == nil {
		t.Error("a quantity of 0 must be rejected")
	}
}

func TestCartRepo_ClearAndRotate(t *testing.T) {
	f := newCartFixture(t)
	ctx := context.Background()

	f.repo.AddItem(ctx, f.cart.ID, f.keyboard.ID, 1)
	f.repo.AddItem(ctx, f.cart.ID, f.cable.ID, 2)

	newID, err := f.repo.RotateBusinessID(ctx, f.cart.ID)
	if err != nil {
		t.Fatal(err)
	}
	if newID == f.cart.BusinessID || !regexp.MustCompile(`^BSK-`).MatchString(newID) {
		t.Errorf("rotated id %q (old %q)", newID, f.cart.BusinessID)
	}

	if err := f.repo.Clear(ctx, f.cart.ID); err != nil {
		t.Fatal(err)
	}
	cart, err := f.repo.WithItems(ctx, f.cart.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(cart.Items) != 0 || cart.BusinessID != newID {
		t.Errorf("after Clear: %+v", cart)
	}
}
