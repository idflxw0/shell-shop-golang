// Package client contains the bubbletea models for the client app.
package client

import (
	"charm.land/bubbles/v2/spinner"
	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"

	"github.com/idflxw0/shell-shop-golang/internal/apiclient"
	"github.com/idflxw0/shell-shop-golang/internal/tui/ui"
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
	screenWelcome
	screenAccount
)

// Model is the root model of the client app.
type Model struct {
	api           *apiclient.Client
	screen        screen
	form          *huh.Form
	spinner       spinner.Model
	loading       bool
	err           string
	role          string
	cursor        int
	products      productsState
	cart          cartState
	payment       paymentState
	orders        ordersState
	account       accountState
	notice        string
	welcomeCursor int
}

// New builds the root model around an API client.
func New(api *apiclient.Client) Model {
	return Model{api: api, screen: screenWelcome, form: newLoginForm(), spinner: spinner.New(), products: newProductsState()}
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
		case screenWelcome:
			return m.updateWelcome(msg)
		case screenLogin:
			if msg.String() == "esc" && !m.loading {
				return m.openWelcome()
			}
		case screenAccount:
			if handled, model, cmd := m.accountKey(msg); handled {
				return model, cmd
			}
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
		if !m.loading && !m.products.loading && !m.cart.loading && !m.payment.loading && !m.orders.loading && !m.account.loading {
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
	case accountDoneMsg:
		return m.handleAccountDone(msg)
	case resendDoneMsg:
		return m.handleResendDone(msg)
	}

	switch {
	case m.screen == screenLogin && !m.loading:
		return m.updateLogin(msg)
	case m.screen == screenAccount && !m.account.loading:
		return m.updateAccount(msg)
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
		m.err = ui.ErrorText(msg.err)
		m.form = newLoginForm()
		return m, m.form.Init()
	}
	m.screen, m.role, m.err, m.notice = screenHome, msg.res.Role, "", ""
	return m, nil
}

func (m Model) View() tea.View {
	var body string
	switch m.screen {
	case screenWelcome:
		body = m.welcomeView()
	case screenAccount:
		body = m.accountView()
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
	v := tea.NewView(ui.TitleStyle.Render("Shell Shop") + "\n\n" + body + "\n")
	v.AltScreen = true
	return v
}

func (m Model) loginView() string {
	if m.loading {
		return m.spinner.View() + " Logging in..."
	}
	out := ""
	if m.notice != "" {
		out += ui.SuccessStyle.Render(m.notice) + "\n\n"
	}
	out += m.form.View()
	if m.err != "" {
		out += "\n" + ui.ErrorStyle.Render(m.err)
	}
	return out + "\n\n" + ui.HelpStyle.Render("enter: next  up: previous field  esc: back  ctrl+c: quit")
}
