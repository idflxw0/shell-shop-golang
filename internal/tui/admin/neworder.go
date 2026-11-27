package admin

import (
	"context"
	"fmt"
	"strings"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"

	"github.com/idflxw0/shell-shop-golang/internal/apiclient"
	"github.com/idflxw0/shell-shop-golang/internal/domain"
	"github.com/idflxw0/shell-shop-golang/internal/tui/ui"
)

const (
	visibleRows = 8
	maxLineQty  = 99
)

type newOrderStep int

const (
	stepCustomer newOrderStep = iota
	stepProducts
	stepConfirm
	stepDone
)

type orderLine struct {
	product apiclient.Product
	qty     int
}

// newOrderState is the state of the "new order" screen, which is a guided flow:
// pick the customer, add products, choose the starting status and confirm.
type newOrderState struct {
	step     newOrderStep
	input    textinput.Model
	typing   bool // the search box has the keyboard; otherwise the list has it
	loading  bool
	users    []apiclient.User
	products []apiclient.Product
	cursor   int
	customer apiclient.User
	lines    []orderLine
	form     *huh.Form // the starting status, on the confirm step
	created  *apiclient.Order
}

func newNewOrderState() newOrderState {
	in := textinput.New()
	in.CharLimit = 60
	n := newOrderState{input: in}
	n.setSearch("Search a customer: ", "email, username or name")
	return n
}

func (n *newOrderState) setSearch(prompt, placeholder string) {
	n.input.Prompt, n.input.Placeholder = prompt, placeholder
	n.input.SetValue("")
	n.input.Blur()
	n.typing, n.cursor = false, 0
}

type usersLoadedMsg struct {
	items []apiclient.User
	err   error
}

type productsLoadedMsg struct {
	items []apiclient.Product
	err   error
}

type orderCreatedMsg struct {
	order apiclient.Order
	err   error
}

func loadUsersCmd(api *apiclient.Client, q string) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), requestTimeout)
		defer cancel()
		items, err := api.AdminListUsers(ctx, q)
		return usersLoadedMsg{items: items, err: err}
	}
}

func loadProductsCmd(api *apiclient.Client, q string) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), requestTimeout)
		defer cancel()
		items, err := api.SearchProducts(ctx, apiclient.ProductSearch{Q: q})
		return productsLoadedMsg{items: items, err: err}
	}
}

func createOrderCmd(api *apiclient.Client, userID int64, status string, lines []orderLine) tea.Cmd {
	items := make([]apiclient.AdminOrderItem, len(lines))
	for i, l := range lines {
		items[i] = apiclient.AdminOrderItem{ProductID: l.product.ID, Qty: l.qty}
	}
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), requestTimeout)
		defer cancel()
		order, err := api.AdminCreateOrder(ctx, apiclient.AdminOrder{UserID: userID, Status: status, Items: items})
		return orderCreatedMsg{order: order, err: err}
	}
}

// newStartStatusForm offers the statuses an order can start in: every one that is not final.
func newStartStatusForm() *huh.Form {
	chosen := string(domain.StatusPending)
	var options []huh.Option[string]
	for _, s := range domain.Statuses() {
		if !s.IsTerminal() {
			options = append(options, huh.NewOption(string(s), string(s)))
		}
	}
	return huh.NewForm(huh.NewGroup(
		huh.NewSelect[string]().Key("status").Title("Starting status").Options(options...).Value(&chosen),
	)).WithShowHelp(false).WithKeyMap(ui.FormKeyMap())
}

func (n newOrderState) total() int64 {
	var sum int64
	for _, l := range n.lines {
		sum += l.product.PriceTTCCents * int64(l.qty)
	}
	return sum
}

// openNewOrder shows the first step and loads the customers.
func (m Model) openNewOrder() (tea.Model, tea.Cmd) {
	m.screen, m.err, m.notice = screenNewOrder, "", ""
	m.newOrder = newNewOrderState()
	m.newOrder.loading = true
	return m, tea.Batch(m.spinner.Tick, loadUsersCmd(m.api, ""))
}

