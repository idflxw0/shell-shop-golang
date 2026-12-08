package handler

import (
	"time"

	"github.com/idflxw0/shell-shop-golang/internal/domain"
)

// payRequest is the body of POST /cart/pay. The card details are checked and then
// forgotten: they are never stored and never logged.
type payRequest struct {
	CardNumber string `json:"card_number"`
	ExpMonth   int    `json:"exp_month"`
	ExpYear    int    `json:"exp_year"`
	CVC        string `json:"cvc"`
}

// orderItemResponse is one line of the Order of the API contract, frozen at purchase time.
type orderItemResponse struct {
	NameSnapshot string `json:"name_snapshot"`
	UnitHTCents  int64  `json:"unit_ht_cents"`
	UnitTTCCents int64  `json:"unit_ttc_cents"`
	Qty          int    `json:"qty"`
}

// statusChangeResponse is one entry of the history of an order.
type statusChangeResponse struct {
	From      *string   `json:"from"` // null for the creation of the order
	To        string    `json:"to"`
	Reason    *string   `json:"reason"`
	ChangedBy int64     `json:"changed_by"`
	ChangedAt time.Time `json:"changed_at"`
}

// orderResponse is the Order of the API contract.
type orderResponse struct {
	BusinessID    string                 `json:"business_id"`
	BasketID      *string                `json:"basket_id"`   // null for an order created by an administrator
	PaymentRef    *string                `json:"payment_ref"` // the payment at Stripe; null when there is none
	UserID        int64                  `json:"user_id"`
	Status        string                 `json:"status"`
	CancelReason  *string                `json:"cancel_reason"`
	TotalTTCCents int64                  `json:"total_ttc_cents"`
	CreatedAt     time.Time              `json:"created_at"`
	Items         []orderItemResponse    `json:"items"`
	History       []statusChangeResponse `json:"history"`
}

func toOrderResponse(o domain.Order) orderResponse {
	items := make([]orderItemResponse, 0, len(o.Items)) // [] and not null
	for _, it := range o.Items {
		items = append(items, orderItemResponse{
			NameSnapshot: it.NameSnapshot, UnitHTCents: it.UnitHTCents, UnitTTCCents: it.UnitTTCCents, Qty: it.Qty,
		})
	}
	history := make([]statusChangeResponse, 0, len(o.History))
	for _, h := range o.History {
		var from *string
		if h.From != nil {
			s := string(*h.From)
			from = &s
		}
		history = append(history, statusChangeResponse{
			From: from, To: string(h.To), Reason: h.Reason, ChangedBy: h.ChangedBy, ChangedAt: h.ChangedAt,
		})
	}
	return orderResponse{
		BusinessID: o.BusinessID, BasketID: o.BasketID, PaymentRef: o.PaymentRef, UserID: o.UserID, Status: string(o.Status),
		CancelReason: o.CancelReason, TotalTTCCents: o.TotalTTCCents, CreatedAt: o.CreatedAt,
		Items: items, History: history,
	}
}

type orderSummaryResponse struct {
	BusinessID    string    `json:"business_id"`
	UserID        int64     `json:"user_id"`
	Status        string    `json:"status"`
	TotalTTCCents int64     `json:"total_ttc_cents"`
	CreatedAt     time.Time `json:"created_at"`
}

type ordersResponse struct {
	Orders []orderSummaryResponse `json:"orders"`
}

func toOrdersResponse(orders []domain.Order) ordersResponse {
	out := make([]orderSummaryResponse, 0, len(orders))
	for _, o := range orders {
		out = append(out, orderSummaryResponse{
			BusinessID: o.BusinessID, UserID: o.UserID, Status: string(o.Status), TotalTTCCents: o.TotalTTCCents, CreatedAt: o.CreatedAt,
		})
	}
	return ordersResponse{Orders: out}
}

// changeStatusRequest is the body of PATCH /admin/orders/{business_id}/status.
type changeStatusRequest struct {
	Status string `json:"status"`
	Reason string `json:"reason"`
}

// adminOrderRequest is the body of POST /admin/orders.
type adminOrderRequest struct {
	UserID int64                   `json:"user_id"`
	Status string                  `json:"status"`
	Items  []adminOrderItemRequest `json:"items"`
}

type adminOrderItemRequest struct {
	ProductID int64 `json:"product_id"`
	Qty       int   `json:"qty"`
}
