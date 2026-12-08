package repository

import (
	"context"
	"database/sql"
	"errors"
	"regexp"
	"testing"

	"github.com/idflxw0/shell-shop-golang/internal/domain"
)

// orderFixture creates a client, an admin and two products.
type orderFixture struct {
	db              *sql.DB
	orders          *OrderRepo
	products        *ProductRepo
	client, admin   domain.User
	keyboard, cable domain.Product
}

func newOrderFixture(t *testing.T) orderFixture {
	t.Helper()
	db := newTestDB(t)
	ctx := context.Background()
	users := NewUserRepo(db)

	mkUser := func(name, role string) domain.User {
		u, err := users.Create(ctx, domain.NewUser{
			Username: name, FirstName: name, LastName: "Test", Email: name + "@example.com",
			Role: role, PasswordHash: []byte("h"), PasswordSalt: []byte("s"),
		})
		if err != nil {
			t.Fatal(err)
		}
		return u
	}
	products := NewProductRepo(db)
	keyboard, err := products.Create(ctx, domain.NewProduct{Name: "Keyboard", PriceHTCents: 5000})
	if err != nil {
		t.Fatal(err)
	}
	cable, err := products.Create(ctx, domain.NewProduct{Name: "Cable", PriceHTCents: 1000})
	if err != nil {
		t.Fatal(err)
	}
	return orderFixture{
		db: db, orders: NewOrderRepo(db), products: products,
		client: mkUser("client", domain.RoleClient), admin: mkUser("admin", domain.RoleAdmin),
		keyboard: keyboard, cable: cable,
	}
}

func (f orderFixture) newOrder(status domain.Status) domain.NewOrder {
	basket := "BSK-ABC123"
	return domain.NewOrder{
		UserID: f.client.ID, BasketID: &basket, Status: status, ChangedBy: f.client.ID,
		Items: []domain.NewOrderItem{
			{ProductID: f.keyboard.ID, NameSnapshot: f.keyboard.Name, UnitHTCents: f.keyboard.PriceHTCents, UnitTTCCents: f.keyboard.PriceTTCCents, Qty: 2},
			{ProductID: f.cable.ID, NameSnapshot: f.cable.Name, UnitHTCents: f.cable.PriceHTCents, UnitTTCCents: f.cable.PriceTTCCents, Qty: 3},
		},
	}
}

func TestOrderRepo_Create(t *testing.T) {
	f := newOrderFixture(t)
	ctx := context.Background()

	o, err := f.orders.Create(ctx, f.newOrder(domain.StatusPaid))
	if err != nil {
		t.Fatal(err)
	}

	if !regexp.MustCompile(`^CMD-[0-9A-HJKMNP-TV-Z]{6}$`).MatchString(o.BusinessID) {
		t.Errorf("bad business id %q", o.BusinessID)
	}
	if o.Status != domain.StatusPaid || o.UserID != f.client.ID || o.CreatedAt.IsZero() {
		t.Errorf("order: %+v", o)
	}
	if o.BasketID == nil || *o.BasketID != "BSK-ABC123" || o.CancelReason != nil {
		t.Errorf("basket %v, cancel reason %v", o.BasketID, o.CancelReason)
	}
	// 2 × 60.00 + 3 × 12.00 = 156.00
	if o.TotalTTCCents != 15600 {
		t.Errorf("total: got %d, want 15600", o.TotalTTCCents)
	}
	if len(o.Items) != 2 || o.Items[0].NameSnapshot != "Keyboard" || o.Items[0].Qty != 2 || o.Items[0].UnitTTCCents != 6000 {
		t.Errorf("items: %+v", o.Items)
	}
	if len(o.History) != 1 || o.History[0].From != nil || o.History[0].To != domain.StatusPaid || o.History[0].ChangedBy != f.client.ID {
		t.Errorf("history: %+v", o.History)
	}

	if o.PaymentRef != nil {
		t.Errorf("no payment reference was given: %v", o.PaymentRef)
	}
	paid := f.newOrder(domain.StatusPaid)
	ref := "pi_test_123"
	paid.PaymentRef = &ref
	withRef, err := f.orders.Create(ctx, paid)
	if err != nil {
		t.Fatal(err)
	}
	if withRef.PaymentRef == nil || *withRef.PaymentRef != ref {
		t.Errorf("the payment reference must be stored: %v", withRef.PaymentRef)
	}
	if found, err := f.orders.FindByBusinessID(ctx, withRef.BusinessID); err != nil || found.PaymentRef == nil || *found.PaymentRef != ref {
		t.Errorf("and read back: %+v, %v", found, err)
	}

	// An order created by an administrator has no basket.
	adminOrder := f.newOrder(domain.StatusPending)
	adminOrder.BasketID, adminOrder.ChangedBy = nil, f.admin.ID
	o2, err := f.orders.Create(ctx, adminOrder)
	if err != nil {
		t.Fatal(err)
	}
	if o2.BasketID != nil || o2.Status != domain.StatusPending || o2.BusinessID == o.BusinessID {
		t.Errorf("admin order: %+v", o2)
	}
}