// updateNewOrder handles the keys of the new order screen.
func (m Model) updateNewOrder(key tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	n := &m.newOrder
	if n.loading {
		return m, nil
	}
	switch n.step {
	case stepConfirm:
		return m.updateConfirmForm(key)
	case stepDone:
		if k := key.String(); k == "enter" || k == "esc" {
			m.screen, m.err, m.notice = screenMenu, "", ""
		}
		return m, nil
	}
	if n.typing {
		return m.updateNewOrderSearch(key)
	}

	m.err = ""
	rows := len(n.users)
	if n.step == stepProducts {
		rows = len(n.products)
	}
	switch key.String() {
	case "esc":
		if n.step == stepProducts {
			n.step = stepCustomer
			n.setSearch("Search a customer: ", "email, username or name")
			return m, nil
		}
		m.screen = screenMenu
	case "up", "k":
		if n.cursor > 0 {
			n.cursor--
		}
	case "down", "j":
		if n.cursor < rows-1 {
			n.cursor++
		}
	case "/", "tab":
		n.typing = true
		return m, n.input.Focus()
	case "enter", "a":
		return m.pickRow(key.String())
	case "-":
		if n.step == stepProducts && len(n.products) > 0 {
			n.removeOne(n.products[n.cursor].ID)
		}
	case "c":
		if n.step != stepProducts {
			return m, nil
		}
		if len(n.lines) == 0 {
			m.err = "add at least one product first"
			return m, nil
		}
		n.step, n.form = stepConfirm, newStartStatusForm()
		return m, n.form.Init()
	}
	return m, nil
}

// pickRow selects the customer, or adds one unit of the product under the cursor.
func (m Model) pickRow(key string) (tea.Model, tea.Cmd) {
	n := &m.newOrder
	switch n.step {
	case stepCustomer:
		if key == "enter" && len(n.users) > 0 {
			n.customer = n.users[n.cursor]
			n.step, n.loading = stepProducts, true
			n.setSearch("Search a product: ", "name, category, description or a price in cents")
			return m, tea.Batch(m.spinner.Tick, loadProductsCmd(m.api, ""))
		}
	case stepProducts:
		if len(n.products) == 0 {
			return m, nil
		}
		if err := n.addOne(n.products[n.cursor]); err != "" {
			m.err = err
		}
	}
	return m, nil
}

func (n *newOrderState) addOne(p apiclient.Product) string {
	for i := range n.lines {
		if n.lines[i].product.ID == p.ID {
			if n.lines[i].qty >= maxLineQty {
				return fmt.Sprintf("at most %d of the same product", maxLineQty)
			}
			n.lines[i].qty++
			return ""
		}
	}
	n.lines = append(n.lines, orderLine{product: p, qty: 1})
	return ""
}

func (n *newOrderState) removeOne(productID int64) {
	for i := range n.lines {
		if n.lines[i].product.ID != productID {
			continue
		}
		if n.lines[i].qty--; n.lines[i].qty == 0 {
			n.lines = append(n.lines[:i], n.lines[i+1:]...)
		}
		return
	}
}

// updateNewOrderSearch handles the keys while the search box has the keyboard.
func (m Model) updateNewOrderSearch(key tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	n := &m.newOrder
	switch key.String() {
	case "esc":
		n.typing = false
		n.input.Blur()
		return m, nil
	case "enter":
		q := n.input.Value()
		n.typing, n.loading, m.err = false, true, ""
		n.input.Blur()
		if n.step == stepCustomer {
			return m, tea.Batch(m.spinner.Tick, loadUsersCmd(m.api, q))
		}
		return m, tea.Batch(m.spinner.Tick, loadProductsCmd(m.api, q))
	}
	var cmd tea.Cmd
	n.input, cmd = n.input.Update(key)
	return m, cmd
}

// updateConfirmForm passes a message to the status form and, once it is submitted, creates the order.
func (m Model) updateConfirmForm(msg tea.Msg) (tea.Model, tea.Cmd) {
	n := &m.newOrder
	if k, ok := msg.(tea.KeyPressMsg); ok && k.String() == "esc" {
		n.step, n.form, m.err = stepProducts, nil, ""
		return m, nil
	}
	form, cmd := n.form.Update(msg)
	if f, ok := form.(*huh.Form); ok {
		n.form = f
	}
	if n.form.State != huh.StateCompleted {
		return m, cmd
	}
	status := n.form.GetString("status")
	n.form, n.loading, m.err = nil, true, ""
	return m, tea.Batch(cmd, m.spinner.Tick, createOrderCmd(m.api, n.customer.ID, status, n.lines))
}

func (m Model) handleUsersLoaded(msg usersLoadedMsg) (tea.Model, tea.Cmd) {
	m.newOrder.loading = false
	if msg.err != nil {
		m.err = ui.ErrorText(msg.err)
		return m, nil
	}
	m.newOrder.users, m.newOrder.cursor = msg.items, 0
	return m, nil
}

