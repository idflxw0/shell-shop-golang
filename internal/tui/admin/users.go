package admin

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"

	"github.com/idflxw0/shell-shop-golang/internal/apiclient"
	"github.com/idflxw0/shell-shop-golang/internal/tui/ui"
)

const minPasswordLength = 8

// userValues holds what is typed in the user form. The password is wiped as soon as the form is submitted.
type userValues struct {
	email, username, firstName, lastName, role, password string
	confirmed                                            bool
}

// usersState is the state of the users screen: the list with its search, and the create or edit form.
type usersState struct {
	input         textinput.Model
	items         []apiclient.User
	cursor        int
	typing        bool // the search box has the keyboard; otherwise the list has it
	loading       bool
	query         string
	focus         int64 // the id of the user to select once the list is loaded
	form          *huh.Form
	values        *userValues
	editing       *apiclient.User // nil when the form creates a user
	confirmDelete bool            // waiting for y/n
}

func newUsersState() usersState {
	in := textinput.New()
	in.Prompt = "Search: "
	in.Placeholder = "email, username or name"
	in.CharLimit = 60
	return usersState{input: in}
}

type userListMsg struct {
	items []apiclient.User
	err   error
}

type userSavedMsg struct {
	user    apiclient.User
	created bool
	err     error
}

type userConfirmedMsg struct {
	user apiclient.User
	err  error
}

type userDeletedMsg struct {
	user apiclient.User
	err  error
}

func loadUserListCmd(api *apiclient.Client, q string) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), requestTimeout)
		defer cancel()
		items, err := api.AdminListUsers(ctx, q)
		return userListMsg{items: items, err: err}
	}
}

func saveUserCmd(api *apiclient.Client, create *apiclient.NewUser, id int64, upd apiclient.UserUpdate) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), requestTimeout)
		defer cancel()
		if create != nil {
			u, err := api.AdminCreateUser(ctx, *create)
			return userSavedMsg{user: u, created: true, err: err}
		}
		u, err := api.AdminUpdateUser(ctx, id, upd)
		return userSavedMsg{user: u, err: err}
	}
}

func confirmUserCmd(api *apiclient.Client, id int64) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), requestTimeout)
		defer cancel()
		u, err := api.AdminConfirmUser(ctx, id)
		return userConfirmedMsg{user: u, err: err}
	}
}

func deleteUserCmd(api *apiclient.Client, u apiclient.User) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), requestTimeout)
		defer cancel()
		return userDeletedMsg{user: u, err: api.AdminDeleteUser(ctx, u.ID)}
	}
}

func newUserForm(v *userValues, editing bool) *huh.Form {
	password := huh.NewInput().Key("password").Password(true).Value(&v.password)
	if editing {
		password.Title("New password (empty = keep the current one)").Validate(func(s string) error {
			if s != "" && len(s) < minPasswordLength {
				return fmt.Errorf("password must have at least %d characters", minPasswordLength)
			}
			return nil
		})
	} else {
		password.Title("Password").Validate(func(s string) error {
			if len(s) < minPasswordLength {
				return fmt.Errorf("password must have at least %d characters", minPasswordLength)
			}
			return nil
		})
	}
	return huh.NewForm(huh.NewGroup(
		huh.NewInput().Key("email").Title("Email").Value(&v.email).Validate(func(s string) error {
			if !strings.Contains(s, "@") {
				return errors.New("email must contain @")
			}
			return nil
		}),
		huh.NewInput().Key("username").Title("Username").Value(&v.username).Validate(ui.Required("username")),
		huh.NewInput().Key("first_name").Title("First name").Value(&v.firstName).Validate(ui.Required("first name")),
		huh.NewInput().Key("last_name").Title("Last name").Value(&v.lastName).Validate(ui.Required("last name")),
		password,
		huh.NewSelect[string]().Key("role").Title("Role").Options(
			huh.NewOption(apiclient.RoleClient, apiclient.RoleClient), huh.NewOption(apiclient.RoleAdmin, apiclient.RoleAdmin),
		).Value(&v.role),
		huh.NewConfirm().Key("confirmed").Title("Account confirmed?").Affirmative("Yes").Negative("No").Value(&v.confirmed),
	)).WithShowHelp(false).WithKeyMap(ui.FormKeyMap())
}

// diff returns only the fields of the form that differ from the account, so an edit never overwrites
// what the administrator did not touch. It reports false when nothing changed.
func (v userValues) diff(u apiclient.User) (apiclient.UserUpdate, bool) {
	var upd apiclient.UserUpdate
	changed := false
	for _, f := range []struct {
		now, before string
		out         **string
	}{
		{v.email, u.Email, &upd.Email}, {v.username, u.Username, &upd.Username},
		{v.firstName, u.FirstName, &upd.FirstName}, {v.lastName, u.LastName, &upd.LastName}, {v.role, u.Role, &upd.Role},
	} {
		if f.now != f.before {
			value := f.now
			*f.out, changed = &value, true
		}
	}
	if v.confirmed != u.Confirmed {
		confirmed := v.confirmed
		upd.Confirmed, changed = &confirmed, true
	}
	if v.password != "" {
		password := v.password
		upd.Password, changed = &password, true
	}
	return upd, changed
}

