package domain

import (
	"fmt"
	"strings"
	"time"
)

// Status is the state of an order. The values are the user-facing French labels.
type Status string

// Order statuses.
const (
	StatusPending   Status = "en attente"
	StatusPaid      Status = "payé"
	StatusShipping  Status = "en cours de livraison"
	StatusDelivered Status = "livré"
	StatusCancelled Status = "annulé"
)

// allowedTransitions is the order state machine. A status that is not a key (or
// has an empty list) is terminal. The database only checks the set of values;
// the transitions are enforced here.
var allowedTransitions = map[Status][]Status{
	StatusPending:  {StatusPaid, StatusCancelled},
	StatusPaid:     {StatusShipping, StatusCancelled},
	StatusShipping: {StatusDelivered, StatusCancelled},
}

// Statuses returns every status, in lifecycle order.
func Statuses() []Status {
	return []Status{StatusPending, StatusPaid, StatusShipping, StatusDelivered, StatusCancelled}
}

// Valid reports whether s is one of the five statuses.
func (s Status) Valid() bool {
	for _, v := range Statuses() {
		if s == v {
			return true
		}
	}
	return false
}

// IsTerminal reports whether no further change is possible from s.
func (s Status) IsTerminal() bool {
	return len(allowedTransitions[s]) == 0
}

// AllowedTransitions returns the statuses an order can move to from s.
func AllowedTransitions(from Status) []Status {
	return append([]Status(nil), allowedTransitions[from]...)
}

// CanTransition reports whether an order may move from one status to another.
func CanTransition(from, to Status) bool {
	for _, v := range allowedTransitions[from] {
		if v == to {
			return true
		}
	}
	return false
}

// ValidateStatusChange checks a status change: both statuses must exist, the
// transition must be allowed, and cancelling requires a non-empty reason.
func ValidateStatusChange(from, to Status, reason string) error {
	if !from.Valid() || !to.Valid() {
		return fmt.Errorf("%w: unknown status", ErrInvalidInput)
	}
	if !CanTransition(from, to) {
		allowed := make([]string, 0, len(allowedTransitions[from]))
		for _, v := range allowedTransitions[from] {
			allowed = append(allowed, string(v))
		}
		if len(allowed) == 0 {
			return fmt.Errorf("%w: %q is final, no further change is possible", ErrInvalidTransition, from)
		}
		return fmt.Errorf("%w: %q → %q (allowed: %s)", ErrInvalidTransition, from, to, strings.Join(allowed, ", "))
	}
	if to == StatusCancelled && strings.TrimSpace(reason) == "" {
		return fmt.Errorf("%w: a reason is required to cancel an order", ErrInvalidInput)
	}
	return nil
}

// Order is a purchase. Its lines are a snapshot of what was bought, and its
// history lists every status change.
type Order struct {
	ID            int64
	BusinessID    string // CMD-XXXXXX
	UserID        int64
	BasketID      *string // BSK- id of the paid cart; nil for an order created by an administrator
	PaymentRef    *string // payment at the payment provider (a Stripe PaymentIntent id); nil if there is none
	Status        Status
	CancelReason  *string // set if and only if Status is StatusCancelled
	TotalTTCCents int64
	CreatedAt     time.Time
	Items         []OrderItem
	History       []StatusChange
}

// OrderItem is one line of an order, frozen at purchase time.
type OrderItem struct {
	ID           int64
	ProductID    *int64 // nil if the product was deleted since
	NameSnapshot string
	UnitHTCents  int64
	UnitTTCCents int64
	Qty          int
}

// LineTTC returns the TTC total of the line.
func (i OrderItem) LineTTC() int64 {
	return i.UnitTTCCents * int64(i.Qty)
}

// StatusChange is one entry of the history of an order.
type StatusChange struct {
	From      *Status // nil for the creation of the order
	To        Status
	Reason    *string
	ChangedBy int64
	ChangedAt time.Time
}

// NewOrder holds the data needed to create an order. The business ID and the
// total are computed when it is stored.
type NewOrder struct {
	UserID     int64
	BasketID   *string // BSK- id of the paid cart, if any
	PaymentRef *string // payment at the payment provider, if any
	Status     Status  // initial status: payé for a paid cart, en attente (by default) for an administrator
	ChangedBy  int64   // user recorded in the first history row
	Items      []NewOrderItem
}

// NewOrderItem is one line of a NewOrder.
type NewOrderItem struct {
	ProductID    int64
	NameSnapshot string
	UnitHTCents  int64
	UnitTTCCents int64
	Qty          int
}

// TotalTTC returns the TTC total of the order.
func (n NewOrder) TotalTTC() int64 {
	var total int64
	for _, it := range n.Items {
		total += it.UnitTTCCents * int64(it.Qty)
	}
	return total
}

// Validate checks that the order can be created: it needs at least one line,
// every quantity positive, and a valid initial status that is not final.
func (n NewOrder) Validate() error {
	switch {
	case len(n.Items) == 0:
		return fmt.Errorf("%w: an order needs at least one item", ErrInvalidInput)
	case !n.Status.Valid():
		return fmt.Errorf("%w: unknown status %q", ErrInvalidInput, n.Status)
	case n.Status.IsTerminal():
		return fmt.Errorf("%w: an order cannot start in the final status %q", ErrInvalidInput, n.Status)
	}
	for _, it := range n.Items {
		if it.Qty <= 0 {
			return fmt.Errorf("%w: quantities must be positive", ErrInvalidInput)
		}
	}
	return nil
}
