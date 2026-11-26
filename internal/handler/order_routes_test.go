package handler

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/idflxw0/shell-shop-golang/internal/domain"
	"github.com/idflxw0/shell-shop-golang/internal/service"
)

type fakeOrderAdmin struct {
	order domain.Order
	err   error
	list  []domain.Order
	calls []string
	input service.AdminOrderInput
}

func (f *fakeOrderAdmin) List(ctx context.Context, userID *int64) ([]domain.Order, error) {
	if userID == nil {
		f.calls = append(f.calls, "list:all")
	} else {
		f.calls = append(f.calls, fmt.Sprintf("list:user%d", *userID))
	}
	return f.list, f.err
}

func (f *fakeOrderAdmin) Get(ctx context.Context, bid string) (domain.Order, error) {
	f.calls = append(f.calls, "get:"+bid)
	return f.order, f.err
}

func (f *fakeOrderAdmin) ChangeStatus(ctx context.Context, admin domain.User, bid string, to domain.Status, reason string) (domain.Order, error) {
	f.calls = append(f.calls, fmt.Sprintf("status:%d:%s:%s:%q", admin.ID, bid, to, reason))
	return f.order, f.err
}

func (f *fakeOrderAdmin) CreateForUser(ctx context.Context, admin domain.User, in service.AdminOrderInput) (domain.Order, error) {
	f.calls = append(f.calls, fmt.Sprintf("create:%d", admin.ID))
	f.input = in
	return f.order, f.err
}

func orderApp(auth *fakeAuth, orders *fakeOrders, admin *fakeOrderAdmin) app {
	a := newApp(auth, &fakeCatalog{}, &fakeCart{})
	a.orders, a.admin = orders, admin
	return a
}

func TestOrderRoutesRequireAuthentication(t *testing.T) {
	for _, rt := range []struct{ method, path, body string }{
		{"GET", "/orders", ""},
		{"GET", "/orders/CMD-1F2S8B", ""},
		{"GET", "/admin/orders", ""},
		{"PATCH", "/admin/orders/CMD-1F2S8B/status", `{"status":"livré"}`},
		{"POST", "/admin/orders", `{"user_id":1}`},
	} {
		rec := orderApp(&fakeAuth{}, &fakeOrders{}, &fakeOrderAdmin{}).do(t, rt.method, rt.path, rt.body, "")
		if rec.Code != http.StatusUnauthorized {
			t.Errorf("%s %s: got %d, want 401", rt.method, rt.path, rec.Code)
		}
	}
}

