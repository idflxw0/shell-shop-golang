package client

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/idflxw0/shell-shop-golang/internal/apiclient"
)

const receiptJSON = `{"business_id":"CMD-GQJ3H7","basket_id":"BSK-1KH8E7","user_id":17,"status":"payé","cancel_reason":null,
	"total_ttc_cents":21200,"created_at":"2026-11-23T17:42:47Z",
	"items":[{"name_snapshot":"Mechanical keyboard","unit_ht_cents":8333,"unit_ttc_cents":10000,"qty":2},
	         {"name_snapshot":"USB-C cable","unit_ht_cents":1000,"unit_ttc_cents":1200,"qty":1}],
	"history":[{"from":null,"to":"payé","reason":null,"changed_by":17,"changed_at":"2026-11-23T17:42:47Z"}]}`

// payShop is a fake API with a cart and a payment endpoint.
type payShop struct {
	cart   *cartShop
	paid   []map[string]any
	reject string // when set, /cart/pay answers 400 with this message
}

func newPayShop(t *testing.T) (*apiclient.Client, *payShop) {
	t.Helper()
	s := &payShop{cart: &cartShop{lines: append([]cartLine(nil), twoLines...), status: http.StatusOK}}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/cart/pay" {
			var body map[string]any
			json.NewDecoder(r.Body).Decode(&body)
			s.paid = append(s.paid, body)
			if s.reject != "" {
				w.WriteHeader(http.StatusBadRequest)
				fmt.Fprintf(w, `{"error":%q}`, s.reject)
				return
			}
			s.cart.lines = nil
			w.WriteHeader(http.StatusCreated)
			w.Write([]byte(receiptJSON))
			return
		}
		w.Write([]byte(s.cart.json()))
	}))
	t.Cleanup(server.Close)
	return apiclient.New(server.URL), s
}

// paymentScreen returns a model on the payment form (started) with a full cart behind it.
func paymentScreen(t *testing.T) (Model, *payShop) {
	t.Helper()
	api, s := newPayShop(t)
	m := New(api)
	m.screen, m.role = screenHome, "client"
	m, _ = update(m, key("down"))
	m, cmd := update(m, key("enter"))
	m, _ = settle(m, cmd) // the cart is loaded
	m, cmd = update(m, key("p"))
	if m.screen != screenPayment {
		t.Fatalf("p on a full cart must open the payment screen, screen %d", m.screen)
	}
	m, _ = settle(m, cmd) // the form is started
	return m, s
}

// fillAndSubmit types the four answers; it returns the model and the held-back answers of the payment.
func fillAndSubmit(t *testing.T, m Model, number, month, year, cvc string) (Model, []tea.Msg) {
	t.Helper()
	for _, answer := range []string{number, month, year} {
		m = typeText(t, m, answer)
		m, _ = pressEnter(m)
	}
	m = typeText(t, m, cvc)
	m, cmd := update(m, enter)
	return settleHolding(m, cmd)
}

func TestPaymentScreenShowsTheTotalAndTheCardForm(t *testing.T) {
	m, _ := paymentScreen(t)
	view := m.View().Content
	for _, want := range []string{"Payment", "Total to pay: 212,00 €", "Card number", "Expiry month", "Expiry year", "CVC"} {
		if !strings.Contains(view, want) {
			t.Errorf("the view must contain %q:\n%s", want, view)
		}
	}
}

