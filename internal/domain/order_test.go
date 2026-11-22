package domain

import (
	"errors"
	"strings"
	"testing"
)

// The seven allowed transitions of docs/04-domain-model.md.
var allowed = map[[2]Status]bool{
	{StatusPending, StatusPaid}:       true,
	{StatusPending, StatusCancelled}:  true,
	{StatusPaid, StatusShipping}:      true,
	{StatusPaid, StatusCancelled}:     true,
	{StatusShipping, StatusDelivered}: true,
	{StatusShipping, StatusCancelled}: true,
}

func TestCanTransitionCoversEveryPair(t *testing.T) {
	for _, from := range Statuses() {
		for _, to := range Statuses() {
			want := allowed[[2]Status{from, to}]
			if got := CanTransition(from, to); got != want {
				t.Errorf("CanTransition(%q, %q) = %v, want %v", from, to, got, want)
			}
		}
	}
	if len(allowed) != 6 {
		t.Fatalf("the table above must list the allowed transitions, has %d", len(allowed))
	}
}

func TestTerminalStatuses(t *testing.T) {
	want := map[Status]bool{StatusDelivered: true, StatusCancelled: true}
	for _, s := range Statuses() {
		if got := s.IsTerminal(); got != want[s] {
			t.Errorf("%q.IsTerminal() = %v, want %v", s, got, want[s])
		}
	}
	if Status("inconnu").Valid() {
		t.Error("an unknown status must not be valid")
	}
}

func TestStatusLabelsAreTheFrenchOnes(t *testing.T) {
	want := []string{"en attente", "payé", "en cours de livraison", "livré", "annulé"}
	for i, s := range Statuses() {
		if string(s) != want[i] {
			t.Errorf("status %d: got %q, want %q", i, s, want[i])
		}
	}
}

func TestValidateStatusChange(t *testing.T) {
	// Every allowed transition is accepted (cancelling with a reason).
	for pair := range allowed {
		if err := ValidateStatusChange(pair[0], pair[1], "client request"); err != nil {
			t.Errorf("%q → %q should be accepted: %v", pair[0], pair[1], err)
		}
	}

	// A forbidden transition names the allowed ones.
	err := ValidateStatusChange(StatusPending, StatusDelivered, "")
	if !errors.Is(err, ErrInvalidTransition) || !strings.Contains(err.Error(), "payé, annulé") {
		t.Errorf("got %v, want ErrInvalidTransition listing the allowed statuses", err)
	}

	// Nothing leaves a final status.
	for _, final := range []Status{StatusDelivered, StatusCancelled} {
		if err := ValidateStatusChange(final, StatusPaid, ""); !errors.Is(err, ErrInvalidTransition) {
			t.Errorf("%q is final: got %v", final, err)
		}
	}

	// Staying in the same status is not a transition.
	if err := ValidateStatusChange(StatusPaid, StatusPaid, ""); !errors.Is(err, ErrInvalidTransition) {
		t.Errorf("same status: got %v", err)
	}

	// Cancelling needs a reason, and spaces do not count.
	for _, reason := range []string{"", "   "} {
		if err := ValidateStatusChange(StatusPaid, StatusCancelled, reason); !errors.Is(err, ErrInvalidInput) {
			t.Errorf("cancelling with reason %q: got %v, want ErrInvalidInput", reason, err)
		}
	}

	// Moving forward needs no reason.
	if err := ValidateStatusChange(StatusPaid, StatusShipping, ""); err != nil {
		t.Errorf("shipping needs no reason: %v", err)
	}

	// Unknown statuses are rejected.
	if err := ValidateStatusChange("bogus", StatusPaid, ""); !errors.Is(err, ErrInvalidInput) {
		t.Errorf("unknown from: got %v", err)
	}
	if err := ValidateStatusChange(StatusPending, "bogus", ""); !errors.Is(err, ErrInvalidInput) {
		t.Errorf("unknown to: got %v", err)
	}
}

func TestAllowedTransitionsReturnsACopy(t *testing.T) {
	got := AllowedTransitions(StatusPending)
	got[0] = StatusDelivered
	if !CanTransition(StatusPending, StatusPaid) {
		t.Error("modifying the returned slice must not change the state machine")
	}
}

func TestNewOrderValidate(t *testing.T) {
	line := NewOrderItem{ProductID: 1, NameSnapshot: "Mug", UnitHTCents: 1000, UnitTTCCents: 1200, Qty: 2}
	tests := []struct {
		name string
		in   NewOrder
		ok   bool
	}{
		{"valid, paid", NewOrder{Status: StatusPaid, Items: []NewOrderItem{line}}, true},
		{"valid, pending", NewOrder{Status: StatusPending, Items: []NewOrderItem{line}}, true},
		{"no items", NewOrder{Status: StatusPaid}, false},
		{"unknown status", NewOrder{Status: "bogus", Items: []NewOrderItem{line}}, false},
		{"final status", NewOrder{Status: StatusDelivered, Items: []NewOrderItem{line}}, false},
		{"cancelled at creation", NewOrder{Status: StatusCancelled, Items: []NewOrderItem{line}}, false},
		{"zero quantity", NewOrder{Status: StatusPaid, Items: []NewOrderItem{{Qty: 0}}}, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.in.Validate()
			if tc.ok && err != nil {
				t.Errorf("unexpected error: %v", err)
			}
			if !tc.ok && !errors.Is(err, ErrInvalidInput) {
				t.Errorf("got %v, want ErrInvalidInput", err)
			}
		})
	}
}

func TestNewOrderTotalTTC(t *testing.T) {
	n := NewOrder{Items: []NewOrderItem{
		{UnitTTCCents: 1200, Qty: 2},
		{UnitTTCCents: 999, Qty: 1},
	}}
	if got := n.TotalTTC(); got != 3399 {
		t.Errorf("TotalTTC: got %d, want 3399", got)
	}
	if got := (OrderItem{UnitTTCCents: 1200, Qty: 3}).LineTTC(); got != 3600 {
		t.Errorf("LineTTC: got %d", got)
	}
}
