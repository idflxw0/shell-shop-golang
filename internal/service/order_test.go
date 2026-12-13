package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/idflxw0/shell-shop-golang/internal/domain"
)

// fakeTxKey marks a context as carrying the (fake) transaction.
type fakeTxKey struct{}

func inFakeTx(ctx context.Context) bool {
	return ctx.Value(fakeTxKey{}) != nil
}

// fakeTransactor runs the function and marks the context it passes down.
// (An in-memory fake cannot roll back; the real rollback is tested in the repository package.)
type fakeTransactor struct {
	calls int
}

func (f *fakeTransactor) WithinTx(ctx context.Context, fn func(ctx context.Context) error) error {
	f.calls++
	return fn(context.WithValue(ctx, fakeTxKey{}, true))
}

// fakeOrderRepo records the orders it is asked to create.
type fakeOrderRepo struct {
	domain.OrderRepository
	created   []domain.NewOrder
	err       error
	outsideTx int
	byBID     map[string]domain.Order
	list      []domain.Order
	listedFor *int64
	updates   []string
}

func (f *fakeOrderRepo) Create(ctx context.Context, n domain.NewOrder) (domain.Order, error) {
	if !inFakeTx(ctx) {
		f.outsideTx++
	}
	if err := ctx.Err(); err != nil { // a real database refuses a cancelled request
		return domain.Order{}, err
	}
	if f.err != nil {
		return domain.Order{}, f.err
	}
	f.created = append(f.created, n)
	items := make([]domain.OrderItem, len(n.Items))
	for i, it := range n.Items {
		pid := it.ProductID
		items[i] = domain.OrderItem{ProductID: &pid, NameSnapshot: it.NameSnapshot, UnitHTCents: it.UnitHTCents, UnitTTCCents: it.UnitTTCCents, Qty: it.Qty}
	}
	return domain.Order{
		ID: 1, BusinessID: "CMD-TEST00", UserID: n.UserID, BasketID: n.BasketID, PaymentRef: n.PaymentRef, Status: n.Status,
		TotalTTCCents: n.TotalTTC(), Items: items,
	}, nil
}

func (f *fakeCartRepo) Lock(ctx context.Context, cartID int64) error {
	if !inFakeTx(ctx) {
		f.outsideTx++
	}
	f.locked = append(f.locked, cartID)
	return nil
}

// Clear and RotateBusinessID complete fakeCartRepo (cart_test.go) for the payment tests.
func (f *fakeCartRepo) Clear(ctx context.Context, cartID int64) error {
	if !inFakeTx(ctx) {
		f.outsideTx++
	}
	f.lines[cartID] = map[int64]int{}
	return nil
}

func (f *fakeCartRepo) RotateBusinessID(ctx context.Context, cartID int64) (string, error) {
	if !inFakeTx(ctx) {
		f.outsideTx++
	}
	f.bids[cartID] = "BSK-NEW000"
	return "BSK-NEW000", nil
}

var (
	today     = time.Date(2026, time.November, 23, 12, 0, 0, 0, time.UTC)
	validCard = PayInput{CardNumber: "4111 1111 1111 1111", ExpMonth: 12, ExpYear: 2028, CVC: "123"}
)

// fakeGateway is a payment gateway that records what it is asked.
type fakeGateway struct {
	charges   []domain.Charge
	refunds   []string
	chargeErr error
	refundErr error
	reference string
	onCharge  func()  // runs while the payment is being taken
	refundCtx []error // the state of the context of each refund
}

func (f *fakeGateway) Charge(ctx context.Context, c domain.Charge) (string, error) {
	f.charges = append(f.charges, c)
	if f.onCharge != nil {
		f.onCharge()
	}
	if f.chargeErr != nil {
		return "", f.chargeErr
	}
	return f.reference, nil
}

func (f *fakeGateway) Refund(ctx context.Context, reference string) error {
	f.refunds = append(f.refunds, reference)
	f.refundCtx = append(f.refundCtx, ctx.Err())
	return f.refundErr
}

type payEnv struct {
	svc     *OrderService
	carts   *fakeCartRepo
	orders  *fakeOrderRepo
	tx      *fakeTransactor
	gateway *fakeGateway
}

// newPayEnv returns a service whose user 7 has 3 keyboards and 4 cables in the cart.
func newPayEnv(t *testing.T) payEnv {
	t.Helper()
	ctx := context.Background()
	carts := newFakeCartRepo()
	cartSvc := NewCartService(carts)
	if _, err := cartSvc.AddItem(ctx, 7, 1, 3); err != nil {
		t.Fatal(err)
	}
	if _, err := cartSvc.AddItem(ctx, 7, 2, 4); err != nil {
		t.Fatal(err)
	}
	carts.outsideTx = 0 // the set-up above is not a payment

	orders, tx, gateway := &fakeOrderRepo{}, &fakeTransactor{}, &fakeGateway{reference: "pi_test_123"}
	svc := NewOrderService(orders, carts, tx, gateway)
	svc.now = func() time.Time { return today }
	return payEnv{svc: svc, carts: carts, orders: orders, tx: tx, gateway: gateway}
}

