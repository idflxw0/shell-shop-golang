package domain

import "testing"

func TestCartTotalTTC(t *testing.T) {
	cart := Cart{Items: []CartItem{
		{UnitTTCCents: 1200, Qty: 2}, // 24.00
		{UnitTTCCents: 999, Qty: 1},  //  9.99
		{UnitTTCCents: 5, Qty: 10},   //  0.50
	}}

	if got, want := cart.TotalTTC(), int64(3449); got != want {
		t.Errorf("TotalTTC: got %d, want %d", got, want)
	}
	if got := (Cart{}).TotalTTC(); got != 0 {
		t.Errorf("an empty cart must total 0, got %d", got)
	}
	if got := cart.Items[0].LineTTC(); got != 2400 {
		t.Errorf("LineTTC: got %d, want 2400", got)
	}
}
