package apiclient

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"testing"
)

const orderJSON = `{"business_id":"CMD-1F2S8B","basket_id":"BSK-1KH8E7","user_id":17,"status":"payé","cancel_reason":null,
	"total_ttc_cents":21200,"created_at":"2026-11-23T17:42:47Z",
	"items":[{"name_snapshot":"Mechanical keyboard","unit_ht_cents":8333,"unit_ttc_cents":10000,"qty":2},
	         {"name_snapshot":"USB-C cable","unit_ht_cents":1000,"unit_ttc_cents":1200,"qty":1}],
	"history":[{"from":null,"to":"payé","reason":null,"changed_by":17,"changed_at":"2026-11-23T17:42:47Z"},
	           {"from":"payé","to":"annulé","reason":"out of stock","changed_by":12,"changed_at":"2026-11-24T09:00:00Z"}]}`

func TestPaySendsTheCardWithTheServerNamesAndDecodesTheOrder(t *testing.T) {
	server, got := cartServer(t, http.StatusCreated, orderJSON)

	order, err := New(server.URL).Pay(context.Background(), Card{Number: "4111 1111 1111 1111", ExpMonth: 12, ExpYear: 2028, CVC: "123"})
	if err != nil {
		t.Fatal(err)
	}

	if got.method != "POST" || got.path != "/cart/pay" {
		t.Errorf("request: %s %s", got.method, got.path)
	}
	var sent map[string]any
	json.Unmarshal([]byte(got.body), &sent)
	if sent["card_number"] != "4111 1111 1111 1111" || sent["exp_month"] != float64(12) || sent["exp_year"] != float64(2028) || sent["cvc"] != "123" || len(sent) != 4 {
		t.Errorf("body: %s (the JSON names must be the server's)", got.body)
	}

	if order.BusinessID != "CMD-1F2S8B" || order.Status != StatusPaid || order.UserID != 17 || order.TotalTTCCents != 21200 {
		t.Errorf("order: %+v", order)
	}
	if order.BasketID == nil || *order.BasketID != "BSK-1KH8E7" || order.CancelReason != nil {
		t.Errorf("basket %v, cancel reason %v", order.BasketID, order.CancelReason)
	}
	if len(order.Items) != 2 || order.Items[0].NameSnapshot != "Mechanical keyboard" || order.Items[0].UnitTTCCents != 10000 || order.Items[0].Qty != 2 {
		t.Errorf("items: %+v", order.Items)
	}
	if order.CreatedAt.Year() != 2026 {
		t.Errorf("created_at: %v", order.CreatedAt)
	}
}

func TestOrderHistoryKeepsNullsAsNil(t *testing.T) {
	server, _ := cartServer(t, http.StatusOK, orderJSON)
	order, err := New(server.URL).GetOrder(context.Background(), "CMD-1F2S8B")
	if err != nil || len(order.History) != 2 {
		t.Fatalf("got %+v, %v", order, err)
	}
	first, second := order.History[0], order.History[1]
	if first.From != nil || first.Reason != nil || first.To != StatusPaid || first.ChangedBy != 17 {
		t.Errorf("creation entry: %+v", first)
	}
	if second.From == nil || *second.From != StatusPaid || second.Reason == nil || *second.Reason != "out of stock" || second.To != StatusCancelled {
		t.Errorf("change entry: %+v", second)
	}
}

func TestPayReportsAnInvalidCard(t *testing.T) {
	server, _ := cartServer(t, http.StatusBadRequest, `{"error":"invalid input: the card has expired"}`)
	order, err := New(server.URL).Pay(context.Background(), Card{Number: "4111111111111111", ExpMonth: 1, ExpYear: 2020, CVC: "123"})

	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.Status != 400 || order.BusinessID != "" {
		t.Errorf("got %+v, %v", order, err)
	}
	if strings.Contains(apiErr.Message, "4111") {
		t.Error("the message must not contain the card number")
	}
}

func TestCardNeverPrintsItsNumber(t *testing.T) {
	card := Card{Number: "4111 1111 1111 1111", ExpMonth: 12, ExpYear: 2028, CVC: "123"}
	for _, shown := range []string{card.String(), fmt.Sprint(card), fmt.Sprintf("%v", card), fmt.Sprintf("%s", card)} {
		if shown != "card ending 1111" {
			t.Errorf("got %q", shown)
		}
	}
	if (Card{Number: "12"}).String() != "card ending " {
		t.Error("a short number must not panic or leak")
	}
}

func TestListOrders(t *testing.T) {
	server, got := cartServer(t, http.StatusOK, `{"orders":[
		{"business_id":"CMD-AAAAAA","status":"livré","total_ttc_cents":500,"created_at":"2026-11-23T10:00:00Z"},
		{"business_id":"CMD-BBBBBB","status":"payé","total_ttc_cents":1200,"created_at":"2026-11-22T10:00:00Z"}]}`)

	orders, err := New(server.URL).ListOrders(context.Background())
	if err != nil || len(orders) != 2 {
		t.Fatalf("got %+v, %v", orders, err)
	}
	if got.method != "GET" || got.path != "/orders" {
		t.Errorf("request: %s %s", got.method, got.path)
	}
	if orders[0].BusinessID != "CMD-AAAAAA" || orders[0].Status != StatusDelivered || orders[0].TotalTTCCents != 500 || orders[0].CreatedAt.Day() != 23 {
		t.Errorf("first order: %+v", orders[0])
	}
}

func TestListOrdersWhenThereAreNone(t *testing.T) {
	server, _ := cartServer(t, http.StatusOK, `{"orders":[]}`)
	orders, err := New(server.URL).ListOrders(context.Background())
	if err != nil || len(orders) != 0 {
		t.Errorf("got %+v, %v", orders, err)
	}
}

func TestGetOrderPathAndNotFound(t *testing.T) {
	server, got := cartServer(t, http.StatusOK, orderJSON)
	if _, err := New(server.URL).GetOrder(context.Background(), "CMD-1F2S8B"); err != nil || got.path != "/orders/CMD-1F2S8B" {
		t.Errorf("got %v, path %s", err, got.path)
	}

	notFound, _ := cartServer(t, http.StatusNotFound, `{"error":"not found"}`)
	order, err := New(notFound.URL).GetOrder(context.Background(), "CMD-ZZZZZZ")
	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.Status != 404 || order.BusinessID != "" {
		t.Errorf("got %+v, %v", order, err)
	}
}