func TestPayCreatesAPaidOrderFromTheCart(t *testing.T) {
	ctx := context.Background()
	e := newPayEnv(t)

	order, err := e.svc.Pay(ctx, 7, validCard)
	if err != nil {
		t.Fatal(err)
	}

	if order.Status != domain.StatusPaid || order.UserID != 7 || order.BusinessID != "CMD-TEST00" {
		t.Errorf("order: %+v", order)
	}
	// 3 × 60.00 + 4 × 12.00 = 228.00
	if order.TotalTTCCents != 22800 || len(order.Items) != 2 {
		t.Errorf("total %d, items %+v", order.TotalTTCCents, order.Items)
	}
	if order.BasketID == nil || *order.BasketID != "BSK-TEST00" {
		t.Errorf("the order must record the BSK- id of the paid cart: %v", order.BasketID)
	}

	// The snapshot and the audit trail.
	n := e.orders.created[0]
	if n.ChangedBy != 7 || n.Status != domain.StatusPaid {
		t.Errorf("NewOrder: %+v", n)
	}
	var names []string
	for _, it := range n.Items {
		names = append(names, it.NameSnapshot)
	}
	if len(names) != 2 || names[0] != "Cable" || names[1] != "Keyboard" {
		t.Errorf("snapshot names: %v", names)
	}

	// The cart is now empty and has a new BSK- id.
	cart, err := NewCartService(e.carts).Get(ctx, 7)
	if err != nil {
		t.Fatal(err)
	}
	if len(cart.Items) != 0 || cart.BusinessID != "BSK-NEW000" {
		t.Errorf("after payment the cart must be empty with a new id: %+v", cart)
	}
}

func TestPayRunsEverythingInsideTheTransaction(t *testing.T) {
	e := newPayEnv(t)
	if _, err := e.svc.Pay(context.Background(), 7, validCard); err != nil {
		t.Fatal(err)
	}
	if e.tx.calls != 1 {
		t.Errorf("expected exactly one transaction, got %d", e.tx.calls)
	}
	// A repository call made with the outer context would escape the transaction.
	if e.carts.outsideTx != 0 || e.orders.outsideTx != 0 {
		t.Errorf("calls outside the transaction: carts %d, orders %d", e.carts.outsideTx, e.orders.outsideTx)
	}
}

func TestPayRejectsAnInvalidCardBeforeTouchingAnything(t *testing.T) {
	cards := map[string]PayInput{
		"bad number": {CardNumber: "1234", ExpMonth: 12, ExpYear: 2028, CVC: "123"},
		"expired":    {CardNumber: "4111111111111111", ExpMonth: 10, ExpYear: 2026, CVC: "123"},
		"bad CVC":    {CardNumber: "4111111111111111", ExpMonth: 12, ExpYear: 2028, CVC: "1"},
	}
	for name, card := range cards {
		t.Run(name, func(t *testing.T) {
			e := newPayEnv(t)
			if _, err := e.svc.Pay(context.Background(), 7, card); !errors.Is(err, domain.ErrInvalidInput) {
				t.Errorf("got %v, want ErrInvalidInput", err)
			}
			if e.tx.calls != 0 || len(e.orders.created) != 0 {
				t.Error("an invalid card must stop the payment before any transaction")
			}
			cart, _ := NewCartService(e.carts).Get(context.Background(), 7)
			if len(cart.Items) != 2 {
				t.Errorf("the cart must be untouched: %+v", cart.Items)
			}
		})
	}
}

func TestPayRejectsAnEmptyCart(t *testing.T) {
	e := newPayEnv(t)

	_, err := e.svc.Pay(context.Background(), 99, validCard) // user 99 has no cart yet
	if !errors.Is(err, domain.ErrInvalidInput) {
		t.Errorf("got %v, want ErrInvalidInput", err)
	}
	if len(e.orders.created) != 0 {
		t.Error("no order may be created from an empty cart")
	}
}

func TestPayDoesNotEmptyTheCartWhenTheOrderCannotBeCreated(t *testing.T) {
	e := newPayEnv(t)
	boom := errors.New("database down")
	e.orders.err = boom

	if _, err := e.svc.Pay(context.Background(), 7, validCard); !errors.Is(err, boom) {
		t.Fatalf("got %v, want the repository error", err)
	}
	cart, _ := NewCartService(e.carts).Get(context.Background(), 7)
	if len(cart.Items) != 2 || cart.BusinessID != "BSK-TEST00" {
		t.Errorf("the cart must be untouched after a failed payment: %+v", cart)
	}
}

