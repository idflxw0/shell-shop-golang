package client

import (
	"context"
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/idflxw0/shell-shop-golang/internal/apiclient"
	"github.com/idflxw0/shell-shop-golang/internal/tui/ui"
)

const maxQty = 99

// cartState is the state of the cart screen.
type cartState struct {
	cart    apiclient.Cart
	cursor  int
	loading bool
	notice  string
}

// cartLoadedMsg is the answer of every cart command: the server returns the updated cart.
type cartLoadedMsg struct {
	cart apiclient.Cart
	err  error
}

func cartCmd(call func(ctx context.Context) (apiclient.Cart, error)) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), requestTimeout)
		defer cancel()
		cart, err := call(ctx)
		return cartLoadedMsg{cart: cart, err: err}
	}
}

func loadCartCmd(api *apiclient.Client) tea.Cmd {
	return cartCmd(api.GetCart)
}

func setQtyCmd(api *apiclient.Client, productID int64, qty int) tea.Cmd {
	return cartCmd(func(ctx context.Context) (apiclient.Cart, error) {
		return api.SetCartItemQty(ctx, productID, qty)
	})
}

func removeItemCmd(api *apiclient.Client, productID int64) tea.Cmd {
	return cartCmd(func(ctx context.Context) (apiclient.Cart, error) {
		return api.RemoveCartItem(ctx, productID)
	})
}

// openCart shows the cart screen and loads the cart.
func (m Model) openCart() (tea.Model, tea.Cmd) {
	m.screen, m.err = screenCart, ""
	m.cart = cartState{loading: true}
	return m, tea.Batch(m.spinner.Tick, loadCartCmd(m.api))
}

// updateCart handles the keys of the cart screen. Keys are ignored while a request is running.
func (m Model) updateCart(key tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	c := &m.cart
	if key.String() == "esc" {
		m.screen, m.err = screenHome, ""
		return m, nil
	}
	if c.loading {
		return m, nil
	}

	c.notice = ""
	items := c.cart.Items
	switch key.String() {
	case "up", "k":
		if c.cursor > 0 {
			c.cursor--
		}
	case "down", "j":
		if c.cursor < len(items)-1 {
			c.cursor++
		}
	case "+", "=":
		if len(items) > 0 && items[c.cursor].Qty < maxQty {
			return m.run(setQtyCmd(m.api, items[c.cursor].ProductID, items[c.cursor].Qty+1))
		}
	case "-":
		if len(items) > 0 && items[c.cursor].Qty > 1 {
			return m.run(setQtyCmd(m.api, items[c.cursor].ProductID, items[c.cursor].Qty-1))
		}
	case "d", "delete":
		if len(items) > 0 {
			return m.run(removeItemCmd(m.api, items[c.cursor].ProductID))
		}
	case "p":
		if len(items) == 0 {
			c.notice = "Add a product before paying."
			return m, nil
		}
		return m.openPayment()
	}
	return m, nil
}

// run starts a cart command with the spinner.
func (m Model) run(cmd tea.Cmd) (tea.Model, tea.Cmd) {
	m.cart.loading, m.err = true, ""
	return m, tea.Batch(m.spinner.Tick, cmd)
}

func (m Model) handleCartLoaded(msg cartLoadedMsg) (tea.Model, tea.Cmd) {
	m.cart.loading = false
	if msg.err != nil {
		m.err = ui.ErrorText(msg.err)
		return m, nil
	}
	m.cart.cart = msg.cart
	if m.cart.cursor >= len(msg.cart.Items) {
		m.cart.cursor = max(len(msg.cart.Items)-1, 0)
	}
	return m, nil
}

func (m Model) cartView() string {
	c := m.cart
	var b strings.Builder
	b.WriteString(ui.TitleStyle.Render("Cart") + "  " + ui.HelpStyle.Render(c.cart.BusinessID) + "\n\n")

	switch {
	case c.loading && len(c.cart.Items) == 0:
		b.WriteString(m.spinner.View() + " Loading...\n")
	case len(c.cart.Items) == 0:
		b.WriteString("Your cart is empty. Add products from the Products screen.\n")
	default:
		for i, it := range c.cart.Items {
			line := fmt.Sprintf("%-28s %3d x %10s %12s", ui.Truncate(it.Name, 28), it.Qty, ui.Euros(it.UnitTTCCents), ui.Euros(it.LineTTCCents))
			if i == c.cursor {
				b.WriteString(ui.SelectedStyle.Render("> "+line) + "\n")
			} else {
				b.WriteString("  " + line + "\n")
			}
		}
		b.WriteString("\n" + ui.TitleStyle.Render("Total: "+ui.Euros(c.cart.TotalTTCCents)) + "\n")
		if c.loading {
			b.WriteString(m.spinner.View() + " Updating...\n")
		}
	}

	if c.notice != "" {
		b.WriteString("\n" + c.notice + "\n")
	}
	if m.err != "" {
		b.WriteString("\n" + ui.ErrorStyle.Render(m.err) + "\n")
	}
	return b.String() + "\n" + ui.HelpStyle.Render("up/down: move  +/-: quantity  d: remove  p: pay  esc: back")
}