func TestOrderRepo_CreateRejectsInvalidOrders(t *testing.T) {
	f := newOrderFixture(t)
	ctx := context.Background()

	bad := f.newOrder(domain.StatusDelivered)
	if _, err := f.orders.Create(ctx, bad); !errors.Is(err, domain.ErrInvalidInput) {
		t.Errorf("final status: got %v, want ErrInvalidInput", err)
	}
	empty := f.newOrder(domain.StatusPaid)
	empty.Items = nil
	if _, err := f.orders.Create(ctx, empty); !errors.Is(err, domain.ErrInvalidInput) {
		t.Errorf("no items: got %v, want ErrInvalidInput", err)
	}
	var count int
	if err := f.db.QueryRow(`SELECT count(*) FROM orders`).Scan(&count); err != nil || count != 0 {
		t.Errorf("no order may be stored: %d, %v", count, err)
	}
}

func TestOrderRepo_FindAndList(t *testing.T) {
	f := newOrderFixture(t)
	ctx := context.Background()

	first, _ := f.orders.Create(ctx, f.newOrder(domain.StatusPaid))
	second, _ := f.orders.Create(ctx, f.newOrder(domain.StatusPending))

	// Another user's order must not show up.
	other := f.newOrder(domain.StatusPaid)
	other.UserID, other.ChangedBy = f.admin.ID, f.admin.ID
	if _, err := f.orders.Create(ctx, other); err != nil {
		t.Fatal(err)
	}

	got, err := f.orders.FindByBusinessID(ctx, first.BusinessID)
	if err != nil || got.ID != first.ID || len(got.Items) != 2 || len(got.History) != 1 {
		t.Errorf("FindByBusinessID: %+v, %v", got, err)
	}
	if _, err := f.orders.FindByBusinessID(ctx, "CMD-ZZZZZZ"); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("unknown order: got %v, want ErrNotFound", err)
	}

	list, err := f.orders.ListForUser(ctx, f.client.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 2 || list[0].ID != second.ID || list[1].ID != first.ID {
		t.Errorf("ListForUser must return the user's orders, newest first: %+v", list)
	}
	if list[0].Items != nil || list[0].History != nil {
		t.Error("the list is a summary, without lines or history")
	}
	if none, err := f.orders.ListForUser(ctx, 99999); err != nil || len(none) != 0 {
		t.Errorf("a user without orders: %v, %v", none, err)
	}
}

func TestOrderRepo_ListAll(t *testing.T) {
	f := newOrderFixture(t)
	ctx := context.Background()

	mine, _ := f.orders.Create(ctx, f.newOrder(domain.StatusPaid))
	other := f.newOrder(domain.StatusPending)
	other.UserID, other.ChangedBy = f.admin.ID, f.admin.ID
	theirs, err := f.orders.Create(ctx, other)
	if err != nil {
		t.Fatal(err)
	}

	all, err := f.orders.ListAll(ctx, nil)
	if err != nil || len(all) != 2 || all[0].ID != theirs.ID || all[1].ID != mine.ID {
		t.Errorf("all orders, newest first: %+v, %v", all, err)
	}
	if all[0].UserID != f.admin.ID || all[1].UserID != f.client.ID {
		t.Error("each order carries its owner")
	}
	if all[0].Items != nil || all[0].History != nil {
		t.Error("the list is a summary, without lines or history")
	}

	one, err := f.orders.ListAll(ctx, &f.client.ID)
	if err != nil || len(one) != 1 || one[0].ID != mine.ID {
		t.Errorf("filtered on a user: %+v, %v", one, err)
	}
	nobody := int64(99999)
	if none, err := f.orders.ListAll(ctx, &nobody); err != nil || len(none) != 0 {
		t.Errorf("a user without orders: %v, %v", none, err)
	}
}

func TestOrderRepo_UpdateStatusRecordsTheHistory(t *testing.T) {
	f := newOrderFixture(t)
	ctx := context.Background()
	o, _ := f.orders.Create(ctx, f.newOrder(domain.StatusPaid))

	o, err := f.orders.UpdateStatus(ctx, o.ID, domain.StatusPaid, domain.StatusShipping, "", f.admin.ID)
	if err != nil {
		t.Fatal(err)
	}
	o, err = f.orders.UpdateStatus(ctx, o.ID, domain.StatusShipping, domain.StatusDelivered, "", f.admin.ID)
	if err != nil {
		t.Fatal(err)
	}

	if o.Status != domain.StatusDelivered || len(o.History) != 3 {
		t.Fatalf("status %q, %d history rows (want 3)", o.Status, len(o.History))
	}
	want := []struct {
		from *domain.Status
		to   domain.Status
		by   int64
	}{
		{nil, domain.StatusPaid, f.client.ID},
		{statusPtr(domain.StatusPaid), domain.StatusShipping, f.admin.ID},
		{statusPtr(domain.StatusShipping), domain.StatusDelivered, f.admin.ID},
	}
	for i, w := range want {
		h := o.History[i]
		sameFrom := (h.From == nil && w.from == nil) || (h.From != nil && w.from != nil && *h.From == *w.from)
		if !sameFrom || h.To != w.to || h.ChangedBy != w.by {
			t.Errorf("history[%d]: %+v, want from %v to %q by %d", i, h, w.from, w.to, w.by)
		}
	}
}

