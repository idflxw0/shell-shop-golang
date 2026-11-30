package admin

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"

	"github.com/idflxw0/shell-shop-golang/internal/apiclient"
	"github.com/idflxw0/shell-shop-golang/internal/tui/ui"
)

const (
	maxNameLength        = 200
	maxCategoryLength    = 100
	maxDescriptionLength = 2000
	maxPriceEuroDigits   = 7 // the server accepts up to 10 million euros HT
)

// newCategoryChoice is the last entry of the category list; choosing it opens the new category page.
const newCategoryChoice = "\x00new category"

// productValues holds what is typed in the new product form, so it survives a refused submit.
type productValues struct {
	name, description, category, price string
	added                              string // a category made on the new category page that no product uses yet
}

// catalogState is the state of the products screen: the list with its search, and the new product form.
type catalogState struct {
	input   textinput.Model
	items   []apiclient.Product
	cursor  int
	typing  bool // the search box has the keyboard; otherwise the list has it
	loading bool
	query   string
	focus   string // the business id to select once the list is loaded
	form    *huh.Form
	values  *productValues

	categories   []string  // the categories the products use, from the last full load
	categoryForm *huh.Form // the new category page; nil when it is not open
	categoryName *string   // shared by the copies of the model, like values
}

func newCatalogState() catalogState {
	in := textinput.New()
	in.Prompt = "Search: "
	in.Placeholder = "name, category, description or a price in cents"
	in.CharLimit = 60
	return catalogState{input: in}
}

type catalogLoadedMsg struct {
	items []apiclient.Product
	err   error
}

type productCreatedMsg struct {
	product apiclient.Product
	err     error
}

func loadCatalogCmd(api *apiclient.Client, q string) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), requestTimeout)
		defer cancel()
		items, err := api.SearchProducts(ctx, apiclient.ProductSearch{Q: q})
		return catalogLoadedMsg{items: items, err: err}
	}
}

func createProductCmd(api *apiclient.Client, p apiclient.NewProduct) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), requestTimeout)
		defer cancel()
		created, err := api.AdminCreateProduct(ctx, p)
		return productCreatedMsg{product: created, err: err}
	}
}

// parseEuros turns what an administrator types ("12", "12.5", "12,50", "12,50 €") into cents.
func parseEuros(s string) (int64, error) {
	s = strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(s), "€"))
	s = strings.ReplaceAll(strings.ReplaceAll(s, ",", "."), " ", "")
	whole, frac, _ := strings.Cut(s, ".")
	if whole == "" || len(frac) > 2 || strings.Count(s, ".") > 1 || !digitsOnly(whole) || !digitsOnly(frac) {
		return 0, errors.New("the price must look like 12.50")
	}
	if len(strings.TrimLeft(whole, "0")) > maxPriceEuroDigits {
		return 0, errors.New("the price is too high")
	}
	var cents int64
	for _, r := range whole + (frac + "00")[:2] {
		cents = cents*10 + int64(r-'0')
	}
	if cents == 0 {
		return 0, errors.New("the price must be more than 0")
	}
	return cents, nil
}