func TestListOrders(t *testing.T) {
	orders := &fakeOrders{list: []domain.Order{paidOrder()}}
	rec := orderApp(asClient, orders, &fakeOrderAdmin{}).do(t, "GET", "/orders", "", "tok")
	if rec.Code != http.StatusOK || len(orders.calls) != 1 || orders.calls[0] != "list:1" {
		t.Fatalf("got %d, calls %v", rec.Code, orders.calls)
	}
	var got struct {
		Orders []map[string]any `json:"orders"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil || len(got.Orders) != 1 {
		t.Fatalf("body: %s (%v)", rec.Body.String(), err)
	}
	o := got.Orders[0]
	if o["business_id"] != "CMD-1F2S8B" || o["status"] != "payé" || o["total_ttc_cents"] != float64(21200) {
		t.Errorf("summary: %v", o)
	}
	if _, hasItems := o["items"]; hasItems {
		t.Error("a summary must not contain the lines")
	}

	rec = orderApp(asClient, &fakeOrders{}, &fakeOrderAdmin{}).do(t, "GET", "/orders", "", "tok")
	if strings.TrimSpace(rec.Body.String()) != `{"orders":[]}` {
		t.Errorf("no orders must give an empty list, got %s", rec.Body.String())
	}
}

func TestAdminListOrders(t *testing.T) {
	t.Run("all orders, with the owner of each", func(t *testing.T) {
		orders, admin := &fakeOrders{}, &fakeOrderAdmin{list: []domain.Order{paidOrder()}}
		rec := orderApp(asAdmin, orders, admin).do(t, "GET", "/admin/orders", "", "tok")
		if rec.Code != http.StatusOK || len(admin.calls) != 1 || admin.calls[0] != "list:all" || len(orders.calls) != 0 {
			t.Fatalf("got %d, calls %v", rec.Code, admin.calls)
		}
		var got struct {
			Orders []map[string]any `json:"orders"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil || len(got.Orders) != 1 {
			t.Fatalf("body: %s (%v)", rec.Body.String(), err)
		}
		if got.Orders[0]["business_id"] != "CMD-1F2S8B" || got.Orders[0]["user_id"] != float64(1) {
			t.Errorf("summary: %v", got.Orders[0])
		}
	})
	t.Run("filtered by user", func(t *testing.T) {
		admin := &fakeOrderAdmin{}
		rec := orderApp(asAdmin, &fakeOrders{}, admin).do(t, "GET", "/admin/orders?user_id=7", "", "tok")
		if rec.Code != http.StatusOK || admin.calls[0] != "list:user7" {
			t.Errorf("got %d, calls %v", rec.Code, admin.calls)
		}
		if !strings.Contains(rec.Body.String(), `"orders":[]`) {
			t.Errorf("an empty list is [] and not null: %s", rec.Body.String())
		}
	})
	t.Run("a bad user_id is a 400", func(t *testing.T) {
		for _, bad := range []string{"abc", "0", "-3", "1.5"} {
			admin := &fakeOrderAdmin{}
			rec := orderApp(asAdmin, &fakeOrders{}, admin).do(t, "GET", "/admin/orders?user_id="+bad, "", "tok")
			if rec.Code != http.StatusBadRequest || len(admin.calls) != 0 {
				t.Errorf("user_id=%s: got %d, calls %v", bad, rec.Code, admin.calls)
			}
		}
	})
	t.Run("a client is refused", func(t *testing.T) {
		admin := &fakeOrderAdmin{}
		rec := orderApp(asClient, &fakeOrders{}, admin).do(t, "GET", "/admin/orders", "", "tok")
		if rec.Code != http.StatusForbidden || len(admin.calls) != 0 {
			t.Errorf("got %d, calls %v", rec.Code, admin.calls)
		}
	})
	t.Run("a failure is reported", func(t *testing.T) {
		rec := orderApp(asAdmin, &fakeOrders{}, &fakeOrderAdmin{err: errors.New("db down")}).do(t, "GET", "/admin/orders", "", "tok")
		if rec.Code != http.StatusInternalServerError {
			t.Errorf("got %d, want 500", rec.Code)
		}
	})
}

func TestGetOrderUsesTheRightServiceForTheRole(t *testing.T) {
	t.Run("a client reads their own", func(t *testing.T) {
		orders, admin := &fakeOrders{order: paidOrder()}, &fakeOrderAdmin{}
		rec := orderApp(asClient, orders, admin).do(t, "GET", "/orders/CMD-1F2S8B", "", "tok")
		if rec.Code != http.StatusOK || orders.calls[0] != "getmine:1:CMD-1F2S8B" || len(admin.calls) != 0 {
			t.Errorf("got %d, calls %v / %v", rec.Code, orders.calls, admin.calls)
		}
	})
	t.Run("an admin reads any", func(t *testing.T) {
		orders, admin := &fakeOrders{}, &fakeOrderAdmin{order: paidOrder()}
		rec := orderApp(asAdmin, orders, admin).do(t, "GET", "/orders/CMD-1F2S8B", "", "tok")
		if rec.Code != http.StatusOK || admin.calls[0] != "get:CMD-1F2S8B" || len(orders.calls) != 0 {
			t.Errorf("got %d, calls %v / %v", rec.Code, orders.calls, admin.calls)
		}
	})
	t.Run("someone else's order is a 404", func(t *testing.T) {
		rec := orderApp(asClient, &fakeOrders{err: domain.ErrNotFound}, &fakeOrderAdmin{}).do(t, "GET", "/orders/CMD-1F2S8B", "", "tok")
		if rec.Code != http.StatusNotFound {
			t.Errorf("got %d, want 404", rec.Code)
		}
	})
}

