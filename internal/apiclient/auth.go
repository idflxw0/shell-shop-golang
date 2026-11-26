package apiclient

import "context"

type LoginResult struct {
	Token string `json:"token"`
	Role  string `json:"role"`
}

func (c *Client) Login(ctx context.Context, email, password string) (LoginResult, error) {
	var res LoginResult
	body := map[string]string{"email": email, "password": password}

	if err := c.do(ctx, "POST", "/auth/login", body, &res); err != nil {
		return LoginResult{}, err
	}
	c.token = res.Token
	return res, nil
}

type RegisterRequest struct {
	Email     string `json:"email"`
	Password  string `json:"password"`
	Username  string `json:"username"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
}

func (c *Client) Register(ctx context.Context, req RegisterRequest) (int64, error) {
	var res struct {
		UserID int64 `json:"user_id"`
	}

	if err := c.do(ctx, "POST", "/auth/register", req, &res); err != nil {
		return 0, err
	}

	return res.UserID, nil

}

func (c *Client) Logout(ctx context.Context) error {
	err := c.do(ctx, "POST", "/auth/logout", nil, nil)
	c.token = ""
	return err
}

func (c *Client) Confirm(ctx context.Context, email, code string) error {
	body := map[string]string{"email": email, "code": code}
	return c.do(ctx, "POST", "/auth/confirm", body, nil)
}

func (c *Client) ResendConfirmation(ctx context.Context, email string) error {
	return c.do(ctx, "POST", "/auth/confirm/resend", map[string]string{"email": email}, nil)
}

func (c *Client) ForgotPassword(ctx context.Context, email string) error {
	return c.do(ctx, "POST", "/auth/password/forgot", map[string]string{"email": email}, nil)
}

func (c *Client) ResetPassword(ctx context.Context, email, code, newPassword string) error {
	body := map[string]string{"email": email, "code": code, "new_password": newPassword}
	return c.do(ctx, "POST", "/auth/password/reset", body, nil)
}
