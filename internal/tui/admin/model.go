package admin

import (
	"context"
	"strings"
	"time"

	"charm.land/bubbles/v2/spinner"
	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"

	"github.com/idflxw0/shell-shop-golang/internal/apiclient"
	"github.com/idflxw0/shell-shop-golang/internal/tui/ui"
)

const requestTimeout = 15 * time.Second

type screen int

const (
	screenLogin screen = iota
	screenMenu
	screenOrders
	screenNewOrder
	screenCatalog
	screenUsers
)

var menuItems = []string{"Orders", "New order", "Products", "Users", "Log out"}

// Model is the root model of the admin app.
type Model struct {
	api      *apiclient.Client
	screen   screen
	form     *huh.Form
	spinner  spinner.Model
	loading  bool
	err      string
	notice   string
	cursor   int
	orders   ordersState
	newOrder newOrderState
	catalog  catalogState
	users    usersState
}

// New builds the root model around an API client.
func New(api *apiclient.Client) Model {
	return Model{api: api, form: newLoginForm(), spinner: spinner.New()}
}

func (m Model) Init() tea.Cmd { return m.form.Init() }

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		if msg.String() == "ctrl+c" {
			return m, tea.Quit
		}
		switch m.screen {
		case screenMenu:
			return m.updateMenu(msg)
		case screenOrders:
			return m.updateOrders(msg)
		case screenNewOrder:
			return m.updateNewOrder(msg)
		case screenCatalog:
			return m.updateCatalog(msg)
		case screenUsers:
			return m.updateUsers(msg)
		}
	case spinner.TickMsg:
		if !m.loading && !m.orders.loading && !m.newOrder.loading && !m.catalog.loading && !m.users.loading {
			return m, nil
		}
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		return m, cmd
	case loginDoneMsg:
		return m.handleLogin(msg)
	case logoutDoneMsg:
		return m.handleLogout()
	case ordersLoadedMsg:
		return m.handleOrdersLoaded(msg)
	case orderLoadedMsg:
		return m.handleOrderLoaded(msg)
	case statusChangedMsg:
		return m.handleStatusChanged(msg)
	case usersLoadedMsg:
		return m.handleUsersLoaded(msg)
	case productsLoadedMsg:
		return m.handleNewOrderProductsLoaded(msg)
	case orderCreatedMsg:
		return m.handleOrderCreated(msg)
	case catalogLoadedMsg:
		return m.handleCatalogLoaded(msg)
	case productCreatedMsg:
		return m.handleProductCreated(msg)
	case userListMsg:
		return m.handleUserList(msg)
	case userSavedMsg:
		return m.handleUserSaved(msg)
	case userConfirmedMsg:
		return m.handleUserConfirmed(msg)
	case userDeletedMsg:
		return m.handleUserDeleted(msg)
	}

	switch {
	case m.screen == screenLogin && !m.loading:
		return m.updateLogin(msg)
	case m.screen == screenUsers && m.users.form != nil:
		return m.updateUserForm(msg)
	case m.screen == screenUsers && m.users.typing:
		var cmd tea.Cmd
		m.users.input, cmd = m.users.input.Update(msg)
		return m, cmd
	case m.screen == screenCatalog && m.catalog.form != nil:
		return m.updateProductForm(msg)
	case m.screen == screenCatalog && m.catalog.categoryForm != nil:
		return m.updateCategoryForm(msg)
	case m.screen == screenCatalog && m.catalog.typing:
		var cmd tea.Cmd
		m.catalog.input, cmd = m.catalog.input.Update(msg)
		return m, cmd
	case m.screen == screenOrders && m.orders.form != nil:
		return m.updateStatusForm(msg)
	case m.screen == screenNewOrder && m.newOrder.form != nil:
		return m.updateConfirmForm(msg)
	case m.screen == screenNewOrder && m.newOrder.typing:
		var cmd tea.Cmd
		m.newOrder.input, cmd = m.newOrder.input.Update(msg)
		return m, cmd
	case m.screen == screenOrders && m.orders.typing:
		var cmd tea.Cmd
		m.orders.input, cmd = m.orders.input.Update(msg)
		return m, cmd
	}
	return m, nil
}

func (m Model) View() tea.View {
	var body string
	switch m.screen {
	case screenLogin:
		body = m.loginView()
	case screenMenu:
		body = m.menuView()
	case screenOrders:
		body = m.ordersView()
	case screenNewOrder:
		body = m.newOrderView()
	case screenCatalog:
		body = m.catalogView()
	case screenUsers:
		body = m.usersView()
	}
	v := tea.NewView(ui.TitleStyle.Render("Shell Shop - Administration") + "\n\n" + body + "\n")
	v.AltScreen = true
	return v
}

// updateMenu handles the keys of the main menu.
func (m Model) updateMenu(key tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	m.notice = ""
	switch key.String() {
	case "q":
		return m, tea.Quit
	case "up", "k":
		if m.cursor > 0 {
			m.cursor--
		}
	case "down", "j":
		if m.cursor < len(menuItems)-1 {
			m.cursor++
		}
	case "enter":
		switch menuItems[m.cursor] {
		case "Log out":
			return m, logoutCmd(m.api)
		case "Orders":
			return m.openOrders()
		case "New order":
			return m.openNewOrder()
		case "Products":
			return m.openCatalog()
		case "Users":
			return m.openUsers()
		}
	}
	return m, nil
}

func (m Model) menuView() string {
	var b strings.Builder
	b.WriteString("What would you like to manage?\n\n")
	for i, item := range menuItems {
		if i == m.cursor {
			b.WriteString(ui.SelectedStyle.Render("> "+item) + "\n")
		} else {
			b.WriteString("  " + item + "\n")
		}
	}
	return b.String() + "\n" + ui.HelpStyle.Render("up/down: move  enter: select  q: quit")
}

type logoutDoneMsg struct{ err error }

// logoutCmd closes the session on the server in the background.
func logoutCmd(api *apiclient.Client) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), requestTimeout)
		defer cancel()
		return logoutDoneMsg{err: api.Logout(ctx)}
	}
}

// handleLogout goes back to a fresh login form. The token is dropped locally even if the server was unreachable.
func (m Model) handleLogout() (tea.Model, tea.Cmd) {
	m.screen, m.cursor, m.err, m.notice = screenLogin, 0, "", ""
	m.form = newLoginForm()
	return m, m.form.Init()
}
