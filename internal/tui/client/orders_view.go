package client

import (
	"fmt"
	"strings"

	"github.com/idflxw0/shell-shop-golang/internal/apiclient"
	"github.com/idflxw0/shell-shop-golang/internal/tui/ui"
)

const timeLayout = "2006-01-02 15:04"

// renderOrder draws an order with its lines and its history. The receipt and the order
// details share it.
func renderOrder(o apiclient.Order) string {
	var b strings.Builder
	b.WriteString(ui.TitleStyle.Render("Order "+o.BusinessID) + "  " + o.Status + "\n")
	b.WriteString(ui.HelpStyle.Render("Placed " + o.CreatedAt.Local().Format(timeLayout)))
	if o.BasketID != nil {
		b.WriteString(ui.HelpStyle.Render("  from basket " + *o.BasketID))
	}
	b.WriteString("\n\n")

	for _, it := range o.Items {
		b.WriteString(fmt.Sprintf("  %-28s %3d x %10s %12s\n",
			ui.Truncate(it.NameSnapshot, 28), it.Qty, ui.Euros(it.UnitTTCCents), ui.Euros(it.UnitTTCCents*int64(it.Qty))))
	}
	b.WriteString("\n" + ui.TitleStyle.Render("Total: "+ui.Euros(o.TotalTTCCents)) + "\n")

	if o.CancelReason != nil {
		b.WriteString("\nCancelled: " + *o.CancelReason + "\n")
	}
	if len(o.History) > 0 {
		b.WriteString("\n" + ui.HelpStyle.Render("History") + "\n")
		for _, h := range o.History {
			from := ""
			if h.From != nil {
				from = *h.From + " -> "
			}
			line := fmt.Sprintf("  %s  %s%s", h.ChangedAt.Local().Format(timeLayout), from, h.To)
			if h.Reason != nil {
				line += " (" + *h.Reason + ")"
			}
			b.WriteString(line + "\n")
		}
	}
	return b.String()
}
