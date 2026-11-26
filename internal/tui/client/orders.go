package client

import (
	"context"
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/idflxw0/shell-shop-golang/internal/apiclient"
)

const visibleOrders = 10

// ordersState is the state of the orders screen: the list, and the detail of one order.
type ordersState struct {
	items   []apiclient.OrderSummary
	cursor  int
	loading bool
	detail  *apiclient.Order
}

// ordersLoadedMsg is the answer of the list command.
type ordersLoadedMsg struct {
	items []apiclient.OrderSummary
	err   error
}

// orderLoadedMsg is the answer of the detail command.
type orderLoadedMsg struct {
	order apiclient.Order
	err   error
}

func loadOrdersCmd(api *apiclient.Client) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), requestTimeout)
		defer cancel()
		items, err := api.ListOrders(ctx)
		return ordersLoadedMsg{items: items, err: err}
	}
}

func loadOrderCmd(api *apiclient.Client, businessID string) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), requestTimeout)
		defer cancel()
		order, err := api.GetOrder(ctx, businessID)
		return orderLoadedMsg{order: order, err: err}
	}
}

// openOrders shows the orders screen and loads the list.
func (m Model) openOrders() (tea.Model, tea.Cmd) {
	m.screen, m.err = screenOrders, ""
	m.orders = ordersState{loading: true}
	return m, tea.Batch(m.spinner.Tick, loadOrdersCmd(m.api))
}

// updateOrders handles the keys of the orders screen.
func (m Model) updateOrders(key tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	o := &m.orders
	if key.String() == "esc" {
		m.err = ""
		if o.detail != nil {
			o.detail = nil
		} else {
			m.screen = screenHome
		}
		return m, nil
	}
	if o.loading || o.detail != nil {
		return m, nil
	}

	switch key.String() {
	case "up", "k":
		if o.cursor > 0 {
			o.cursor--
		}
	case "down", "j":
		if o.cursor < len(o.items)-1 {
			o.cursor++
		}
	case "enter":
		if len(o.items) > 0 {
			o.loading, m.err = true, ""
			return m, tea.Batch(m.spinner.Tick, loadOrderCmd(m.api, o.items[o.cursor].BusinessID))
		}
	}
	return m, nil
}

func (m Model) handleOrdersLoaded(msg ordersLoadedMsg) (tea.Model, tea.Cmd) {
	m.orders.loading = false
	if msg.err != nil {
		m.err = errorText(msg.err)
		return m, nil
	}
	m.orders.items, m.orders.cursor = msg.items, 0
	return m, nil
}

func (m Model) handleOrderLoaded(msg orderLoadedMsg) (tea.Model, tea.Cmd) {
	m.orders.loading = false
	if msg.err != nil {
		m.err = errorText(msg.err)
		return m, nil
	}
	m.orders.detail = &msg.order
	return m, nil
}

func (m Model) ordersView() string {
	o := m.orders
	var b strings.Builder

	if o.detail != nil {
		return renderOrder(*o.detail) + "\n" + helpStyle.Render("esc: back to the list")
	}

	b.WriteString(titleStyle.Render("Orders") + "\n\n")
	switch {
	case o.loading && len(o.items) == 0:
		b.WriteString(m.spinner.View() + " Loading...\n")
	case len(o.items) == 0:
		b.WriteString("You have no orders yet.\n")
	default:
		start, end := window(o.cursor, len(o.items), visibleOrders)
		for i := start; i < end; i++ {
			it := o.items[i]
			line := fmt.Sprintf("%-12s %-22s %12s  %s", it.BusinessID, it.Status, euros(it.TotalTTCCents), it.CreatedAt.Local().Format(timeLayout))
			if i == o.cursor {
				b.WriteString(selectedStyle.Render("> "+line) + "\n")
			} else {
				b.WriteString("  " + line + "\n")
			}
		}
		if o.loading {
			b.WriteString("\n" + m.spinner.View() + " Loading...\n")
		}
	}
	if m.err != "" {
		b.WriteString("\n" + errorStyle.Render(m.err) + "\n")
	}
	return b.String() + "\n" + helpStyle.Render("up/down: move  enter: details  esc: back")
}
