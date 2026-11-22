package repository

import (
	"context"
	"errors"
	"testing"

	"github.com/idflxw0/shell-shop-golang/internal/domain"
)

func TestTransactor_CommitsWhenTheFunctionSucceeds(t *testing.T) {
	db := newTestDB(t)
	ctx := context.Background()
	products := NewProductRepo(db)

	err := NewTransactor(db).WithinTx(ctx, func(ctx context.Context) error {
		_, err := products.Create(ctx, domain.NewProduct{Name: "Committed", PriceHTCents: 100})
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := products.FindByName(ctx, "Committed"); err != nil {
		t.Errorf("the product must be stored after a commit: %v", err)
	}
}

func TestTransactor_RollsBackEverythingOnError(t *testing.T) {
	f := newOrderFixture(t)
	ctx := context.Background()
	carts := NewCartRepo(f.db)
	cart, err := carts.GetOrCreate(ctx, f.client.ID)
	if err != nil {
		t.Fatal(err)
	}
	if err := carts.AddItem(ctx, cart.ID, f.keyboard.ID, 2); err != nil {
		t.Fatal(err)
	}
	oldBusinessID := cart.BusinessID

	boom := errors.New("boom")
	err = NewTransactor(f.db).WithinTx(ctx, func(ctx context.Context) error {
		// What a payment does: create the order, empty the cart, give it a new id...
		if _, err := f.orders.Create(ctx, f.newOrder(domain.StatusPaid)); err != nil {
			return err
		}
		if err := carts.Clear(ctx, cart.ID); err != nil {
			return err
		}
		if _, err := carts.RotateBusinessID(ctx, cart.ID); err != nil {
			return err
		}
		// ...and then something fails.
		return boom
	})
	if !errors.Is(err, boom) {
		t.Fatalf("got %v, want the function's error", err)
	}

	// Nothing of it must be visible.
	orders, err := f.orders.ListForUser(ctx, f.client.ID)
	if err != nil || len(orders) != 0 {
		t.Errorf("no order may remain: %v, %v", orders, err)
	}
	after, err := carts.WithItems(ctx, cart.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(after.Items) != 1 || after.Items[0].Qty != 2 || after.BusinessID != oldBusinessID {
		t.Errorf("the cart must be untouched: %+v", after)
	}
}

func TestTransactor_ReadsItsOwnWritesAndCanBeNested(t *testing.T) {
	f := newOrderFixture(t)
	ctx := context.Background()
	tx := NewTransactor(f.db)

	err := tx.WithinTx(ctx, func(ctx context.Context) error {
		o, err := f.orders.Create(ctx, f.newOrder(domain.StatusPaid))
		if err != nil {
			return err
		}
		// Inside the transaction the new order is visible...
		if _, err := f.orders.FindByBusinessID(ctx, o.BusinessID); err != nil {
			t.Errorf("an order must be readable inside its own transaction: %v", err)
		}
		// ...a nested call joins the same transaction instead of starting another.
		return tx.WithinTx(ctx, func(ctx context.Context) error {
			_, err := f.orders.UpdateStatus(ctx, o.ID, domain.StatusPaid, domain.StatusShipping, "", f.admin.ID)
			return err
		})
	})
	if err != nil {
		t.Fatal(err)
	}
	orders, _ := f.orders.ListForUser(ctx, f.client.ID)
	if len(orders) != 1 || orders[0].Status != domain.StatusShipping {
		t.Errorf("committed orders: %+v", orders)
	}
}