// openUsers shows the users screen and loads every account.
func (m Model) openUsers() (tea.Model, tea.Cmd) {
	m.screen, m.err, m.notice = screenUsers, "", ""
	m.users = newUsersState()
	m.users.loading = true
	return m, tea.Batch(m.spinner.Tick, loadUserListCmd(m.api, ""))
}

// updateUsers handles the keys of the users screen.
func (m Model) updateUsers(key tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	u := &m.users
	switch {
	case u.form != nil:
		return m.updateUserForm(key)
	case u.typing:
		return m.updateUsersSearch(key)
	case u.loading:
		return m, nil
	case u.confirmDelete:
		u.confirmDelete = false
		if key.String() == "y" {
			u.loading, m.err = true, ""
			return m, tea.Batch(m.spinner.Tick, deleteUserCmd(m.api, u.items[u.cursor]))
		}
		return m, nil
	}

	m.notice, m.err = "", ""
	switch key.String() {
	case "esc":
		m.screen = screenMenu
	case "up", "k":
		if u.cursor > 0 {
			u.cursor--
		}
	case "down", "j":
		if u.cursor < len(u.items)-1 {
			u.cursor++
		}
	case "/", "tab":
		u.typing = true
		return m, u.input.Focus()
	case "n":
		u.editing = nil
		u.values = &userValues{role: apiclient.RoleClient, confirmed: true}
		u.form = newUserForm(u.values, false)
		return m, u.form.Init()
	case "e":
		if len(u.items) == 0 {
			return m, nil
		}
		sel := u.items[u.cursor]
		u.editing = &sel
		u.values = &userValues{email: sel.Email, username: sel.Username, firstName: sel.FirstName, lastName: sel.LastName, role: sel.Role, confirmed: sel.Confirmed}
		u.form = newUserForm(u.values, true)
		return m, u.form.Init()
	case "c":
		if len(u.items) == 0 {
			return m, nil
		}
		if u.items[u.cursor].Confirmed {
			m.notice = u.items[u.cursor].Username + " is already confirmed."
			return m, nil
		}
		u.loading = true
		return m, tea.Batch(m.spinner.Tick, confirmUserCmd(m.api, u.items[u.cursor].ID))
	case "d":
		if len(u.items) > 0 {
			u.confirmDelete = true
		}
	}
	return m, nil
}

func (m Model) updateUsersSearch(key tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	u := &m.users
	switch key.String() {
	case "esc":
		u.typing = false
		u.input.Blur()
		return m, nil
	case "enter":
		u.typing, u.loading, u.query, u.cursor, m.err = false, true, u.input.Value(), 0, ""
		u.input.Blur()
		return m, tea.Batch(m.spinner.Tick, loadUserListCmd(m.api, u.query))
	}
	var cmd tea.Cmd
	u.input, cmd = u.input.Update(key)
	return m, cmd
}

// updateUserForm passes a message to the form and, once it is submitted, calls the API.
func (m Model) updateUserForm(msg tea.Msg) (tea.Model, tea.Cmd) {
	u := &m.users
	if k, ok := msg.(tea.KeyPressMsg); ok && k.String() == "esc" {
		u.form, u.values, u.editing, m.err = nil, nil, nil, ""
		return m, nil
	}
	form, cmd := u.form.Update(msg)
	if f, ok := form.(*huh.Form); ok {
		u.form = f
	}
	if u.form.State != huh.StateCompleted {
		return m, cmd
	}

	v := *u.values
	u.values.password = "" // the password only travels inside the command
	if u.editing != nil {
		upd, changed := v.diff(*u.editing)
		if !changed {
			u.form, u.values, u.editing = nil, nil, nil
			m.notice = "Nothing changed."
			return m, nil
		}
		u.form, u.loading, m.err = nil, true, ""
		return m, tea.Batch(cmd, m.spinner.Tick, saveUserCmd(m.api, nil, u.editing.ID, upd))
	}
	create := apiclient.NewUser{
		Email: v.email, Password: v.password, Username: v.username, FirstName: v.firstName, LastName: v.lastName,
		Role: v.role, Confirmed: v.confirmed,
	}
	u.form, u.loading, m.err = nil, true, ""
	return m, tea.Batch(cmd, m.spinner.Tick, saveUserCmd(m.api, &create, 0, apiclient.UserUpdate{}))
}

