package admin

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"

	"github.com/idflxw0/shell-shop-golang/internal/apiclient"
	"github.com/idflxw0/shell-shop-golang/internal/domain"
	"github.com/idflxw0/shell-shop-golang/internal/tui/ui"
)

const visibleOrders = 10

// ordersState is the state of the orders screen: the list, its filter, the detail of one order,
// and the form that changes its status.
type ordersState struct {
	items   []apiclient.OrderSummary
	cursor  int
	loading bool
	filter  *int64 // only the orders of this user; nil for everybody
	input   textinput.Model
	typing  bool // the filter box has the keyboard
	detail  *apiclient.Order
	form    *huh.Form // not nil while the status is being changed
}

func newOrdersState() ordersState {
	in := textinput.New()
	in.Prompt = "User id: "
	in.Placeholder = "empty = everybody"
	in.CharLimit = 12
	return ordersState{input: in}
}

type ordersLoadedMsg struct {
	items []apiclient.OrderSummary
	err   error
}

type orderLoadedMsg struct {
	order apiclient.Order
	err   error
}

type statusChangedMsg struct {
	order apiclient.Order
	err   error
}

func loadOrdersCmd(api *apiclient.Client, userID *int64) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), requestTimeout)
		defer cancel()
		items, err := api.AdminListOrders(ctx, userID)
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

func changeStatusCmd(api *apiclient.Client, businessID, status, reason string) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), requestTimeout)
		defer cancel()
		order, err := api.AdminChangeOrderStatus(ctx, businessID, status, reason)
		return statusChangedMsg{order: order, err: err}
	}
}

// newStatusForm offers only the statuses the order can move to from its current one;
// a reason is asked for when cancelling. The server checks the change again.
func newStatusForm(current string) *huh.Form {
	var chosen string
	var options []huh.Option[string]
	for _, s := range domain.AllowedTransitions(domain.Status(current)) {
		options = append(options, huh.NewOption(string(s), string(s)))
	}
	return huh.NewForm(
		huh.NewGroup(
			huh.NewSelect[string]().Key("status").Title("Move the order to").Options(options...).Value(&chosen),
		),
		huh.NewGroup(
			huh.NewInput().Key("reason").Title("Reason for the cancellation").Validate(ui.Required("reason")),
		).WithHideFunc(func() bool { return chosen != apiclient.StatusCancelled }),
	).WithShowHelp(false).WithKeyMap(ui.FormKeyMap())
}

// openOrders shows the orders screen and loads every order.
func (m Model) openOrders() (tea.Model, tea.Cmd) {
	m.screen, m.err, m.notice = screenOrders, "", ""
	m.orders = newOrdersState()
	m.orders.loading = true
	return m, tea.Batch(m.spinner.Tick, loadOrdersCmd(m.api, nil))
}

// updateOrders handles the keys of the orders screen.
func (m Model) updateOrders(key tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	o := &m.orders
	switch {
	case o.form != nil:
		return m.updateStatusForm(key)
	case o.typing:
		return m.updateFilterInput(key)
	case o.loading:
		if key.String() == "esc" && o.detail == nil {
			m.screen = screenMenu
		}
		return m, nil
	case o.detail != nil:
		return m.updateOrderDetail(key)
	}

	m.notice = ""
	switch key.String() {
	case "esc":
		m.screen, m.err = screenMenu, ""
	case "up", "k":
		if o.cursor > 0 {
			o.cursor--
		}
	case "down", "j":
		if o.cursor < len(o.items)-1 {
			o.cursor++
		}
	case "f", "/":
		o.typing = true
		return m, o.input.Focus()
	case "enter":
		if len(o.items) > 0 {
			o.loading, m.err = true, ""
			return m, tea.Batch(m.spinner.Tick, loadOrderCmd(m.api, o.items[o.cursor].BusinessID))
		}
	}
	return m, nil
}

// updateFilterInput handles the keys while the user filter is being typed.
func (m Model) updateFilterInput(key tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	o := &m.orders
	switch key.String() {
	case "esc":
		o.typing = false
		o.input.Blur()
		return m, nil
	case "enter":
		text := strings.TrimSpace(o.input.Value())
		var userID *int64
		if text != "" {
			id, err := strconv.ParseInt(text, 10, 64)
			if err != nil || id < 1 {
				m.err = "the user id must be a positive number"
				return m, nil
			}
			userID = &id
		}
		o.typing, o.loading, o.filter, m.err = false, true, userID, ""
		o.input.Blur()
		return m, tea.Batch(m.spinner.Tick, loadOrdersCmd(m.api, userID))
	}
	var cmd tea.Cmd
	o.input, cmd = o.input.Update(key)
	return m, cmd
}

// updateOrderDetail handles the keys of one order.
func (m Model) updateOrderDetail(key tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	o := &m.orders
	switch key.String() {
	case "esc":
		o.detail, m.err, m.notice = nil, "", ""
	case "s":
		if domain.Status(o.detail.Status).IsTerminal() {
			m.err, m.notice = "this order is "+o.detail.Status+": its status can no longer change", ""
			return m, nil
		}
		o.form, m.err, m.notice = newStatusForm(o.detail.Status), "", ""
		return m, o.form.Init()
	}
	return m, nil
}

