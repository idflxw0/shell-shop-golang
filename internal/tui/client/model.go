// Package client contains the bubbletea models for the client app.
package client

import (
	"charm.land/bubbles/v2/spinner"
	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"

	"github.com/idflxw0/shell-shop-golang/internal/apiclient"
)

type screen int

const (
	screenLogin screen = iota
	screenHome
	screenProducts
	screenCart
	screenPayment
	screenReceipt
	screenOrders
)

// Model is the root model of the client app.
type Model struct {
	api      *apiclient.Client
	screen   screen
	form     *huh.Form
	spinner  spinner.Model
	loading  bool
	err      string
	role     string
	cursor   int
	products productsState
	cart     cartState
	payment  paymentState
	orders   ordersState
}

// New builds the root model around an API client.
func New(api *apiclient.Client) Model {
	return Model{api: api, form: newLoginForm(), spinner: spinner.New(), products: newProductsState()}
}

func (m Model) Init() tea.Cmd {
	return m.form.Init()
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		if msg.String() == "ctrl+c" {
			return m, tea.Quit
		}
		switch m.screen {
		case screenHome:
			return m.updateHome(msg)
		case screenProducts:
			return m.updateProducts(msg)
		case screenCart:
			return m.updateCart(msg)
		case screenOrders:
			return m.updateOrders(msg)
		case screenPayment:
			if msg.String() == "esc" && !m.payment.loading {
				m.screen, m.err = screenCart, ""
				return m, nil
			}
		case screenReceipt:
			switch msg.String() {
			case "q":
				return m, tea.Quit
			case "enter", "esc":
				m.screen = screenHome
			}
			return m, nil
		}
	case spinner.TickMsg:
		if !m.loading && !m.products.loading && !m.cart.loading && !m.payment.loading && !m.orders.loading {
			return m, nil
		}
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		return m, cmd
	case loginDoneMsg:
		return m.handleLogin(msg)
	case logoutDoneMsg:
		return m.handleLogout()
	case productsLoadedMsg:
		return m.handleProductsLoaded(msg)
	case cartAddedMsg:
		return m.handleCartAdded(msg)
	case cartLoadedMsg:
		return m.handleCartLoaded(msg)
	case payDoneMsg:
		return m.handlePay(msg)
	case ordersLoadedMsg:
		return m.handleOrdersLoaded(msg)
	case orderLoadedMsg:
		return m.handleOrderLoaded(msg)
	}

	switch {
	case m.screen == screenLogin && !m.loading:
		return m.updateLogin(msg)
	case m.screen == screenPayment && !m.payment.loading:
		return m.updatePayment(msg)
	case m.screen == screenProducts && m.products.typing:
		var cmd tea.Cmd
		m.products.input, cmd = m.products.input.Update(msg)
		return m, cmd
	}
	return m, nil
}

// updateLogin passes the message to the form and reacts when it is submitted.
func (m Model) updateLogin(msg tea.Msg) (tea.Model, tea.Cmd) {
	form, cmd := m.form.Update(msg)
	if f, ok := form.(*huh.Form); ok {
		m.form = f
	}

	if m.form.State == huh.StateCompleted {
		m.loading, m.err = true, ""
		email, password := m.form.GetString("email"), m.form.GetString("password")
		return m, tea.Batch(cmd, m.spinner.Tick, loginCmd(m.api, email, password))
	}
	return m, cmd
}

// handleLogin shows the home screen, or the error and a fresh form.
func (m Model) handleLogin(msg loginDoneMsg) (tea.Model, tea.Cmd) {
	m.loading = false
	if msg.err != nil {
		m.err = errorText(msg.err)
		m.form = newLoginForm()
		return m, m.form.Init()
	}
	m.screen, m.role, m.err = screenHome, msg.res.Role, ""
	return m, nil
}

func (m Model) View() tea.View {
	var body string
	switch m.screen {
	case screenLogin:
		body = m.loginView()
	case screenHome:
		body = m.homeView()
	case screenProducts:
		body = m.productsView()
	case screenCart:
		body = m.cartView()
	case screenPayment:
		body = m.paymentView()
	case screenReceipt:
		body = m.receiptView()
	case screenOrders:
		body = m.ordersView()
	}
	v := tea.NewView(titleStyle.Render("Shell Shop") + "\n\n" + body + "\n")
	v.AltScreen = true
	return v
}

func (m Model) loginView() string {
	if m.loading {
		return m.spinner.View() + " Logging in..."
	}
	out := m.form.View()
	if m.err != "" {
		out += "\n" + errorStyle.Render(m.err)
	}
	return out + "\n\n" + helpStyle.Render("enter: next  up: previous field  ctrl+c: quit")
}
