package handler

import (
	"context"
	"net/http"
	"strconv"

	"github.com/idflxw0/shell-shop-golang/internal/domain"
)

// cartService is what the handlers need from the cart use cases.
type cartService interface {
	Get(ctx context.Context, userID int64) (domain.Cart, error)
	AddItem(ctx context.Context, userID, productID int64, qty int) (domain.Cart, error)
	SetItemQty(ctx context.Context, userID, productID int64, qty int) (domain.Cart, error)
	RemoveItem(ctx context.Context, userID, productID int64) (domain.Cart, error)
}

// CartHandler serves the /cart endpoints. Every route must be wrapped in RequireAuth.
type CartHandler struct {
	cart cartService
}

// NewCartHandler builds a CartHandler around a cart service.
func NewCartHandler(cart cartService) *CartHandler {
	return &CartHandler{cart: cart}
}

// currentUserID returns the id of the authenticated user, or answers 401 and returns false.
func currentUserID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	user, ok := userFromContext(r.Context())
	if !ok {
		writeErr(w, http.StatusUnauthorized, "unauthorized")
		return 0, false
	}
	return user.ID, true
}

// productIDFromPath reads the {product_id} path value, or answers 400 and returns false.
func productIDFromPath(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("product_id"), 10, 64)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "product_id must be an integer")
		return 0, false
	}
	return id, true
}

// Get handles GET /cart.
func (h *CartHandler) Get(w http.ResponseWriter, r *http.Request) {
	userID, ok := currentUserID(w, r)
	if !ok {
		return
	}
	cart, err := h.cart.Get(r.Context(), userID)
	h.reply(w, cart, err)
}

// AddItem handles POST /cart/items.
func (h *CartHandler) AddItem(w http.ResponseWriter, r *http.Request) {
	userID, ok := currentUserID(w, r)
	if !ok {
		return
	}
	var req addItemRequest
	if err := readJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	cart, err := h.cart.AddItem(r.Context(), userID, req.ProductID, req.Qty)
	h.reply(w, cart, err)
}

// SetItemQty handles PATCH /cart/items/{product_id}.
func (h *CartHandler) SetItemQty(w http.ResponseWriter, r *http.Request) {
	userID, ok := currentUserID(w, r)
	if !ok {
		return
	}
	productID, ok := productIDFromPath(w, r)
	if !ok {
		return
	}
	var req setQtyRequest
	if err := readJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	cart, err := h.cart.SetItemQty(r.Context(), userID, productID, req.Qty)
	h.reply(w, cart, err)
}

// RemoveItem handles DELETE /cart/items/{product_id}.
func (h *CartHandler) RemoveItem(w http.ResponseWriter, r *http.Request) {
	userID, ok := currentUserID(w, r)
	if !ok {
		return
	}
	productID, ok := productIDFromPath(w, r)
	if !ok {
		return
	}
	cart, err := h.cart.RemoveItem(r.Context(), userID, productID)
	h.reply(w, cart, err)
}

// reply answers with the cart, or with the mapped error.
func (h *CartHandler) reply(w http.ResponseWriter, cart domain.Cart, err error) {
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toCartResponse(cart))
}
