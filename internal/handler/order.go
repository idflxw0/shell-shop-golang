package handler

import (
	"context"
	"net/http"

	"github.com/idflxw0/shell-shop-golang/internal/domain"
	"github.com/idflxw0/shell-shop-golang/internal/service"
)

// orderService is what the handlers need from the order use cases.
type orderService interface {
	Pay(ctx context.Context, userID int64, in service.PayInput) (domain.Order, error)
}

// OrderHandler serves the payment and order endpoints. Every route must be wrapped in RequireAuth.
type OrderHandler struct {
	orders orderService
}

// NewOrderHandler builds an OrderHandler around an order service.
func NewOrderHandler(orders orderService) *OrderHandler {
	return &OrderHandler{orders: orders}
}

// Pay handles POST /cart/pay: it pays the cart of the caller and answers 201 with the new order.
// The card details are passed on and forgotten: they are never stored and never logged.
func (h *OrderHandler) Pay(w http.ResponseWriter, r *http.Request) {
	userID, ok := currentUserID(w, r)
	if !ok {
		return
	}

	var req payRequest
	if err := readJSON(r, &req); err != nil {
		// The message is fixed on purpose: it must not echo any part of the body.
		writeErr(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	order, err := h.orders.Pay(r.Context(), userID, service.PayInput{
		CardNumber: req.CardNumber, ExpMonth: req.ExpMonth, ExpYear: req.ExpYear, CVC: req.CVC,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, toOrderResponse(order))
}