func TestChangeStatusRoute(t *testing.T) {
	body := `{"status":" en cours de livraison ","reason":""}`

	t.Run("admin changes the status", func(t *testing.T) {
		admin := &fakeOrderAdmin{order: paidOrder()}
		rec := orderApp(asAdmin, &fakeOrders{}, admin).do(t, "PATCH", "/admin/orders/CMD-1F2S8B/status", body, "tok")
		if rec.Code != http.StatusOK || admin.calls[0] != `status:2:CMD-1F2S8B:en cours de livraison:""` {
			t.Errorf("got %d, calls %v", rec.Code, admin.calls)
		}
	})
	t.Run("a client is forbidden", func(t *testing.T) {
		admin := &fakeOrderAdmin{}
		rec := orderApp(asClient, &fakeOrders{}, admin).do(t, "PATCH", "/admin/orders/CMD-1F2S8B/status", body, "tok")
		if rec.Code != http.StatusForbidden || len(admin.calls) != 0 {
			t.Errorf("got %d, calls %v", rec.Code, admin.calls)
		}
	})
	for name, tc := range map[string]struct {
		body string
		err  error
		want int
	}{
		"forbidden transition": {body, domain.ErrInvalidTransition, http.StatusBadRequest},
		"missing reason":       {`{"status":"annulé"}`, domain.ErrInvalidInput, http.StatusBadRequest},
		"order moved on":       {body, domain.ErrConflict, http.StatusConflict},
		"unknown order":        {body, domain.ErrNotFound, http.StatusNotFound},
		"malformed body":       {`{nope`, nil, http.StatusBadRequest},
		"unknown field":        {`{"status":"livré","force":true}`, nil, http.StatusBadRequest},
	} {
		t.Run(name, func(t *testing.T) {
			rec := orderApp(asAdmin, &fakeOrders{}, &fakeOrderAdmin{err: tc.err}).do(t, "PATCH", "/admin/orders/CMD-1F2S8B/status", tc.body, "tok")
			if rec.Code != tc.want {
				t.Errorf("got %d, want %d", rec.Code, tc.want)
			}
		})
	}
}

func TestCreateOrderRoute(t *testing.T) {
	body := `{"user_id":7,"status":"payé","items":[{"product_id":1,"qty":2},{"product_id":3,"qty":1}]}`

	t.Run("admin creates an order", func(t *testing.T) {
		admin := &fakeOrderAdmin{order: paidOrder()}
		rec := orderApp(asAdmin, &fakeOrders{}, admin).do(t, "POST", "/admin/orders", body, "tok")
		if rec.Code != http.StatusCreated {
			t.Fatalf("got %d (%s)", rec.Code, rec.Body.String())
		}
		in := admin.input
		if in.UserID != 7 || in.Status != domain.StatusPaid || len(in.Items) != 2 || in.Items[0] != (service.AdminOrderItem{ProductID: 1, Qty: 2}) {
			t.Errorf("input passed to the service: %+v", in)
		}
	})
	t.Run("the status is optional", func(t *testing.T) {
		admin := &fakeOrderAdmin{order: paidOrder()}
		orderApp(asAdmin, &fakeOrders{}, admin).do(t, "POST", "/admin/orders", `{"user_id":7,"items":[{"product_id":1,"qty":1}]}`, "tok")
		if admin.input.Status != "" {
			t.Errorf("an absent status must stay empty so the service applies its default, got %q", admin.input.Status)
		}
	})
	t.Run("a client is forbidden", func(t *testing.T) {
		admin := &fakeOrderAdmin{}
		rec := orderApp(asClient, &fakeOrders{}, admin).do(t, "POST", "/admin/orders", body, "tok")
		if rec.Code != http.StatusForbidden || len(admin.calls) != 0 {
			t.Errorf("got %d, calls %v", rec.Code, admin.calls)
		}
	})
	for name, tc := range map[string]struct {
		body string
		err  error
		want int
	}{
		"unknown user or product": {body, domain.ErrNotFound, http.StatusNotFound},
		"invalid order":           {body, domain.ErrInvalidInput, http.StatusBadRequest},
		"malformed body":          {`[`, nil, http.StatusBadRequest},
		"unknown field":           {`{"user_id":7,"total":1}`, nil, http.StatusBadRequest},
	} {
		t.Run(name, func(t *testing.T) {
			rec := orderApp(asAdmin, &fakeOrders{}, &fakeOrderAdmin{err: tc.err}).do(t, "POST", "/admin/orders", tc.body, "tok")
			if rec.Code != tc.want {
				t.Errorf("got %d, want %d", rec.Code, tc.want)
			}
		})
	}
}