func digitsOnly(s string) bool {
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

// categoryChoices lists the categories offered by the product form: those in use, then a new one made meanwhile.
func (c catalogState) categoryChoices() []string {
	out := slices.Clone(c.categories)
	if c.values != nil && c.values.added != "" && !slices.Contains(out, c.values.added) {
		out = append(out, c.values.added)
	}
	return out
}

func newProductForm(v *productValues, categories []string) *huh.Form {
	options := make([]huh.Option[string], 0, len(categories)+1)
	for _, name := range categories {
		options = append(options, huh.NewOption(name, name))
	}
	options = append(options, huh.NewOption("+ New category...", newCategoryChoice))

	return huh.NewForm(huh.NewGroup(
		huh.NewInput().Key("name").Title("Name").CharLimit(maxNameLength).Value(&v.name).Validate(ui.Required("name")),
		huh.NewSelect[string]().Key("category").Title("Category").Options(options...).Value(&v.category).Validate(func(s string) error {
			if s == newCategoryChoice {
				return errors.New("choose a category")
			}
			return nil
		}),
		huh.NewInput().Key("description").Title("Description (optional)").CharLimit(maxDescriptionLength).Value(&v.description),
		huh.NewInput().Key("price").Title("Price HT in euros (the VAT is added by the server)").Value(&v.price).Validate(func(s string) error {
			_, err := parseEuros(s)
			return err
		}),
	)).WithShowHelp(false).WithKeyMap(ui.FormKeyMap())
}

func newCategoryForm(name *string) *huh.Form {
	return huh.NewForm(huh.NewGroup(
		huh.NewInput().Key("name").Title("Name of the new category").CharLimit(maxCategoryLength).Value(name).Validate(ui.Required("category")),
	)).WithShowHelp(false).WithKeyMap(ui.FormKeyMap())
}

// openProductForm shows the product form with the answers so far, moving past the first skip fields.
func openProductForm(c *catalogState, skip int) tea.Cmd {
	if c.values == nil {
		c.values = &productValues{}
	}
	c.categoryForm = nil
	c.form = newProductForm(c.values, c.categoryChoices())
	cmds := []tea.Cmd{c.form.Init()}
	for range skip {
		cmds = append(cmds, c.form.NextField())
	}
	return tea.Batch(cmds...)
}

// openCatalog shows the products screen and loads the whole catalog.
func (m Model) openCatalog() (tea.Model, tea.Cmd) {
	m.screen, m.err, m.notice = screenCatalog, "", ""
	m.catalog = newCatalogState()
	m.catalog.loading = true
	return m, tea.Batch(m.spinner.Tick, loadCatalogCmd(m.api, ""))
}

// updateCatalog handles the keys of the products screen.
func (m Model) updateCatalog(key tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	c := &m.catalog
	switch {
	case c.form != nil:
		return m.updateProductForm(key)
	case c.categoryForm != nil:
		return m.updateCategoryForm(key)
	case c.typing:
		return m.updateCatalogSearch(key)
	case c.loading:
		return m, nil
	}

	m.notice, m.err = "", ""
	switch key.String() {
	case "esc":
		m.screen = screenMenu
	case "up", "k":
		if c.cursor > 0 {
			c.cursor--
		}
	case "down", "j":
		if c.cursor < len(c.items)-1 {
			c.cursor++
		}
	case "/", "tab":
		c.typing = true
		return m, c.input.Focus()
	case "n":
		return m, openProductForm(c, 0)
	}
	return m, nil
}

func (m Model) updateCatalogSearch(key tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	c := &m.catalog
	switch key.String() {
	case "esc":
		c.typing = false
		c.input.Blur()
		return m, nil
	case "enter":
		c.typing, c.loading, c.query, m.err = false, true, c.input.Value(), ""
		c.input.Blur()
		return m, tea.Batch(m.spinner.Tick, loadCatalogCmd(m.api, c.query))
	}
	var cmd tea.Cmd
	c.input, cmd = c.input.Update(key)
	return m, cmd
}

// updateProductForm passes a message to the form and, once it is submitted, creates the product.
func (m Model) updateProductForm(msg tea.Msg) (tea.Model, tea.Cmd) {
	c := &m.catalog
	if k, ok := msg.(tea.KeyPressMsg); ok {
		switch {
		case k.String() == "esc":
			c.form, c.values, m.err = nil, nil, ""
			return m, nil
		case k.String() == "enter" && c.form.GetFocusedField().GetKey() == "category" && c.values.category == newCategoryChoice:
			c.form, c.values.category, c.categoryName, m.err = nil, "", new(string), ""
			c.categoryForm = newCategoryForm(c.categoryName)
			return m, c.categoryForm.Init()
		}
	}
	form, cmd := c.form.Update(msg)
	if f, ok := form.(*huh.Form); ok {
		c.form = f
	}
	if c.form.State != huh.StateCompleted {
		return m, cmd
	}
	cents, err := parseEuros(c.values.price)
	if err != nil { // the form already checked it
		m.err = err.Error()
		return m, openProductForm(c, 0)
	}
	p := apiclient.NewProduct{Name: c.values.name, Category: c.values.category, Description: c.values.description, PriceHTCents: cents}
	c.form, c.loading, m.err = nil, true, ""
	return m, tea.Batch(cmd, m.spinner.Tick, createProductCmd(m.api, p))
}

// updateCategoryForm handles the new category page: enter brings the name back to the product form.
func (m Model) updateCategoryForm(msg tea.Msg) (tea.Model, tea.Cmd) {
	c := &m.catalog
	if k, ok := msg.(tea.KeyPressMsg); ok && k.String() == "esc" {
		m.err = ""
		return m, openProductForm(c, 1) // back on the category field
	}
	form, cmd := c.categoryForm.Update(msg)
	if f, ok := form.(*huh.Form); ok {
		c.categoryForm = f
	}
	if c.categoryForm.State != huh.StateCompleted {
		return m, cmd
	}
	name := strings.TrimSpace(*c.categoryName)
	for _, known := range c.categoryChoices() {
		if strings.EqualFold(known, name) {
			name = known
		}
	}
	c.values.category = name
	if !slices.Contains(c.categories, name) {
		c.values.added = name
	}
	return m, tea.Batch(cmd, openProductForm(c, 2)) // on the description: the name and the category are answered
}

func (m Model) handleCatalogLoaded(msg catalogLoadedMsg) (tea.Model, tea.Cmd) {
	c := &m.catalog
	c.loading = false
	if msg.err != nil {
		m.err = ui.ErrorText(msg.err)
		return m, nil
	}
	c.items, c.cursor = msg.items, 0
	if c.query == "" {
		c.categories = usedCategories(msg.items)
	}
	for i, p := range c.items {
		if c.focus != "" && p.BusinessID == c.focus {
			c.cursor = i
		}
	}
	c.focus = ""
	return m, nil
}

// usedCategories returns the distinct, non-empty categories of the products, sorted.
func usedCategories(products []apiclient.Product) []string {
	var out []string
	for _, p := range products {
		if p.Category != "" {
			out = append(out, p.Category)
		}
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// handleProductCreated reloads the whole list with the new product selected, or shows the error
// with the form still filled in.
func (m Model) handleProductCreated(msg productCreatedMsg) (tea.Model, tea.Cmd) {
	c := &m.catalog
	if msg.err != nil {
		c.loading = false
		m.err = ui.ErrorText(msg.err)
		return m, openProductForm(c, 0)
	}
	m.notice = fmt.Sprintf("%s created: %s, %s HT (%s with VAT)", msg.product.BusinessID, msg.product.Name,
		ui.Euros(msg.product.PriceHTCents), ui.Euros(msg.product.PriceTTCCents))
	c.values, c.focus, c.query = nil, msg.product.BusinessID, ""
	c.input.SetValue("")
	return m, tea.Batch(m.spinner.Tick, loadCatalogCmd(m.api, ""))
}

func (m Model) catalogView() string {
	c := m.catalog
	var b strings.Builder

	if c.form != nil {
		b.WriteString(ui.TitleStyle.Render("New product") + "\n\n" + c.form.View())
		if m.err != "" {
			b.WriteString("\n" + ui.ErrorStyle.Render(m.err))
		}
		return b.String() + "\n\n" + ui.HelpStyle.Render("enter: next  up: previous field  esc: cancel")
	}

	if c.categoryForm != nil {
		b.WriteString(ui.TitleStyle.Render("New category") + "\n\n" + ui.HelpStyle.Render("A category exists as soon as a product uses it.") + "\n\n" + c.categoryForm.View())
		if m.err != "" {
			b.WriteString("\n" + ui.ErrorStyle.Render(m.err))
		}
		return b.String() + "\n\n" + ui.HelpStyle.Render("enter: use this category  esc: back to the product")
	}

	b.WriteString(ui.TitleStyle.Render("Products") + "\n\n" + c.input.View() + "\n\n")
	switch {
	case c.loading:
		b.WriteString(m.spinner.View() + " Loading...\n")
	case len(c.items) == 0:
		b.WriteString("No product found.\n")
	default:
		b.WriteString(ui.Header(fmt.Sprintf("%-11s %-26s %-12s %10s %10s", "ID", "Name", "Category", "Price HT", "Price TTC")))
		start, end := ui.Window(c.cursor, len(c.items), visibleRows)
		for i := start; i < end; i++ {
			p := c.items[i]
			line := fmt.Sprintf("%-11s %-26s %-12s %10s %10s", p.BusinessID, ui.Truncate(p.Name, 26), ui.Truncate(p.Category, 12),
				ui.Euros(p.PriceHTCents), ui.Euros(p.PriceTTCCents))
			b.WriteString(row(line, i == c.cursor && !c.typing))
		}
		b.WriteString("\n" + ui.HelpStyle.Render("HT and TTC (with VAT). "+c.items[c.cursor].Description) + "\n")
	}
	if m.notice != "" {
		b.WriteString("\n" + ui.SuccessStyle.Render(m.notice) + "\n")
	}
	if m.err != "" {
		b.WriteString("\n" + ui.ErrorStyle.Render(m.err) + "\n")
	}
	hint := "/: search  up/down: move  n: new product  esc: back"
	if c.typing {
		hint = "enter: search  esc: cancel"
	}
	return b.String() + "\n" + ui.HelpStyle.Render(hint)
}
