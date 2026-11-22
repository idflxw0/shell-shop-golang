package handler

// registerRequest is the body of the POST /auth/register request.
type registerRequest struct {
	Email     string `json:"email"`
	Password  string `json:"password"`
	Username  string `json:"username"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
}

// registerResponse is returned after a successful registration.
type registerResponse struct {
	UserID int64 `json:"user_id"`
}

// loginRequest is the body of POST /auth/login.
type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// loginResponse is returned after a successful login.
type loginResponse struct {
	Token string `json:"token"`
	Role  string `json:"role"`
}
