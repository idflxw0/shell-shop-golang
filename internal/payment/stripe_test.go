package payment

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"

	"github.com/stripe/stripe-go/v86"

	"github.com/idflxw0/shell-shop-golang/internal/domain"
)

// fakeStripe is a Stripe server that records the requests and answers with what the test sets.
type fakeStripe struct {
	mu     sync.Mutex
	paths  []string
	forms  []url.Values
	bodies []string
	status int
	body   string
}

func newGateway(t *testing.T, f *fakeStripe) *Stripe {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		defer f.mu.Unlock()
		r.ParseForm()
		f.paths = append(f.paths, r.Method+" "+r.URL.Path)
		f.forms = append(f.forms, r.PostForm)
		f.bodies = append(f.bodies, r.PostForm.Encode())
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(f.status)
		fmt.Fprint(w, f.body)
	}))
	t.Cleanup(srv.Close)

	backends := stripe.NewBackendsWithConfig(&stripe.BackendConfig{URL: stripe.String(srv.URL), MaxNetworkRetries: stripe.Int64(0)})
	g, err := NewStripe("sk_test_fake", stripe.WithBackends(backends))
	if err != nil {
		t.Fatal(err)
	}
	return g
}

var someCharge = domain.Charge{CardNumber: "4242 4242 4242 4242", AmountCents: 22800, BasketID: "BSK-ABC123", UserID: 7}

func TestChargeCreatesAConfirmedPaymentIntentWithTheTestPaymentMethod(t *testing.T) {
	f := &fakeStripe{status: 200, body: `{"id":"pi_123","object":"payment_intent","status":"succeeded"}`}
	ref, err := newGateway(t, f).Charge(context.Background(), someCharge)
	if err != nil || ref != "pi_123" {
		t.Fatalf("ref %q, err %v", ref, err)
	}

	if len(f.paths) != 1 || f.paths[0] != "POST /v1/payment_intents" {
		t.Fatalf("requests: %v", f.paths)
	}
	form := f.forms[0]
	want := map[string]string{
		"amount": "22800", "currency": "eur", "payment_method": "pm_card_visa", "confirm": "true",
		"metadata[basket_id]": "BSK-ABC123", "metadata[user_id]": "7",
	}
	for k, v := range want {
		if form.Get(k) != v {
			t.Errorf("%s = %q, want %q", k, form.Get(k), v)
		}
	}
	if strings.Contains(f.bodies[0], "4242") {
		t.Errorf("the card number must never be sent to Stripe: %s", f.bodies[0])
	}
}

func TestEachTestCardSelectsItsTestPaymentMethod(t *testing.T) {
	f := &fakeStripe{status: 200, body: `{"id":"pi_1","status":"succeeded"}`}
	g := newGateway(t, f)
	for number, method := range testCards {
		c := someCharge
		c.CardNumber = number
		if _, err := g.Charge(context.Background(), c); err != nil {
			t.Fatal(err)
		}
		if got := f.forms[len(f.forms)-1].Get("payment_method"); got != method {
			t.Errorf("card %s: payment method %q, want %q", number, got, method)
		}
	}
}

func TestADeclinedCardIsReportedWithStripesMessage(t *testing.T) {
	f := &fakeStripe{status: 402, body: `{"error":{"type":"card_error","code":"card_declined","decline_code":"generic_decline","message":"Your card was declined."}}`}
	c := someCharge
	c.CardNumber = "4000 0000 0000 0002"
	_, err := newGateway(t, f).Charge(context.Background(), c)
	if !errors.Is(err, domain.ErrPaymentDeclined) || !strings.Contains(err.Error(), "Your card was declined.") {
		t.Errorf("got %v", err)
	}
}

func TestAnUnknownCardIsRefusedWithoutCallingStripe(t *testing.T) {
	f := &fakeStripe{status: 200, body: `{}`}
	c := someCharge
	c.CardNumber = "4111 1111 1111 1111"
	_, err := newGateway(t, f).Charge(context.Background(), c)
	if !errors.Is(err, domain.ErrInvalidInput) || !strings.Contains(err.Error(), "4242") {
		t.Errorf("got %v", err)
	}
	if len(f.paths) != 0 {
		t.Errorf("Stripe must not be called: %v", f.paths)
	}
}

func TestAStripeFailureIsReportedAsUnavailableWithoutDetails(t *testing.T) {
	f := &fakeStripe{status: 500, body: `{"error":{"type":"api_error","message":"secret internal detail"}}`}
	_, err := newGateway(t, f).Charge(context.Background(), someCharge)
	if !errors.Is(err, domain.ErrPaymentUnavailable) || strings.Contains(err.Error(), "secret") {
		t.Errorf("got %v", err)
	}
}

func TestAPaymentThatIsNotCompleteIsNotAccepted(t *testing.T) {
	f := &fakeStripe{status: 200, body: `{"id":"pi_9","status":"requires_action"}`}
	_, err := newGateway(t, f).Charge(context.Background(), someCharge)
	if !errors.Is(err, domain.ErrPaymentDeclined) {
		t.Errorf("got %v", err)
	}
}

func TestRefundGivesThePaymentBack(t *testing.T) {
	f := &fakeStripe{status: 200, body: `{"id":"re_1","object":"refund"}`}
	if err := newGateway(t, f).Refund(context.Background(), "pi_123"); err != nil {
		t.Fatal(err)
	}
	if f.paths[0] != "POST /v1/refunds" || f.forms[0].Get("payment_intent") != "pi_123" {
		t.Errorf("requests %v, form %v", f.paths, f.forms[0])
	}
}

func TestOnlyStripeTestKeysAreAccepted(t *testing.T) {
	for _, key := range []string{"", "sk_live_abc", "rk_test_abc", "pk_test_abc"} {
		if _, err := NewStripe(key); err == nil {
			t.Errorf("key %q must be refused", key)
		}
	}
	if _, err := NewStripe("sk_test_abc"); err != nil {
		t.Errorf("a test key is accepted: %v", err)
	}
}

func TestNewChoosesTheGatewayByName(t *testing.T) {
	if g, err := New("local", ""); err != nil || g != (Local{}) {
		t.Errorf("local: %v, %v", g, err)
	}
	if g, err := New("stripe", "sk_test_abc"); err != nil || g == nil {
		t.Errorf("stripe: %v, %v", g, err)
	}
	if _, err := New("stripe", ""); err == nil {
		t.Error("stripe without a key must fail")
	}
	if _, err := New("paypal", ""); err == nil {
		t.Error("an unknown provider must fail")
	}
}

func TestTheLocalGatewayAcceptsAndHasNoReference(t *testing.T) {
	ref, err := (Local{}).Charge(context.Background(), someCharge)
	if err != nil || ref != "" || (Local{}).Refund(context.Background(), "x") != nil {
		t.Errorf("ref %q, err %v", ref, err)
	}
}