func TestPayChargesTheTotalOfTheCartAndKeepsThePaymentReference(t *testing.T) {
	e := newPayEnv(t)
	order, err := e.svc.Pay(context.Background(), 7, validCard)
	if err != nil {
		t.Fatal(err)
	}

	if len(e.gateway.charges) != 1 {
		t.Fatalf("charges: %+v", e.gateway.charges)
	}
	c := e.gateway.charges[0]
	if c.AmountCents != 22800 || c.BasketID != "BSK-TEST00" || c.UserID != 7 || c.CardNumber != validCard.CardNumber {
		t.Errorf("charge: %+v", c)
	}
	if order.PaymentRef == nil || *order.PaymentRef != "pi_test_123" {
		t.Errorf("the order must keep the payment reference: %v", order.PaymentRef)
	}
}

func TestPayWithoutAPaymentReferenceStoresNone(t *testing.T) {
	e := newPayEnv(t)
	e.gateway.reference = ""
	order, err := e.svc.Pay(context.Background(), 7, validCard)
	if err != nil || order.PaymentRef != nil {
		t.Errorf("order %+v, err %v", order, err)
	}
}

func TestADeclinedCardCreatesNoOrderAndKeepsTheCart(t *testing.T) {
	e := newPayEnv(t)
	e.gateway.chargeErr = domain.ErrPaymentDeclined

	if _, err := e.svc.Pay(context.Background(), 7, validCard); !errors.Is(err, domain.ErrPaymentDeclined) {
		t.Fatalf("got %v, want ErrPaymentDeclined", err)
	}
	if len(e.orders.created) != 0 {
		t.Errorf("no order may be created: %+v", e.orders.created)
	}
	if cart, _ := NewCartService(e.carts).Get(context.Background(), 7); len(cart.Items) != 2 {
		t.Errorf("the cart must be kept: %+v", cart.Items)
	}
	if len(e.gateway.refunds) != 0 {
		t.Errorf("nothing was taken, nothing to refund: %v", e.gateway.refunds)
	}
}

func TestAPaymentIsRefundedWhenTheOrderCannotBeStored(t *testing.T) {
	e := newPayEnv(t)
	e.orders.err = errors.New("database is down")

	if _, err := e.svc.Pay(context.Background(), 7, validCard); err == nil {
		t.Fatal("expected an error")
	}
	if len(e.gateway.refunds) != 1 || e.gateway.refunds[0] != "pi_test_123" {
		t.Errorf("the payment must be refunded: %v", e.gateway.refunds)
	}
}

func TestTheCardIsNotChargedWhenItIsInvalidOrTheCartIsEmpty(t *testing.T) {
	e := newPayEnv(t)
	bad := validCard
	bad.CVC = "1"
	e.svc.Pay(context.Background(), 7, bad)
	e.svc.Pay(context.Background(), 99, validCard) // an empty cart
	if len(e.gateway.charges) != 0 {
		t.Errorf("nothing may be charged: %+v", e.gateway.charges)
	}
}

func TestPayLocksTheCartBeforeCharging(t *testing.T) {
	e := newPayEnv(t)
	var lockedAtCharge int
	e.gateway.onCharge = func() { lockedAtCharge = len(e.carts.locked) }
	if _, err := e.svc.Pay(context.Background(), 7, validCard); err != nil {
		t.Fatal(err)
	}
	if lockedAtCharge != 1 {
		t.Errorf("the cart must be locked when the card is charged, got %d locks", lockedAtCharge)
	}
}

func TestAPaymentIsFinishedWhenTheClientHangsUp(t *testing.T) {
	e := newPayEnv(t)
	ctx, cancel := context.WithCancel(context.Background())
	e.gateway.onCharge = cancel

	if _, err := e.svc.Pay(ctx, 7, validCard); err != nil {
		t.Fatalf("the order must still be stored: %v", err)
	}
	if len(e.orders.created) != 1 || len(e.gateway.refunds) != 0 {
		t.Errorf("orders %d, refunds %v", len(e.orders.created), e.gateway.refunds)
	}
}

func TestARefundDoesNotDependOnTheClient(t *testing.T) {
	e := newPayEnv(t)
	ctx, cancel := context.WithCancel(context.Background())
	e.gateway.onCharge = cancel
	e.orders.err = errors.New("database is down")

	e.svc.Pay(ctx, 7, validCard)
	if len(e.gateway.refundCtx) != 1 || e.gateway.refundCtx[0] != nil {
		t.Errorf("the refund must run with a live context: %v", e.gateway.refundCtx)
	}
}
