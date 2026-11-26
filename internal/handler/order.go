package handler

import (
	"context"
	"net/http"
	"strconv"
	"strings"

	"github.com/idflxw0/shell-shop-golang/internal/domain"
	"github.com/idflxw0/shell-shop-golang/internal/service"
)

// orderService is what the handlers need from the order use cases.
type orderService interface {
	Pay(ctx context.Context, userID int64, in service.PayInput) (domain.Order, error)
	ListMine(ctx context.Context, userID int64) ([]domain.Order, error)
	GetMine(ctx context.Context, userID int64, businessID string) (domain.Order, error)
}

// orderAdminService is what the admin routes need.
type orderAdminService interface {
	Get(ctx context.Context, businessID string) (domain.Order, error)
	List(ctx context.Context, userID *int64) ([]domain.Order, error)
	ChangeStatus(ctx context.Context, admin domain.User, businessID string, to domain.Status, reason string) (domain.Order, error)
	CreateForUser(ctx context.Context, admin domain.User, in service.AdminOrderInput) (domain.Order, error)
}

// OrderHandler serves the payment and order endpoints. Every route must be wrapped in RequireAuth,
// and the admin ones also in RequireAdmin.
type OrderHandler struct {
	orders orderService
	admin  orderAdminService
}

// NewOrderHandler builds an OrderHandler around the customer and admin order services.
func NewOrderHandler(orders orderService, admin orderAdminService) *OrderHandler {
	return &OrderHandler{orders: orders, admin: admin}
}

func currentUser(w http.ResponseWriter, r *http.Request) (domain.User, bool) {
	user, ok := userFromContext(r.Context())
	if !ok {
		writeErr(w, http.StatusUnauthorized, "unauthorized")
	}
	return user, ok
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

// List handles GET /orders: the caller's own orders, newest first.
func (h *OrderHandler) List(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	orders, err := h.orders.ListMine(r.Context(), user.ID)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toOrdersResponse(orders))
}

// Get handles GET /orders/{business_id}. A client only sees their own orders; an admin sees any.
func (h *OrderHandler) Get(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	var (
		order domain.Order
		err   error
	)
	if user.Role == domain.RoleAdmin {
		order, err = h.admin.Get(r.Context(), r.PathValue("business_id"))
	} else {
		order, err = h.orders.GetMine(r.Context(), user.ID, r.PathValue("business_id"))
	}
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toOrderResponse(order))
}

// ListAll handles GET /admin/orders: the orders of everybody, newest first, or of one user with ?user_id=.
func (h *OrderHandler) ListAll(w http.ResponseWriter, r *http.Request) {
	var userID *int64
	if raw := r.URL.Query().Get("user_id"); raw != "" {
		id, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || id < 1 {
			writeErr(w, http.StatusBadRequest, "user_id must be a positive number")
			return
		}
		userID = &id
	}
	orders, err := h.admin.List(r.Context(), userID)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toOrdersResponse(orders))
}

// ChangeStatus handles PATCH /admin/orders/{business_id}/status.
func (h *OrderHandler) ChangeStatus(w http.ResponseWriter, r *http.Request) {
	admin, ok := currentUser(w, r)
	if !ok {
		return
	}
	var req changeStatusRequest
	if err := readJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	order, err := h.admin.ChangeStatus(r.Context(), admin, r.PathValue("business_id"), domain.Status(strings.TrimSpace(req.Status)), req.Reason)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toOrderResponse(order))
}

// CreateOrder handles POST /admin/orders: an order created for a user, without a cart.
func (h *OrderHandler) CreateOrder(w http.ResponseWriter, r *http.Request) {
	admin, ok := currentUser(w, r)
	if !ok {
		return
	}
	var req adminOrderRequest
	if err := readJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	items := make([]service.AdminOrderItem, len(req.Items))
	for i, it := range req.Items {
		items[i] = service.AdminOrderItem{ProductID: it.ProductID, Qty: it.Qty}
	}
	order, err := h.admin.CreateForUser(r.Context(), admin, service.AdminOrderInput{
		UserID: req.UserID, Status: domain.Status(strings.TrimSpace(req.Status)), Items: items,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, toOrderResponse(order))
}
