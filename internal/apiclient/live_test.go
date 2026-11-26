package apiclient

import (
	"context"
	"errors"
	"fmt"
	"os"
	"testing"
	"time"
)


func TestLiveAgainstARunningServer(t *testing.T) {
	url, adminEmail, adminPassword := os.Getenv("API_URL"), os.Getenv("ADMIN_EMAIL"), os.Getenv("ADMIN_PASSWORD")
	if url == "" || adminEmail == "" || adminPassword == "" {
		t.Skip("API_URL, ADMIN_EMAIL and ADMIN_PASSWORD are not set")
	}
	ctx := context.Background()

	admin := New(url)
	res, err := admin.Login(ctx, adminEmail, adminPassword)
	if err != nil || res.Role != RoleAdmin || len(admin.Token()) != 43 {
		t.Fatalf("admin login: %+v, %v", res, err)
	}

	// Catalog.
	found, err := admin.SearchProducts(ctx, ProductSearch{Q: "keyboard"})
	if err != nil || len(found) == 0 {
		t.Fatalf("search: %v, %v", found, err)
	}
	keyboard := found[0]
	t.Logf("found %s %q at %d cents TTC", keyboard.BusinessID, keyboard.Name, keyboard.PriceTTCCents)
	byID, err := admin.GetProduct(ctx, keyboard.BusinessID)
	if err != nil || byID.Name != keyboard.Name || byID.ID != keyboard.ID || byID.CreatedAt.IsZero() || byID.PriceTTCCents != keyboard.PriceTTCCents {
		t.Fatalf("GetProduct: %+v, %v", byID, err)
	}

	// An admin creates a confirmed customer, who logs in.
	email := fmt.Sprintf("apiclient-%d@example.com", time.Now().UnixNano())
	user, err := admin.AdminCreateUser(ctx, NewUser{
		Email: email, Password: "client-pass-1", Username: fmt.Sprintf("apiclient%d", time.Now().UnixNano()),
		FirstName: "Api", LastName: "Client", Confirmed: true,
	})
	if err != nil || user.ID == 0 || user.Role != RoleClient || !user.Confirmed {
		t.Fatalf("AdminCreateUser: %+v, %v", user, err)
	}
	customer := New(url)
	if _, err := customer.Login(ctx, email, "client-pass-1"); err != nil {
		t.Fatal(err)
	}

	// A customer cannot use the admin API.
	var apiErr *APIError
	if _, err := customer.AdminListUsers(ctx, ""); !errors.As(err, &apiErr) || apiErr.Status != 403 {
		t.Errorf("a customer on an admin route: got %v, want a 403 APIError", err)
	}

	// Cart.
	cart, err := customer.GetCart(ctx)
	if err != nil || len(cart.Items) != 0 || cart.BusinessID == "" {
		t.Fatalf("new cart: %+v, %v", cart, err)
	}
	oldBasket := cart.BusinessID
	if cart, err = customer.AddCartItem(ctx, keyboard.ID, 2); err != nil || len(cart.Items) != 1 {
		t.Fatalf("AddCartItem: %+v, %v", cart, err)
	}
	line := cart.Items[0]
	if line.Qty != 2 || line.BusinessID != keyboard.BusinessID || line.LineTTCCents != 2*keyboard.PriceTTCCents || cart.TotalTTCCents != line.LineTTCCents {
		t.Errorf("cart line: %+v, total %d", line, cart.TotalTTCCents)
	}
	if cart, err = customer.SetCartItemQty(ctx, line.ProductID, 3); err != nil || cart.TotalTTCCents != 3*keyboard.PriceTTCCents {
		t.Errorf("SetCartItemQty: %+v, %v", cart, err)
	}

	// Payment.
	if _, err := customer.Pay(ctx, Card{Number: "4111", ExpMonth: 1, ExpYear: 2020, CVC: "1"}); !errors.As(err, &apiErr) || apiErr.Status != 400 {
		t.Errorf("an invalid card: got %v, want a 400 APIError", err)
	}
	order, err := customer.Pay(ctx, Card{Number: "4111 1111 1111 1111", ExpMonth: 12, ExpYear: time.Now().Year() + 2, CVC: "123"})
	if err != nil {
		t.Fatalf("Pay: %v", err)
	}
	if order.Status != StatusPaid || order.UserID != user.ID || order.TotalTTCCents != 3*keyboard.PriceTTCCents ||
		order.BasketID == nil || *order.BasketID != oldBasket || len(order.Items) != 1 || len(order.History) != 1 || order.History[0].From != nil {
		t.Errorf("order: %+v", order)
	}
	if cart, _ = customer.GetCart(ctx); len(cart.Items) != 0 || cart.BusinessID == oldBasket {
		t.Errorf("after payment the cart must be empty with a new id: %+v", cart)
	}

	// Orders: the customer sees theirs; an admin walks it forward.
	list, err := customer.ListOrders(ctx)
	if err != nil || len(list) != 1 || list[0].BusinessID != order.BusinessID {
		t.Fatalf("ListOrders: %+v, %v", list, err)
	}
	if _, err := admin.AdminChangeOrderStatus(ctx, order.BusinessID, StatusDelivered, ""); !errors.As(err, &apiErr) || apiErr.Status != 400 {
		t.Errorf("skipping a status: got %v, want a 400 APIError", err)
	}
	moved, err := admin.AdminChangeOrderStatus(ctx, order.BusinessID, StatusShipping, "")
	if err != nil || moved.Status != StatusShipping || len(moved.History) != 2 || moved.History[1].From == nil || *moved.History[1].From != StatusPaid {
		t.Errorf("AdminChangeOrderStatus: %+v, %v", moved, err)
	}
	if _, err := customer.GetOrder(ctx, order.BusinessID); err != nil {
		t.Errorf("a customer reads their own order: %v", err)
	}

	// An admin creates an order for the customer.
	created, err := admin.AdminCreateOrder(ctx, AdminOrder{UserID: user.ID, Items: []AdminOrderItem{{ProductID: line.ProductID, Qty: 1}}})
	if err != nil || created.Status != StatusPending || created.BasketID != nil || created.UserID != user.ID {
		t.Errorf("AdminCreateOrder: %+v, %v", created, err)
	}

	// A user with orders cannot be deleted.
	if err := admin.AdminDeleteUser(ctx, user.ID); !errors.As(err, &apiErr) || apiErr.Status != 409 {
		t.Errorf("deleting a user with orders: got %v, want a 409 APIError", err)
	}

	// Logout forgets the token and the server refuses it afterwards.
	oldToken := customer.Token()
	if err := customer.Logout(ctx); err != nil || customer.Token() != "" {
		t.Errorf("Logout: %v, token %q", err, customer.Token())
	}
	customer.SetToken(oldToken)
	if _, err := customer.GetCart(ctx); !errors.As(err, &apiErr) || apiErr.Status != 401 {
		t.Errorf("a token used after logout: got %v, want a 401 APIError", err)
	}
}
