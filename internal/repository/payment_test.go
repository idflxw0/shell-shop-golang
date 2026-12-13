package repository

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/idflxw0/shell-shop-golang/internal/domain"
	"github.com/idflxw0/shell-shop-golang/internal/service"
)

// slowGateway takes long enough for a second payment to start while the first is running.
type slowGateway struct{ charges atomic.Int32 }

func (g *slowGateway) Charge(context.Context, domain.Charge) (string, error) {
	g.charges.Add(1)
	time.Sleep(300 * time.Millisecond)
	return "pi_slow", nil
}

func (g *slowGateway) Refund(context.Context, string) error { return nil }

// The lock that prevents a double charge is in the database, so this uses the real one.
func TestPayingTheSameCartTwiceAtOnceChargesOnce(t *testing.T) {
	f := newOrderFixture(t)
	ctx := context.Background()
	carts := NewCartRepo(f.db)
	cart, err := carts.GetOrCreate(ctx, f.client.ID)
	if err != nil {
		t.Fatal(err)
	}
	if err := carts.AddItem(ctx, cart.ID, f.keyboard.ID, 1); err != nil {
		t.Fatal(err)
	}
	gateway := &slowGateway{}
	svc := service.NewOrderService(f.orders, carts, NewTransactor(f.db), gateway)
	card := service.PayInput{CardNumber: "4111111111111111", ExpMonth: 12, ExpYear: time.Now().Year() + 1, CVC: "123"}

	var wg sync.WaitGroup
	errs := make([]error, 2)
	for i := range errs {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, errs[i] = svc.Pay(ctx, f.client.ID, card)
		}()
	}
	wg.Wait()

	if n := gateway.charges.Load(); n != 1 {
		t.Errorf("the card must be charged once, got %d", n)
	}
	if (errs[0] == nil) == (errs[1] == nil) {
		t.Errorf("exactly one payment must succeed: %v", errs)
	}
	var orders int
	if err := f.db.QueryRow(`SELECT count(*) FROM orders`).Scan(&orders); err != nil || orders != 1 {
		t.Errorf("orders: %d, %v", orders, err)
	}
}

func TestACartChangeWaitsForThePaymentInProgress(t *testing.T) {
	f := newOrderFixture(t)
	ctx := context.Background()
	carts := NewCartRepo(f.db)
	cart, err := carts.GetOrCreate(ctx, f.client.ID)
	if err != nil {
		t.Fatal(err)
	}
	if err := carts.AddItem(ctx, cart.ID, f.keyboard.ID, 1); err != nil {
		t.Fatal(err)
	}

	added := make(chan error, 1)
	// What a payment does: lock the cart, work, empty it, commit.
	err = NewTransactor(f.db).WithinTx(ctx, func(tx context.Context) error {
		if err := carts.Lock(tx, cart.ID); err != nil {
			return err
		}
		go func() { added <- carts.AddItem(ctx, cart.ID, f.keyboard.ID, 1) }()
		time.Sleep(300 * time.Millisecond)
		return carts.Clear(tx, cart.ID)
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := <-added; err != nil {
		t.Fatal(err)
	}

	after, err := carts.WithItems(ctx, cart.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(after.Items) != 1 || after.Items[0].Qty != 1 {
		t.Errorf("the unit added during the payment must be in the new cart: %+v", after.Items)
	}
}