func statusPtr(s domain.Status) *domain.Status { return &s }

func TestOrderRepo_Cancel(t *testing.T) {
	f := newOrderFixture(t)
	ctx := context.Background()
	o, _ := f.orders.Create(ctx, f.newOrder(domain.StatusPaid))

	if _, err := f.orders.UpdateStatus(ctx, o.ID, domain.StatusPaid, domain.StatusCancelled, "  ", f.admin.ID); !errors.Is(err, domain.ErrInvalidInput) {
		t.Errorf("cancelling without a reason: got %v, want ErrInvalidInput", err)
	}

	o, err := f.orders.UpdateStatus(ctx, o.ID, domain.StatusPaid, domain.StatusCancelled, "out of stock", f.admin.ID)
	if err != nil {
		t.Fatal(err)
	}
	if o.Status != domain.StatusCancelled || o.CancelReason == nil || *o.CancelReason != "out of stock" {
		t.Errorf("cancelled order: %+v", o)
	}
	last := o.History[len(o.History)-1]
	if last.Reason == nil || *last.Reason != "out of stock" {
		t.Errorf("the reason must be in the history: %+v", last)
	}
	// Final: nothing leaves "annulé".
	if _, err := f.orders.UpdateStatus(ctx, o.ID, domain.StatusCancelled, domain.StatusPaid, "", f.admin.ID); !errors.Is(err, domain.ErrInvalidTransition) {
		t.Errorf("leaving a final status: got %v, want ErrInvalidTransition", err)
	}
}

func TestOrderRepo_UpdateStatusErrors(t *testing.T) {
	f := newOrderFixture(t)
	ctx := context.Background()
	o, _ := f.orders.Create(ctx, f.newOrder(domain.StatusPending))

	// A forbidden transition changes nothing.
	if _, err := f.orders.UpdateStatus(ctx, o.ID, domain.StatusPending, domain.StatusDelivered, "", f.admin.ID); !errors.Is(err, domain.ErrInvalidTransition) {
		t.Errorf("got %v, want ErrInvalidTransition", err)
	}
	got, _ := f.orders.FindByBusinessID(ctx, o.BusinessID)
	if got.Status != domain.StatusPending || len(got.History) != 1 {
		t.Errorf("a rejected change must leave the order untouched: %+v", got)
	}

	// A stale "from" (the order has moved on) is a conflict, not a silent overwrite.
	if _, err := f.orders.UpdateStatus(ctx, o.ID, domain.StatusPending, domain.StatusPaid, "", f.admin.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := f.orders.UpdateStatus(ctx, o.ID, domain.StatusPending, domain.StatusCancelled, "late", f.admin.ID); !errors.Is(err, domain.ErrConflict) {
		t.Errorf("stale from: got %v, want ErrConflict", err)
	}

	if _, err := f.orders.UpdateStatus(ctx, 99999, domain.StatusPending, domain.StatusPaid, "", f.admin.ID); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("unknown order: got %v, want ErrNotFound", err)
	}
}

func TestOrderRepo_ItemsAreASnapshot(t *testing.T) {
	f := newOrderFixture(t)
	ctx := context.Background()
	o, _ := f.orders.Create(ctx, f.newOrder(domain.StatusPaid))

	// The price and the name change, then the product is deleted.
	if _, err := f.db.Exec(`UPDATE products SET name = 'Renamed', price_ht_cents = 99999 WHERE id = $1`, f.keyboard.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := f.db.Exec(`DELETE FROM products WHERE id = $1`, f.keyboard.ID); err != nil {
		t.Fatal(err)
	}

	got, err := f.orders.FindByBusinessID(ctx, o.BusinessID)
	if err != nil {
		t.Fatal(err)
	}
	line := got.Items[0]
	if line.NameSnapshot != "Keyboard" || line.UnitTTCCents != 6000 || got.TotalTTCCents != 15600 {
		t.Errorf("the order must keep what was bought: %+v, total %d", line, got.TotalTTCCents)
	}
	if line.ProductID != nil {
		t.Errorf("the product id must be NULL once the product is deleted, got %v", *line.ProductID)
	}
}