func (m Model) handleNewOrderProductsLoaded(msg productsLoadedMsg) (tea.Model, tea.Cmd) {
	m.newOrder.loading = false
	if msg.err != nil {
		m.err = ui.ErrorText(msg.err)
		return m, nil
	}
	m.newOrder.products, m.newOrder.cursor = msg.items, 0
	return m, nil
}

// handleOrderCreated shows the new order, or the error with a fresh status form.
func (m Model) handleOrderCreated(msg orderCreatedMsg) (tea.Model, tea.Cmd) {
	n := &m.newOrder
	n.loading = false
	if msg.err != nil {
		m.err = ui.ErrorText(msg.err)
		n.form = newStartStatusForm()
		return m, n.form.Init()
	}
	n.step, n.created = stepDone, &msg.order
	m.err, m.notice = "", "Order created."
	return m, nil
}

func (m Model) newOrderView() string {
	n := m.newOrder
	var b strings.Builder
	steps := [...]string{"1/3 Customer", "2/3 Products", "3/3 Confirm", "Done"}
	b.WriteString(ui.TitleStyle.Render("New order - "+steps[n.step]) + "\n\n")

	hint := ""
	switch n.step {
	case stepCustomer:
		b.WriteString(n.input.View() + "\n\n")
		if n.loading {
			b.WriteString(m.spinner.View() + " Loading...\n")
		} else if len(n.users) == 0 {
			b.WriteString("No user found.\n")
		}
		start, end := ui.Window(n.cursor, len(n.users), visibleRows)
		for i := start; i < end && !n.loading; i++ {
			u := n.users[i]
			line := fmt.Sprintf("%-5d %-16s %-28s %s", u.ID, ui.Truncate(u.Username, 16), ui.Truncate(u.Email, 28), u.Role)
			b.WriteString(row(line, i == n.cursor && !n.typing))
		}
		hint = "/: search  up/down: move  enter: choose  esc: back"
	case stepProducts:
		b.WriteString(ui.HelpStyle.Render(fmt.Sprintf("For %s (%s)", n.customer.Username, n.customer.Email)) + "\n\n")
		b.WriteString(n.input.View() + "\n\n")
		if n.loading {
			b.WriteString(m.spinner.View() + " Loading...\n")
		} else if len(n.products) == 0 {
			b.WriteString("No product found.\n")
		}
		start, end := ui.Window(n.cursor, len(n.products), visibleRows)
		for i := start; i < end && !n.loading; i++ {
			p := n.products[i]
			line := fmt.Sprintf("%-28s %-12s %10s", ui.Truncate(p.Name, 28), ui.Truncate(p.Category, 12), ui.Euros(p.PriceTTCCents))
			b.WriteString(row(line, i == n.cursor && !n.typing))
		}
		b.WriteString("\n" + n.linesView())
		hint = "/: search  enter: add one  -: remove one  c: continue  esc: back"
	case stepConfirm:
		b.WriteString(fmt.Sprintf("Customer: %s (%s)\n\n", n.customer.Username, n.customer.Email))
		b.WriteString(n.linesView() + "\n")
		if n.form != nil {
			b.WriteString(n.form.View() + "\n")
		}
		if n.loading {
			b.WriteString(m.spinner.View() + " Creating the order...\n")
		}
		hint = "enter: create the order  esc: back"
	case stepDone:
		b.WriteString(ui.RenderOrder(*n.created))
		hint = "enter: back to the menu"
	}

	if m.notice != "" {
		b.WriteString("\n" + ui.SuccessStyle.Render(m.notice) + "\n")
	}
	if m.err != "" {
		b.WriteString("\n" + ui.ErrorStyle.Render(m.err) + "\n")
	}
	if n.typing {
		hint = "enter: search  esc: cancel"
	}
	return b.String() + "\n" + ui.HelpStyle.Render(hint)
}

func row(line string, selected bool) string {
	if selected {
		return ui.SelectedStyle.Render("> "+line) + "\n"
	}
	return "  " + line + "\n"
}

// linesView lists the chosen products with the estimated total (the server computes the real one).
func (n newOrderState) linesView() string {
	if len(n.lines) == 0 {
		return ui.HelpStyle.Render("No product added yet.") + "\n"
	}
	var b strings.Builder
	for _, l := range n.lines {
		b.WriteString(fmt.Sprintf("  %-28s %3d x %10s %12s\n",
			ui.Truncate(l.product.Name, 28), l.qty, ui.Euros(l.product.PriceTTCCents), ui.Euros(l.product.PriceTTCCents*int64(l.qty))))
	}
	return b.String() + ui.TitleStyle.Render("Total: "+ui.Euros(n.total())) + "\n"
}