func TestPayingShowsTheReceiptAndEmptiesTheCart(t *testing.T) {
	m, s := paymentScreen(t)
	m, held := fillAndSubmit(t, m, "4111 1111 1111 1111", "12", "2028", "123")

	if !m.payment.loading || !strings.Contains(m.View().Content, "Paying") {
		t.Fatalf("a spinner shows while paying:\n%s", m.View().Content)
	}
	if len(held) != 1 {
		t.Fatalf("the payment command must answer once, got %d", len(held))
	}
	sent := s.paid[0]
	if sent["card_number"] != "4111 1111 1111 1111" || sent["exp_month"] != float64(12) || sent["exp_year"] != float64(2028) || sent["cvc"] != "123" {
		t.Errorf("request body: %v (numbers must be sent as numbers, with the server's names)", sent)
	}

	m, _ = update(m, held[0])
	view := m.View().Content
	for _, want := range []string{"Payment accepted", "CMD-GQJ3H7", "payé", "BSK-1KH8E7", "Mechanical keyboard", "2 x", "100,00 €", "200,00 €", "Total: 212,00 €", "History"} {
		if !strings.Contains(view, want) {
			t.Errorf("the receipt must contain %q:\n%s", want, view)
		}
	}
	if m.screen != screenReceipt || len(m.cart.cart.Items) != 0 {
		t.Errorf("screen %d, cart lines %d", m.screen, len(m.cart.cart.Items))
	}

	m, _ = update(m, enter)
	if m.screen != screenHome {
		t.Errorf("Enter leaves the receipt: screen %d", m.screen)
	}
}

func TestTheCardDetailsDoNotStayInTheModel(t *testing.T) {
	m, _ := paymentScreen(t)
	m, held := fillAndSubmit(t, m, "4111111111111111", "12", "2028", "987")

	for _, where := range []string{m.View().Content, fmt.Sprintf("%+v", m.payment)} {
		if strings.Contains(where, "4111111111111111") || strings.Contains(where, "987") {
			t.Errorf("the card details must not stay in the model or on screen after submitting: %s", where)
		}
	}
	m, _ = update(m, held[0])
	if strings.Contains(m.View().Content, "4111") {
		t.Error("the receipt must not show the card")
	}
}

func TestARefusedCardShowsTheMessageAndAFreshEmptyForm(t *testing.T) {
	m, s := paymentScreen(t)
	s.reject = "invalid input: the card has expired"
	m, held := fillAndSubmit(t, m, "4111111111111111", "1", "2020", "123")

	m, cmd := update(m, held[0])
	m, _ = settle(m, cmd)

	if m.screen != screenPayment || m.payment.loading {
		t.Fatalf("a refused payment stays on the form: screen %d, loading %v", m.screen, m.payment.loading)
	}
	view := m.View().Content
	if !strings.Contains(view, "the card has expired") || !strings.Contains(view, "Card number") {
		t.Errorf("the banner and a form to retry:\n%s", view)
	}
	if strings.Contains(view, "4111") {
		t.Error("the previous card number must not be shown again")
	}
	if len(m.cart.cart.Items) != 2 {
		t.Error("the cart is kept when the payment fails")
	}
}

func TestPaymentFormValidatesBeforeCallingTheAPI(t *testing.T) {
	m, s := paymentScreen(t)

	m, _ = pressEnter(m) // empty card number
	if !strings.Contains(m.View().Content, "card number is required") {
		t.Errorf("view:\n%s", m.View().Content)
	}
	m = typeText(t, m, "4111111111111111")
	m, _ = pressEnter(m)
	m = typeText(t, m, "twelve")
	m, _ = pressEnter(m)
	if !strings.Contains(m.View().Content, "month must be a number") {
		t.Errorf("view:\n%s", m.View().Content)
	}
	if len(s.paid) != 0 || m.payment.loading {
		t.Error("nothing is sent while the form is invalid")
	}
}

func TestEscLeavesThePaymentFormAndKeepsTheCart(t *testing.T) {
	m, s := paymentScreen(t)
	m, _ = update(m, key("esc"))
	if m.screen != screenCart || len(m.cart.cart.Items) != 2 || len(s.paid) != 0 {
		t.Errorf("screen %d, cart lines %d, payments %d", m.screen, len(m.cart.cart.Items), len(s.paid))
	}
}

func TestPayingAnEmptyCartDoesNotOpenTheForm(t *testing.T) {
	api, s := newPayShop(t)
	s.cart.lines = nil
	m := New(api)
	m.screen = screenHome
	m, _ = update(m, key("down"))
	m, cmd := update(m, key("enter"))
	m, _ = settle(m, cmd)
	m, _ = update(m, key("p"))
	if m.screen != screenCart || !strings.Contains(m.View().Content, "Add a product before paying.") {
		t.Errorf("screen %d:\n%s", m.screen, m.View().Content)
	}
}

