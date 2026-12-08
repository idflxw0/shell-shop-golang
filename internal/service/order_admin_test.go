package service

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/idflxw0/shell-shop-golang/internal/domain"
)

func (f *fakeOrderRepo) FindByBusinessID(ctx context.Context, bid string) (domain.Order, error) {
	o, ok := f.byBID[bid]
	if !ok {
		return domain.Order{}, domain.ErrNotFound
	}
	return o, nil
}

func (f *fakeOrderRepo) ListForUser(ctx context.Context, userID int64) ([]domain.Order, error) {
	return f.list, nil
}

func (f *fakeOrderRepo) ListAll(ctx context.Context, userID *int64) ([]domain.Order, error) {
	f.listedFor = userID
	return f.list, f.err
}

func (f *fakeOrderRepo) UpdateStatus(ctx context.Context, id int64, from, to domain.Status, reason string, by int64) (domain.Order, error) {
	f.updates = append(f.updates, fmt.Sprintf("%d:%s>%s:%q:by%d", id, from, to, reason, by))
	if f.err != nil {
		return domain.Order{}, f.err
	}
	return domain.Order{ID: id, Status: to}, nil
}

type fakeUserFinder struct {
	domain.UserRepository
	known map[int64]bool
}

func (f fakeUserFinder) FindByID(ctx context.Context, id int64) (domain.User, error) {
	if !f.known[id] {
		return domain.User{}, domain.ErrNotFound
	}
	return domain.User{ID: id}, nil
}

type fakeProductLookup struct {
	domain.ProductRepository
	byID map[int64]domain.Product
}

func (f fakeProductLookup) FindByIDs(ctx context.Context, ids []int64) ([]domain.Product, error) {
	var out []domain.Product
	for _, id := range ids {
		if p, ok := f.byID[id]; ok {
			out = append(out, p)
		}
	}
	return out, nil
}

var (
	admin  = domain.User{ID: 1, Role: domain.RoleAdmin}
	order9 = domain.Order{ID: 9, BusinessID: "CMD-1F2S8B", UserID: 7, Status: domain.StatusPaid}
)

func newOrderSvc(repo *fakeOrderRepo) *OrderAdminService {
	users := fakeUserFinder{known: map[int64]bool{7: true}}
	products := fakeProductLookup{byID: map[int64]domain.Product{
		1: {ID: 1, Name: "Keyboard", PriceHTCents: 8333, PriceTTCCents: 10000},
		2: {ID: 2, Name: "Cable", PriceHTCents: 1000, PriceTTCCents: 1200},
	}}
	return NewOrderAdminService(repo, users, products)
}

func TestListMineReturnsTheRepositoryList(t *testing.T) {
	repo := &fakeOrderRepo{list: []domain.Order{order9}}
	got, err := NewOrderService(repo, nil, nil, nil).ListMine(context.Background(), 7)
	if err != nil || len(got) != 1 || got[0].BusinessID != "CMD-1F2S8B" {
		t.Errorf("got %+v, %v", got, err)
	}
}

func TestGetMine(t *testing.T) {
	svc := NewOrderService(&fakeOrderRepo{byBID: map[string]domain.Order{"CMD-1F2S8B": order9}}, nil, nil, nil)
	ctx := context.Background()

	for _, tc := range []struct {
		name   string
		userID int64
		id     string
		ok     bool
	}{
		{"the owner", 7, "CMD-1F2S8B", true},
		{"the owner, lower case id", 7, " cmd-1f2s8b ", true},
		{"another user", 8, "CMD-1F2S8B", false},
		{"an unknown order", 7, "CMD-ZZZZZZ", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := svc.GetMine(ctx, tc.userID, tc.id)
			if tc.ok && err != nil {
				t.Errorf("unexpected error: %v", err)
			}
			if !tc.ok && !errors.Is(err, domain.ErrNotFound) {
				t.Errorf("got %v, want ErrNotFound (someone else's order must look like it does not exist)", err)
			}
		})
	}
}

func TestAdminGetReadsAnyOrder(t *testing.T) {
	svc := newOrderSvc(&fakeOrderRepo{byBID: map[string]domain.Order{"CMD-1F2S8B": order9}})
	if o, err := svc.Get(context.Background(), "cmd-1f2s8b"); err != nil || o.UserID != 7 {
		t.Errorf("got %+v, %v", o, err)
	}
	if _, err := svc.Get(context.Background(), "CMD-ZZZZZZ"); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("unknown order: got %v", err)
	}
}

func TestAdminListReturnsOrdersOfEverybodyOrOfOneUser(t *testing.T) {
	repo := &fakeOrderRepo{list: []domain.Order{order9}}
	svc := newOrderSvc(repo)

	got, err := svc.List(context.Background(), nil)
	if err != nil || len(got) != 1 || repo.listedFor != nil {
		t.Errorf("all: got %+v, %v, filter %v", got, err, repo.listedFor)
	}
	id := int64(7)
	if _, err := svc.List(context.Background(), &id); err != nil || repo.listedFor == nil || *repo.listedFor != 7 {
		t.Errorf("one user: %v, filter %v", err, repo.listedFor)
	}

	repo.err = errors.New("db down")
	if _, err := svc.List(context.Background(), nil); err == nil {
		t.Error("a repository error must be returned")
	}
}

