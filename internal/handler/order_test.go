package handler

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/idflxw0/shell-shop-golang/internal/domain"
	"github.com/idflxw0/shell-shop-golang/internal/service"
)

// fakeOrders is a scripted stand-in for the order service.
type fakeOrders struct {
	order domain.Order
	list  []domain.Order
	err   error
	calls []string
	card  service.PayInput
}

func (f *fakeOrders) ListMine(ctx context.Context, userID int64) ([]domain.Order, error) {
	f.calls = append(f.calls, fmt.Sprintf("list:%d", userID))
	return f.list, f.err
}

func (f *fakeOrders) GetMine(ctx context.Context, userID int64, bid string) (domain.Order, error) {
	f.calls = append(f.calls, fmt.Sprintf("getmine:%d:%s", userID, bid))
	return f.order, f.err
}

func (f *fakeOrders) Pay(ctx context.Context, userID int64, in service.PayInput) (domain.Order, error) {
	f.calls = append(f.calls, "pay")
	f.card = in
	return f.order, f.err
}

func paidOrder() domain.Order {
	basket := "BSK-1KH8E7"
	created := time.Date(2026, 11, 23, 10, 0, 0, 0, time.UTC)
	return domain.Order{
		ID: 9, BusinessID: "CMD-1F2S8B", UserID: 1, BasketID: &basket, Status: domain.StatusPaid,
		TotalTTCCents: 21200, CreatedAt: created,
		Items: []domain.OrderItem{
			{NameSnapshot: "Mechanical keyboard", UnitHTCents: 8333, UnitTTCCents: 10000, Qty: 2},
			{NameSnapshot: "USB-C cable", UnitHTCents: 1000, UnitTTCCents: 1200, Qty: 1},
		},
		History: []domain.StatusChange{{To: domain.StatusPaid, ChangedBy: 1, ChangedAt: created}},
	}
}

const payBody = `{"card_number":"4111 1111 1111 1111","exp_month":12,"exp_year":2028,"cvc":"123"}`

func payApp(orders *fakeOrders) app {
	a := newApp(asClient, &fakeCatalog{}, &fakeCart{})
	a.orders = orders
	return a
}

func TestPayRequiresAuthentication(t *testing.T) {
	orders := &fakeOrders{}
	a := newApp(&fakeAuth{}, &fakeCatalog{}, &fakeCart{})
	a.orders = orders

	rec := a.do(t, "POST", "/cart/pay", payBody, "")
	if rec.Code != http.StatusUnauthorized || len(orders.calls) != 0 {
		t.Errorf("got %d, %d service calls", rec.Code, len(orders.calls))
	}
}

func TestPayAnswers201WithTheOrder(t *testing.T) {
	orders := &fakeOrders{order: paidOrder()}
	rec := payApp(orders).do(t, "POST", "/cart/pay", payBody, "tok")

	if rec.Code != http.StatusCreated {
		t.Fatalf("status: got %d (%s)", rec.Code, rec.Body.String())
	}
	// The card details reach the service untouched.
	if c := orders.card; c.CardNumber != "4111 1111 1111 1111" || c.ExpMonth != 12 || c.ExpYear != 2028 || c.CVC != "123" {
		t.Errorf("card passed to the service: %+v", c)
	}

	var got struct {
		BusinessID    string  `json:"business_id"`
		BasketID      *string `json:"basket_id"`
		UserID        int64   `json:"user_id"`
		Status        string  `json:"status"`
		CancelReason  *string `json:"cancel_reason"`
		TotalTTCCents int64   `json:"total_ttc_cents"`
		Items         []struct {
			NameSnapshot string `json:"name_snapshot"`
			UnitHTCents  int64  `json:"unit_ht_cents"`
			UnitTTCCents int64  `json:"unit_ttc_cents"`
			Qty          int    `json:"qty"`
		} `json:"items"`
		History []struct {
			From      *string `json:"from"`
			To        string  `json:"to"`
			ChangedBy int64   `json:"changed_by"`
		} `json:"history"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.BusinessID != "CMD-1F2S8B" || got.Status != "payé" || got.UserID != 1 || got.TotalTTCCents != 21200 {
		t.Errorf("order: %+v", got)
	}
	if got.BasketID == nil || *got.BasketID != "BSK-1KH8E7" || got.CancelReason != nil {
		t.Errorf("basket %v, cancel reason %v", got.BasketID, got.CancelReason)
	}
	if len(got.Items) != 2 || got.Items[0].NameSnapshot != "Mechanical keyboard" || got.Items[0].UnitTTCCents != 10000 || got.Items[0].Qty != 2 {
		t.Errorf("items: %+v", got.Items)
	}
	if len(got.History) != 1 || got.History[0].From != nil || got.History[0].To != "payé" || got.History[0].ChangedBy != 1 {
		t.Errorf("history: %+v", got.History)
	}
}

func TestPayErrors(t *testing.T) {
	tests := []struct {
		name string
		body string
		err  error
		want int
	}{
		{"malformed JSON", `{nope`, nil, http.StatusBadRequest},
		{"unknown field", `{"card_number":"4111111111111111","amount":1}`, nil, http.StatusBadRequest},
		{"wrong type", `{"card_number":4111111111111111,"exp_month":12,"exp_year":2028,"cvc":"123"}`, nil, http.StatusBadRequest},
		{"invalid card", payBody, domain.ErrInvalidInput, http.StatusBadRequest},
		{"empty cart", payBody, domain.ErrInvalidInput, http.StatusBadRequest},
		{"declined card", payBody, fmt.Errorf("%w: Your card was declined.", domain.ErrPaymentDeclined), http.StatusPaymentRequired},
		{"payment service down", payBody, domain.ErrPaymentUnavailable, http.StatusBadGateway},
		{"unexpected failure", payBody, errors.New("db down"), http.StatusInternalServerError},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rec := payApp(&fakeOrders{err: tc.err}).do(t, "POST", "/cart/pay", tc.body, "tok")
			if rec.Code != tc.want {
				t.Errorf("status: got %d, want %d (%s)", rec.Code, tc.want, rec.Body.String())
			}
		})
	}
}

func TestPayNeverEchoesTheCardDetails(t *testing.T) {
	// Even a malformed body that contains a card number must not come back in the answer.
	for _, body := range []string{
		`{"card_number":"4111111111111111","exp_month":"december"}`,
		`{"card_number":"4111111111111111","cvc":"123","extra":true}`,
		payBody,
	} {
		for _, err := range []error{nil, domain.ErrInvalidInput} {
			rec := payApp(&fakeOrders{order: paidOrder(), err: err}).do(t, "POST", "/cart/pay", body, "tok")
			if strings.Contains(rec.Body.String(), "4111") {
				t.Errorf("the card number came back in the response: %s", rec.Body.String())
			}
		}
	}
}