func TestReceiptQuits(t *testing.T) {
	m := newModel()
	m.screen = screenReceipt
	_, cmd := update(m, key("q"))
	if cmd == nil {
		t.Fatal("q on the receipt must quit")
	}
	if _, ok := cmd().(tea.QuitMsg); !ok {
		t.Error("q on the receipt must quit")
	}
}

func focusedField(m Model) string {
	return m.payment.form.GetFocusedField().GetKey()
}

func TestPaymentFormCanGoBackToThePreviousField(t *testing.T) {
	m, _ := paymentScreen(t)
	m = typeText(t, m, "4111111111111111")
	m, _ = pressEnter(m)
	m = typeText(t, m, "12")
	m, _ = pressEnter(m)
	if focusedField(m) != "year" {
		t.Fatalf("after two answers the year is focused, got %q", focusedField(m))
	}

	// The form is a pointer shared by every copy of the model, so the keys are sent one after another.
	press := func(k tea.KeyPressMsg) {
		var cmd tea.Cmd
		m, cmd = update(m, k)
		m, _ = settle(m, cmd)
		if m.screen != screenPayment || m.payment.loading {
			t.Fatalf("%s must not leave or submit the form", k.String())
		}
	}

	press(tea.KeyPressMsg{Code: tea.KeyUp})
	if focusedField(m) != "month" {
		t.Errorf("up from the year goes back to the month, got %q", focusedField(m))
	}
	press(tea.KeyPressMsg{Code: tea.KeyDown})
	if focusedField(m) != "year" || m.payment.form.GetString("month") != "12" {
		t.Errorf("down goes forward and the answer is kept: focus %q, month %q", focusedField(m), m.payment.form.GetString("month"))
	}
	press(tea.KeyPressMsg{Code: tea.KeyTab, Mod: tea.ModShift})
	if focusedField(m) != "month" {
		t.Errorf("shift+tab also goes back, got %q", focusedField(m))
	}
	press(tea.KeyPressMsg{Code: tea.KeyUp})
	if focusedField(m) != "number" || m.payment.form.GetString("number") != "4111111111111111" {
		t.Errorf("back to the first field, its answer is kept: focus %q", focusedField(m))
	}
}

func TestUpOnTheFirstFieldStaysThere(t *testing.T) {
	m, _ := paymentScreen(t)
	m, cmd := update(m, tea.KeyPressMsg{Code: tea.KeyUp})
	m, _ = settle(m, cmd)
	if focusedField(m) != "number" || m.screen != screenPayment {
		t.Errorf("focus %q, screen %d", focusedField(m), m.screen)
	}
}

func TestDownOnTheLastFieldDoesNotPay(t *testing.T) {
	m, s := paymentScreen(t)
	for _, answer := range []string{"4111111111111111", "12", "2028"} {
		m = typeText(t, m, answer)
		m, _ = pressEnter(m)
	}
	m = typeText(t, m, "123")
	m, cmd := update(m, tea.KeyPressMsg{Code: tea.KeyDown})
	m, held := settleHolding(m, cmd)
	if m.payment.loading || len(held) != 0 || len(s.paid) != 0 {
		t.Error("only Enter submits the payment; the down arrow must not")
	}
	if focusedField(m) != "cvc" {
		t.Errorf("focus stays on the last field, got %q", focusedField(m))
	}
}

func TestFormsAnnounceTheKeyToGoBack(t *testing.T) {
	m, _ := paymentScreen(t)
	if !strings.Contains(m.View().Content, "up: previous field") {
		t.Errorf("the payment footer must mention it:\n%s", m.View().Content)
	}
	if !strings.Contains(start(loginModel()).View().Content, "up: previous field") {
		t.Error("the login footer must mention it")
	}
}