func TestChangeStatus(t *testing.T) {
	ctx := context.Background()

	t.Run("applies an allowed change as the acting admin", func(t *testing.T) {
		repo := &fakeOrderRepo{byBID: map[string]domain.Order{"CMD-1F2S8B": order9}}
		o, err := newOrderSvc(repo).ChangeStatus(ctx, admin, "cmd-1f2s8b", domain.StatusShipping, "")
		if err != nil || o.Status != domain.StatusShipping {
			t.Fatalf("got %+v, %v", o, err)
		}
		if len(repo.updates) != 1 || repo.updates[0] != `9:payé>en cours de livraison:"":by1` {
			t.Errorf("update call: %v", repo.updates)
		}
	})

	t.Run("rejects invalid changes before touching the order", func(t *testing.T) {
		for name, tc := range map[string]struct {
			to     domain.Status
			reason string
			want   error
		}{
			"forbidden transition":  {domain.StatusDelivered, "", domain.ErrInvalidTransition},
			"cancel without reason": {domain.StatusCancelled, "  ", domain.ErrInvalidInput},
			"unknown status":        {"bogus", "", domain.ErrInvalidInput},
		} {
			repo := &fakeOrderRepo{byBID: map[string]domain.Order{"CMD-1F2S8B": order9}}
			if _, err := newOrderSvc(repo).ChangeStatus(ctx, admin, "CMD-1F2S8B", tc.to, tc.reason); !errors.Is(err, tc.want) {
				t.Errorf("%s: got %v, want %v", name, err, tc.want)
			}
			if len(repo.updates) != 0 {
				t.Errorf("%s: the order must not be updated", name)
			}
		}
	})

	t.Run("cancel with a reason", func(t *testing.T) {
		repo := &fakeOrderRepo{byBID: map[string]domain.Order{"CMD-1F2S8B": order9}}
		if _, err := newOrderSvc(repo).ChangeStatus(ctx, admin, "CMD-1F2S8B", domain.StatusCancelled, "out of stock"); err != nil {
			t.Errorf("unexpected error: %v", err)
		}
	})

	t.Run("unknown order and conflict", func(t *testing.T) {
		repo := &fakeOrderRepo{byBID: map[string]domain.Order{"CMD-1F2S8B": order9}}
		if _, err := newOrderSvc(repo).ChangeStatus(ctx, admin, "CMD-ZZZZZZ", domain.StatusShipping, ""); !errors.Is(err, domain.ErrNotFound) {
			t.Errorf("unknown order: got %v", err)
		}
		repo.err = domain.ErrConflict
		if _, err := newOrderSvc(repo).ChangeStatus(ctx, admin, "CMD-1F2S8B", domain.StatusShipping, ""); !errors.Is(err, domain.ErrConflict) {
			t.Errorf("stale status: got %v, want ErrConflict", err)
		}
	})
}

func TestCreateForUser(t *testing.T) {
	ctx := context.Background()

	t.Run("snapshots the current products, without a cart", func(t *testing.T) {
		repo := &fakeOrderRepo{}
		o, err := newOrderSvc(repo).CreateForUser(ctx, admin, AdminOrderInput{
			UserID: 7, Items: []AdminOrderItem{{ProductID: 1, Qty: 2}, {ProductID: 2, Qty: 1}},
		})
		if err != nil {
			t.Fatal(err)
		}
		n := repo.created[0]
		if n.UserID != 7 || n.BasketID != nil || n.ChangedBy != 1 || n.Status != domain.StatusPending {
			t.Errorf("NewOrder: %+v", n)
		}
		if len(n.Items) != 2 || n.Items[0].NameSnapshot != "Keyboard" || n.Items[0].UnitTTCCents != 10000 || n.Items[1].Qty != 1 {
			t.Errorf("items: %+v", n.Items)
		}
		if o.TotalTTCCents != 21200 {
			t.Errorf("total: got %d, want 21200", o.TotalTTCCents)
		}
	})

	t.Run("accepts a non-final initial status", func(t *testing.T) {
		repo := &fakeOrderRepo{}
		_, err := newOrderSvc(repo).CreateForUser(ctx, admin, AdminOrderInput{
			UserID: 7, Status: domain.StatusPaid, Items: []AdminOrderItem{{ProductID: 1, Qty: 1}},
		})
		if err != nil || repo.created[0].Status != domain.StatusPaid {
			t.Errorf("got %v, %+v", err, repo.created)
		}
	})

	rejected := map[string]struct {
		in   AdminOrderInput
		want error
	}{
		"unknown user":    {AdminOrderInput{UserID: 99, Items: []AdminOrderItem{{ProductID: 1, Qty: 1}}}, domain.ErrNotFound},
		"unknown product": {AdminOrderInput{UserID: 7, Items: []AdminOrderItem{{ProductID: 99, Qty: 1}}}, domain.ErrNotFound},
		"no items":        {AdminOrderInput{UserID: 7}, domain.ErrInvalidInput},
		"quantity 0":      {AdminOrderInput{UserID: 7, Items: []AdminOrderItem{{ProductID: 1, Qty: 0}}}, domain.ErrInvalidInput},
		"quantity 100":    {AdminOrderInput{UserID: 7, Items: []AdminOrderItem{{ProductID: 1, Qty: 100}}}, domain.ErrInvalidInput},
		"final status":    {AdminOrderInput{UserID: 7, Status: domain.StatusDelivered, Items: []AdminOrderItem{{ProductID: 1, Qty: 1}}}, domain.ErrInvalidInput},
		"unknown status":  {AdminOrderInput{UserID: 7, Status: "bogus", Items: []AdminOrderItem{{ProductID: 1, Qty: 1}}}, domain.ErrInvalidInput},
	}
	for name, tc := range rejected {
		t.Run(name, func(t *testing.T) {
			repo := &fakeOrderRepo{}
			_, err := newOrderSvc(repo).CreateForUser(ctx, admin, tc.in)
			if !errors.Is(err, tc.want) {
				t.Errorf("got %v, want %v", err, tc.want)
			}
			if len(repo.created) != 0 {
				t.Error("nothing may be stored")
			}
		})
	}
}
