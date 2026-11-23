package handler

import (
	"time"

	"github.com/idflxw0/shell-shop-golang/internal/domain"
)

// userResponse is the User of the API contract: it never contains the password hash or salt.
type userResponse struct {
	ID        int64     `json:"id"`
	Username  string    `json:"username"`
	FirstName string    `json:"first_name"`
	LastName  string    `json:"last_name"`
	Email     string    `json:"email"`
	Role      string    `json:"role"`
	Confirmed bool      `json:"confirmed"`
	CreatedAt time.Time `json:"created_at"`
}

func toUserResponse(u domain.User) userResponse {
	return userResponse{
		ID: u.ID, Username: u.Username, FirstName: u.FirstName, LastName: u.LastName,
		Email: u.Email, Role: u.Role, Confirmed: u.Confirmed, CreatedAt: u.CreatedAt,
	}
}

type usersResponse struct {
	Users []userResponse `json:"users"`
}

// createUserRequest is the body of POST /admin/users.
type createUserRequest struct {
	Email     string `json:"email"`
	Password  string `json:"password"`
	Username  string `json:"username"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Role      string `json:"role"`
	Confirmed bool   `json:"confirmed"`
}

// updateUserRequest is the body of PATCH /admin/users/{id}; an absent field is left unchanged.
type updateUserRequest struct {
	Email     *string `json:"email"`
	Username  *string `json:"username"`
	FirstName *string `json:"first_name"`
	LastName  *string `json:"last_name"`
	Role      *string `json:"role"`
	Confirmed *bool   `json:"confirmed"`
	Password  *string `json:"password"`
}
