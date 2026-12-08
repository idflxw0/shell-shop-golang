package ui

import (
	"fmt"
	"strings"

	"github.com/idflxw0/shell-shop-golang/internal/apiclient"
)

// TimeLayout is how dates are shown.
const TimeLayout = "2006-01-02 15:04"

// RenderOrder draws an order with its lines and its history. The receipt, the customer's order
// details and the admin's order details share it.
func RenderOrder(o apiclient.Order) string {
	var b strings.Builder
	b.WriteString(TitleStyle.Render("Order "+o.BusinessID) + "  " + o.Status + "\n")
	b.WriteString(HelpStyle.Render("Placed " + o.CreatedAt.Local().Format(TimeLayout)))
	if o.BasketID != nil {
		b.WriteString(HelpStyle.Render("  from basket " + *o.BasketID))
	}
	b.WriteString("\n\n")

	for _, it := range o.Items {
		b.WriteString(fmt.Sprintf("  %-28s %3d x %10s %12s\n",
			Truncate(it.NameSnapshot, 28), it.Qty, Euros(it.UnitTTCCents), Euros(it.UnitTTCCents*int64(it.Qty))))
	}
	b.WriteString("\n" + TitleStyle.Render("Total: "+Euros(o.TotalTTCCents)) + "\n")
	if o.PaymentRef != nil {
		b.WriteString(HelpStyle.Render("Payment "+*o.PaymentRef) + "\n")
	}

	if o.CancelReason != nil {
		b.WriteString("\nCancelled: " + *o.CancelReason + "\n")
	}
	if len(o.History) > 0 {
		b.WriteString("\n" + HelpStyle.Render("History") + "\n")
		for _, h := range o.History {
			from := ""
			if h.From != nil {
				from = *h.From + " -> "
			}
			line := fmt.Sprintf("  %s  %s%s", h.ChangedAt.Local().Format(TimeLayout), from, h.To)
			if h.Reason != nil {
				line += " (" + *h.Reason + ")"
			}
			b.WriteString(line + "\n")
		}
	}
	return b.String()
}
