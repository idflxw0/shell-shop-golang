package handler

import (
	"net/http"
	
)

func healthz(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"status":"ok"}`))
}

// NewRouter returns a new HTTP router with all the routes registered.
func NewRouter(auth *AuthHandler) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", healthz)
	mux.HandleFunc("POST /auth/register", auth.Register)
	mux.HandleFunc("POST /auth/login", auth.Login)
	mux.Handle("POST /auth/logout", auth.RequireAuth(http.HandlerFunc(auth.Logout)))
	return mux
}
