package handler

import (
	"context"
	"net/http"
	"strconv"

	"github.com/idflxw0/shell-shop-golang/internal/domain"
	"github.com/idflxw0/shell-shop-golang/internal/service"
)

// userAdminService is what the admin user routes need.
type userAdminService interface {
	List(ctx context.Context, q string) ([]domain.User, error)
	Create(ctx context.Context, in service.AdminUserInput) (domain.User, error)
	Update(ctx context.Context, actor domain.User, id int64, in service.AdminUserUpdate) (domain.User, error)
	Delete(ctx context.Context, actor domain.User, id int64) error
	Confirm(ctx context.Context, id int64) (domain.User, error)
}

// UserAdminHandler serves the /admin/users endpoints. Every route must be wrapped in RequireAuth and RequireAdmin.
type UserAdminHandler struct {
	users userAdminService
}

// NewUserAdminHandler builds a UserAdminHandler around a user admin service.
func NewUserAdminHandler(users userAdminService) *UserAdminHandler {
	return &UserAdminHandler{users: users}
}

func userIDFromPath(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "id must be an integer")
		return 0, false
	}
	return id, true
}

// List handles GET /admin/users?q=.
func (h *UserAdminHandler) List(w http.ResponseWriter, r *http.Request) {
	users, err := h.users.List(r.Context(), r.URL.Query().Get("q"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	out := make([]userResponse, 0, len(users))
	for _, u := range users {
		out = append(out, toUserResponse(u))
	}
	writeJSON(w, http.StatusOK, usersResponse{Users: out})
}

// Create handles POST /admin/users.
func (h *UserAdminHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req createUserRequest
	if err := readJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	u, err := h.users.Create(r.Context(), service.AdminUserInput{
		Email: req.Email, Password: req.Password, Username: req.Username, FirstName: req.FirstName,
		LastName: req.LastName, Role: req.Role, Confirmed: req.Confirmed,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, toUserResponse(u))
}

// Update handles PATCH /admin/users/{id}.
func (h *UserAdminHandler) Update(w http.ResponseWriter, r *http.Request) {
	actor, ok := currentUser(w, r)
	if !ok {
		return
	}
	id, ok := userIDFromPath(w, r)
	if !ok {
		return
	}
	var req updateUserRequest
	if err := readJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	u, err := h.users.Update(r.Context(), actor, id, service.AdminUserUpdate{
		Email: req.Email, Username: req.Username, FirstName: req.FirstName, LastName: req.LastName,
		Role: req.Role, Confirmed: req.Confirmed, Password: req.Password,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toUserResponse(u))
}

// Delete handles DELETE /admin/users/{id}.
func (h *UserAdminHandler) Delete(w http.ResponseWriter, r *http.Request) {
	actor, ok := currentUser(w, r)
	if !ok {
		return
	}
	id, ok := userIDFromPath(w, r)
	if !ok {
		return
	}
	if err := h.users.Delete(r.Context(), actor, id); err != nil {
		writeServiceError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// Confirm handles POST /admin/users/{id}/confirm.
func (h *UserAdminHandler) Confirm(w http.ResponseWriter, r *http.Request) {
	id, ok := userIDFromPath(w, r)
	if !ok {
		return
	}
	u, err := h.users.Confirm(r.Context(), id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toUserResponse(u))
}
