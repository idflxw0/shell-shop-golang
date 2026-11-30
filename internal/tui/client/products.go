package client

import (
	"context"
	"fmt"
	"strings"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"

	"github.com/idflxw0/shell-shop-golang/internal/apiclient"
	"github.com/idflxw0/shell-shop-golang/internal/tui/ui"
)

const visibleProducts = 10

// productsState is the state of the products screen.
type productsState struct {
	input   textinput.Model
	items   []apiclient.Product
	cursor  int
	typing  bool // the search box has the keyboard; otherwise the list has it
	loading bool
	notice  string
}

func newProductsState() productsState {
	in := textinput.New()
	in.Prompt = "Search: "
	in.Placeholder = "name, category, description or a price in cents"
	in.CharLimit = 60
	return productsState{input: in}
}

// productsLoadedMsg is the answer of the search command.
type productsLoadedMsg struct {
	items []apiclient.Product
	err   error
}

// cartAddedMsg is the answer of the add-to-cart command.
type cartAddedMsg struct {
	product apiclient.Product
	cart    apiclient.Cart
	err     error
}

func searchProductsCmd(api *apiclient.Client, q string) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), requestTimeout)
		defer cancel()
		items, err := api.SearchProducts(ctx, apiclient.ProductSearch{Q: q})
		return productsLoadedMsg{items: items, err: err}
	}
}

func addToCartCmd(api *apiclient.Client, p apiclient.Product) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), requestTimeout)
		defer cancel()
		cart, err := api.AddCartItem(ctx, p.ID, 1)
		return cartAddedMsg{product: p, cart: cart, err: err}
	}
}

// openProducts shows the products screen and loads the whole catalog.
func (m Model) openProducts() (tea.Model, tea.Cmd) {
	m.screen, m.err = screenProducts, ""
	m.products = newProductsState()
	m.products.loading = true
	return m, tea.Batch(m.spinner.Tick, searchProductsCmd(m.api, ""))
}

// updateProducts handles the keys of the products screen.
func (m Model) updateProducts(key tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	p := &m.products
	if p.typing {
		switch key.String() {
		case "esc":
			p.typing = false
			p.input.Blur()
			return m, nil
		case "enter":
			p.typing, p.loading, m.err = false, true, ""
			p.input.Blur()
			return m, tea.Batch(m.spinner.Tick, searchProductsCmd(m.api, p.input.Value()))
		}
		var cmd tea.Cmd
		p.input, cmd = p.input.Update(key)
		return m, cmd
	}

	p.notice = ""
	switch key.String() {
	case "esc":
		m.screen, m.err = screenHome, ""
	case "up", "k":
		if p.cursor > 0 {
			p.cursor--
		}
	case "down", "j":
		if p.cursor < len(p.items)-1 {
			p.cursor++
		}
	case "/", "tab":
		p.typing = true
		return m, p.input.Focus()
	case "a":
		if len(p.items) > 0 {
			m.err = ""
			return m, addToCartCmd(m.api, p.items[p.cursor])
		}
	}
	return m, nil
}

func (m Model) handleProductsLoaded(msg productsLoadedMsg) (tea.Model, tea.Cmd) {
	m.products.loading = false
	if msg.err != nil {
		m.err = ui.ErrorText(msg.err)
		return m, nil
	}
	m.products.items, m.products.cursor = msg.items, 0
	return m, nil
}

func (m Model) handleCartAdded(msg cartAddedMsg) (tea.Model, tea.Cmd) {
	if msg.err != nil {
		m.err = ui.ErrorText(msg.err)
		return m, nil
	}
	count := 0
	for _, it := range msg.cart.Items {
		count += it.Qty
	}
	m.products.notice = fmt.Sprintf("Added %s. Cart: %d item(s), %s.", msg.product.Name, count, ui.Euros(msg.cart.TotalTTCCents))
	return m, nil
}

func (m Model) productsView() string {
	p := m.products
	var b strings.Builder
	b.WriteString(ui.TitleStyle.Render("Products") + "\n\n")
	b.WriteString(p.input.View() + "\n\n")

	switch {
	case p.loading:
		b.WriteString(m.spinner.View() + " Loading...\n")
	case len(p.items) == 0:
		b.WriteString("No product found.\n")
	default:
		b.WriteString(ui.Header(fmt.Sprintf("%-28s %-12s %10s", "Name", "Category", "Price TTC")))
		start, end := ui.Window(p.cursor, len(p.items), visibleProducts)
		for i := start; i < end; i++ {
			it := p.items[i]
			line := fmt.Sprintf("%-28s %-12s %10s", ui.Truncate(it.Name, 28), ui.Truncate(it.Category, 12), ui.Euros(it.PriceTTCCents))
			if i == p.cursor && !p.typing {
				b.WriteString(ui.SelectedStyle.Render("> "+line) + "\n")
			} else {
				b.WriteString("  " + line + "\n")
			}
		}
		sel := p.items[p.cursor]
		b.WriteString("\n" + ui.HelpStyle.Render(sel.BusinessID+"  "+sel.Description) + "\n")
	}

	if p.notice != "" {
		b.WriteString("\n" + p.notice + "\n")
	}
	if m.err != "" {
		b.WriteString("\n" + ui.ErrorStyle.Render(m.err) + "\n")
	}
	hint := "/: search  up/down: move  a: add to cart  esc: back"
	if p.typing {
		hint = "enter: search  esc: cancel"
	}
	return b.String() + "\n" + ui.HelpStyle.Render(hint)
}
