package handler

import (
	"net/http"
)

func healthz(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"status":"ok"}`))
}

func adminPing(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, messageResponse{Message: "admin ok"})
}

// NewRouter returns a new HTTP router with all the routes registered.
func NewRouter(auth *AuthHandler, catalog *CatalogHandler, cart *CartHandler, orders *OrderHandler, users *UserAdminHandler) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", healthz)
	mux.HandleFunc("POST /auth/register", auth.Register)
	mux.HandleFunc("POST /auth/login", auth.Login)
	mux.HandleFunc("POST /auth/confirm", auth.Confirm)
	mux.HandleFunc("POST /auth/confirm/resend", auth.ResendConfirmation)
	mux.HandleFunc("POST /auth/password/forgot", auth.ForgotPassword)
	mux.HandleFunc("POST /auth/password/reset", auth.ResetPassword)
	mux.Handle("POST /auth/logout", auth.RequireAuth(http.HandlerFunc(auth.Logout)))

	// authed wraps a handler so that only logged-in users reach it; admin also requires the admin role.
	authed := func(h http.HandlerFunc) http.Handler { return auth.RequireAuth(h) }
	admin := func(h http.HandlerFunc) http.Handler { return auth.RequireAuth(RequireAdmin(h)) }

	// Temporary route to check admin gating (the real /admin/... routes come with Tasks 15 and 16).
	mux.Handle("GET /admin/ping", admin(adminPing))

	// Catalog. "/products/search" is more specific than "/products/{business_id}", so it wins.
	mux.Handle("GET /products/search", authed(catalog.SearchProducts))
	mux.Handle("GET /products/{business_id}", authed(catalog.GetProduct))
	mux.Handle("POST /admin/products", admin(catalog.CreateProduct))

	// Cart.
	mux.Handle("GET /cart", authed(cart.Get))
	mux.Handle("POST /cart/items", authed(cart.AddItem))
	mux.Handle("PATCH /cart/items/{product_id}", authed(cart.SetItemQty))
	mux.Handle("DELETE /cart/items/{product_id}", authed(cart.RemoveItem))
	mux.Handle("POST /cart/pay", authed(orders.Pay))

	// Orders.
	mux.Handle("GET /orders", authed(orders.List))
	mux.Handle("GET /orders/{business_id}", authed(orders.Get))
	mux.Handle("PATCH /admin/orders/{business_id}/status", admin(orders.ChangeStatus))
	mux.Handle("GET /admin/orders", admin(orders.ListAll))
	mux.Handle("POST /admin/orders", admin(orders.CreateOrder))

	// User management.
	mux.Handle("GET /admin/users", admin(users.List))
	mux.Handle("POST /admin/users", admin(users.Create))
	mux.Handle("PATCH /admin/users/{id}", admin(users.Update))
	mux.Handle("DELETE /admin/users/{id}", admin(users.Delete))
	mux.Handle("POST /admin/users/{id}/confirm", admin(users.Confirm))
	return mux
}