// updateStatusForm passes a message to the status form and, once it is submitted, calls the API.
func (m Model) updateStatusForm(msg tea.Msg) (tea.Model, tea.Cmd) {
	o := &m.orders
	if k, ok := msg.(tea.KeyPressMsg); ok && k.String() == "esc" {
		o.form, m.err = nil, ""
		return m, nil
	}
	form, cmd := o.form.Update(msg)
	if f, ok := form.(*huh.Form); ok {
		o.form = f
	}
	if o.form.State != huh.StateCompleted {
		return m, cmd
	}
	status, reason := o.form.GetString("status"), o.form.GetString("reason")
	o.form, o.loading, m.err = nil, true, ""
	return m, tea.Batch(cmd, m.spinner.Tick, changeStatusCmd(m.api, o.detail.BusinessID, status, reason))
}

func (m Model) handleOrdersLoaded(msg ordersLoadedMsg) (tea.Model, tea.Cmd) {
	m.orders.loading = false
	if msg.err != nil {
		m.err = ui.ErrorText(msg.err)
		return m, nil
	}
	m.orders.items, m.orders.cursor = msg.items, 0
	return m, nil
}

func (m Model) handleOrderLoaded(msg orderLoadedMsg) (tea.Model, tea.Cmd) {
	m.orders.loading = false
	if msg.err != nil {
		m.err = ui.ErrorText(msg.err)
		return m, nil
	}
	m.orders.detail = &msg.order
	return m, nil
}

// handleStatusChanged shows the updated order and updates its line in the list.
func (m Model) handleStatusChanged(msg statusChangedMsg) (tea.Model, tea.Cmd) {
	o := &m.orders
	o.loading = false
	if msg.err != nil {
		m.err = ui.ErrorText(msg.err)
		return m, nil
	}
	previous := o.detail.Status
	o.detail = &msg.order
	for i := range o.items {
		if o.items[i].BusinessID == msg.order.BusinessID {
			o.items[i].Status = msg.order.Status
		}
	}
	m.notice = fmt.Sprintf("%s: %s -> %s", msg.order.BusinessID, previous, msg.order.Status)
	return m, nil
}

func (m Model) ordersView() string {
	o := m.orders
	var b strings.Builder

	switch {
	case o.form != nil:
		b.WriteString(ui.TitleStyle.Render("Change the status of "+o.detail.BusinessID) + "  (now: " + o.detail.Status + ")\n\n")
		b.WriteString(o.form.View())
		return b.String() + "\n" + ui.HelpStyle.Render("enter: next  esc: cancel")
	case o.detail != nil:
		b.WriteString(ui.RenderOrder(*o.detail))
		b.WriteString(ui.HelpStyle.Render(fmt.Sprintf("Customer id %d", o.detail.UserID)) + "\n")
		if o.loading {
			b.WriteString("\n" + m.spinner.View() + " Saving...\n")
		}
		m.writeBanners(&b)
		return b.String() + "\n" + ui.HelpStyle.Render("s: change the status  esc: back to the list")
	}

	b.WriteString(ui.TitleStyle.Render("Orders"))
	if o.filter != nil {
		b.WriteString("  " + ui.HelpStyle.Render(fmt.Sprintf("(user %d)", *o.filter)))
	}
	b.WriteString("\n\n")
	if o.typing {
		b.WriteString(o.input.View() + "\n\n")
	}
	switch {
	case o.loading && len(o.items) == 0:
		b.WriteString(m.spinner.View() + " Loading...\n")
	case len(o.items) == 0:
		b.WriteString("No orders.\n")
	default:
		start, end := ui.Window(o.cursor, len(o.items), visibleOrders)
		for i := start; i < end; i++ {
			it := o.items[i]
			line := fmt.Sprintf("%-12s user %-5d %-22s %12s  %s",
				it.BusinessID, it.UserID, it.Status, ui.Euros(it.TotalTTCCents), it.CreatedAt.Local().Format(ui.TimeLayout))
			if i == o.cursor && !o.typing {
				b.WriteString(ui.SelectedStyle.Render("> "+line) + "\n")
			} else {
				b.WriteString("  " + line + "\n")
			}
		}
		if o.loading {
			b.WriteString("\n" + m.spinner.View() + " Loading...\n")
		}
	}
	m.writeBanners(&b)
	help := "up/down: move  enter: details  f: filter by user  esc: back"
	if o.typing {
		help = "enter: apply (empty = everybody)  esc: cancel"
	}
	return b.String() + "\n" + ui.HelpStyle.Render(help)
}

// writeBanners adds the error and the success message, when there are some.
func (m Model) writeBanners(b *strings.Builder) {
	if m.notice != "" {
		b.WriteString("\n" + ui.SuccessStyle.Render(m.notice) + "\n")
	}
	if m.err != "" {
		b.WriteString("\n" + ui.ErrorStyle.Render(m.err) + "\n")
	}
}
