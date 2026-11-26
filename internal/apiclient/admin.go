package apiclient

import (
	"context"
	"net/url"
	"strconv"
	"time"
)

// User roles, as the server sends them.
const (
	RoleClient = "client"
	RoleAdmin  = "admin"
)

// User is an account, as seen by an administrator. It never carries a password.
type User struct {
	ID        int64     `json:"id"`
	Username  string    `json:"username"`
	FirstName string    `json:"first_name"`
	LastName  string    `json:"last_name"`
	Email     string    `json:"email"`
	Role      string    `json:"role"`
	Confirmed bool      `json:"confirmed"`
	CreatedAt time.Time `json:"created_at"`
}

// NewProduct holds the data of a product to create.
type NewProduct struct {
	Name         string `json:"name"`
	Description  string `json:"description"`
	Category     string `json:"category"`
	PriceHTCents int64  `json:"price_ht_cents"`
}

// AdminOrderItem is one requested line of an order created by an administrator.
type AdminOrderItem struct {
	ProductID int64 `json:"product_id"`
	Qty       int   `json:"qty"`
}

// AdminOrder describes an order created for a user; an empty Status means "en attente".
type AdminOrder struct {
	UserID int64            `json:"user_id"`
	Status string           `json:"status,omitempty"`
	Items  []AdminOrderItem `json:"items"`
}

// NewUser holds the data of an account to create; an empty Role means "client".
type NewUser struct {
	Email     string `json:"email"`
	Password  string `json:"password"`
	Username  string `json:"username"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Role      string `json:"role,omitempty"`
	Confirmed bool   `json:"confirmed"`
}

// UserUpdate holds the fields to change on an account. A nil field is not sent, so it stays as it is.
type UserUpdate struct {
	Email     *string `json:"email,omitempty"`
	Username  *string `json:"username,omitempty"`
	FirstName *string `json:"first_name,omitempty"`
	LastName  *string `json:"last_name,omitempty"`
	Role      *string `json:"role,omitempty"`
	Confirmed *bool   `json:"confirmed,omitempty"`
	Password  *string `json:"password,omitempty"`
}

func userPath(id int64) string {
	return "/admin/users/" + strconv.FormatInt(id, 10)
}

// AdminCreateProduct adds a product to the catalog; the server generates its PDT- id.
func (c *Client) AdminCreateProduct(ctx context.Context, p NewProduct) (Product, error) {
	var created Product
	if err := c.do(ctx, "POST", "/admin/products", p, &created); err != nil {
		return Product{}, err
	}
	return created, nil
}

// AdminListOrders returns the orders of everybody, newest first, or only those of userID when it is not nil.
func (c *Client) AdminListOrders(ctx context.Context, userID *int64) ([]OrderSummary, error) {
	path := "/admin/orders"
	if userID != nil {
		path += "?user_id=" + strconv.FormatInt(*userID, 10)
	}
	var res struct {
		Orders []OrderSummary `json:"orders"`
	}
	if err := c.do(ctx, "GET", path, nil, &res); err != nil {
		return nil, err
	}
	return res.Orders, nil
}

// AdminChangeOrderStatus moves an order to a new status. A reason is required to cancel.
func (c *Client) AdminChangeOrderStatus(ctx context.Context, businessID, status, reason string) (Order, error) {
	body := struct {
		Status string `json:"status"`
		Reason string `json:"reason,omitempty"`
	}{status, reason}

	var order Order
	if err := c.do(ctx, "PATCH", "/admin/orders/"+url.PathEscape(businessID)+"/status", body, &order); err != nil {
		return Order{}, err
	}
	return order, nil
}

// AdminCreateOrder creates an order for a user from the current products, without a cart.
func (c *Client) AdminCreateOrder(ctx context.Context, o AdminOrder) (Order, error) {
	var order Order
	if err := c.do(ctx, "POST", "/admin/orders", o, &order); err != nil {
		return Order{}, err
	}
	return order, nil
}

// AdminListUsers returns the accounts, optionally filtered by a text found in their email, username or names.
func (c *Client) AdminListUsers(ctx context.Context, q string) ([]User, error) {
	path := "/admin/users"
	if q != "" {
		path += "?" + url.Values{"q": {q}}.Encode()
	}
	var res struct {
		Users []User `json:"users"`
	}
	if err := c.do(ctx, "GET", path, nil, &res); err != nil {
		return nil, err
	}
	return res.Users, nil
}

// AdminCreateUser creates an account, optionally already confirmed.
func (c *Client) AdminCreateUser(ctx context.Context, u NewUser) (User, error) {
	var created User
	if err := c.do(ctx, "POST", "/admin/users", u, &created); err != nil {
		return User{}, err
	}
	return created, nil
}

// AdminUpdateUser changes some fields of an account.
func (c *Client) AdminUpdateUser(ctx context.Context, id int64, u UserUpdate) (User, error) {
	var updated User
	if err := c.do(ctx, "PATCH", userPath(id), u, &updated); err != nil {
		return User{}, err
	}
	return updated, nil
}

// AdminDeleteUser deletes an account. The server refuses (409) if the user has orders.
func (c *Client) AdminDeleteUser(ctx context.Context, id int64) error {
	return c.do(ctx, "DELETE", userPath(id), nil, nil)
}

// AdminConfirmUser marks an account as confirmed.
func (c *Client) AdminConfirmUser(ctx context.Context, id int64) (User, error) {
	var confirmed User
	if err := c.do(ctx, "POST", userPath(id)+"/confirm", nil, &confirmed); err != nil {
		return User{}, err
	}
	return confirmed, nil
}