func (m Model) handleUserList(msg userListMsg) (tea.Model, tea.Cmd) {
	u := &m.users
	u.loading = false
	if msg.err != nil {
		m.err = ui.ErrorText(msg.err)
		return m, nil
	}
	previous := u.cursor
	u.items, u.cursor = msg.items, 0
	if u.focus != 0 {
		for i, it := range u.items {
			if it.ID == u.focus {
				u.cursor = i
			}
		}
	} else if previous < len(u.items) {
		u.cursor = previous
	} else if len(u.items) > 0 {
		u.cursor = len(u.items) - 1
	}
	u.focus = 0
	return m, nil
}

// handleUserSaved reloads the list with the saved account selected, or shows the error with the form still filled in.
func (m Model) handleUserSaved(msg userSavedMsg) (tea.Model, tea.Cmd) {
	u := &m.users
	if msg.err != nil {
		u.loading = false
		m.err = ui.ErrorText(msg.err)
		u.form = newUserForm(u.values, u.editing != nil) // the password was wiped: it has to be typed again
		return m, u.form.Init()
	}
	if msg.created {
		m.notice = fmt.Sprintf("%s created (%s, %s).", msg.user.Username, msg.user.Role, confirmedLabel(msg.user.Confirmed))
	} else {
		m.notice = fmt.Sprintf("%s updated (%s, %s).", msg.user.Username, msg.user.Role, confirmedLabel(msg.user.Confirmed))
	}
	u.values, u.editing, u.focus, u.query = nil, nil, msg.user.ID, ""
	u.input.SetValue("")
	return m, tea.Batch(m.spinner.Tick, loadUserListCmd(m.api, ""))
}

func (m Model) handleUserConfirmed(msg userConfirmedMsg) (tea.Model, tea.Cmd) {
	u := &m.users
	if msg.err != nil {
		u.loading = false
		m.err = ui.ErrorText(msg.err)
		return m, nil
	}
	m.notice = msg.user.Username + " is confirmed."
	u.focus = msg.user.ID
	return m, tea.Batch(m.spinner.Tick, loadUserListCmd(m.api, u.query))
}

func (m Model) handleUserDeleted(msg userDeletedMsg) (tea.Model, tea.Cmd) {
	u := &m.users
	if msg.err != nil {
		u.loading = false
		m.err = ui.ErrorText(msg.err)
		return m, nil
	}
	m.notice = msg.user.Username + " was deleted."
	return m, tea.Batch(m.spinner.Tick, loadUserListCmd(m.api, u.query))
}

func confirmedLabel(confirmed bool) string {
	if confirmed {
		return "confirmed"
	}
	return "not confirmed"
}

func (m Model) usersView() string {
	u := m.users
	var b strings.Builder

	if u.form != nil {
		title := "New user"
		if u.editing != nil {
			title = "Edit " + u.editing.Username
		}
		b.WriteString(ui.TitleStyle.Render(title) + "\n\n" + u.form.View())
		if m.err != "" {
			b.WriteString("\n" + ui.ErrorStyle.Render(m.err))
		}
		return b.String() + "\n\n" + ui.HelpStyle.Render("enter: next  up: previous field  esc: cancel")
	}

	b.WriteString(ui.TitleStyle.Render("Users") + "\n\n" + u.input.View() + "\n\n")
	switch {
	case u.loading && len(u.items) == 0:
		b.WriteString(m.spinner.View() + " Loading...\n")
	case len(u.items) == 0:
		b.WriteString("No user found.\n")
	default:
		start, end := ui.Window(u.cursor, len(u.items), visibleRows)
		for i := start; i < end; i++ {
			it := u.items[i]
			line := fmt.Sprintf("%-5d %-16s %-28s %-7s %s", it.ID, ui.Truncate(it.Username, 16), ui.Truncate(it.Email, 28), it.Role, confirmedLabel(it.Confirmed))
			b.WriteString(row(line, i == u.cursor && !u.typing))
		}
		if u.loading {
			b.WriteString("\n" + m.spinner.View() + " Please wait...\n")
		}
	}
	if m.notice != "" {
		b.WriteString("\n" + ui.SuccessStyle.Render(m.notice) + "\n")
	}
	if m.err != "" {
		b.WriteString("\n" + ui.ErrorStyle.Render(m.err) + "\n")
	}
	hint := "/: search  n: new  e: edit  c: confirm  d: delete  esc: back"
	switch {
	case u.confirmDelete:
		sel := u.items[u.cursor]
		return b.String() + "\n" + ui.ErrorStyle.Render(fmt.Sprintf("Delete %s (%s)? y: yes, any other key: no", sel.Username, sel.Email))
	case u.typing:
		hint = "enter: search  esc: cancel"
	}
	return b.String() + "\n" + ui.HelpStyle.Render(hint)
}
