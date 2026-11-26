package client

import (
	"context"
	"errors"
	"strconv"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"

	"github.com/idflxw0/shell-shop-golang/internal/apiclient"
)

// paymentState is the state of the payment screen and of the receipt that follows it.
type paymentState struct {
	form    *huh.Form
	loading bool
	order   apiclient.Order
}

func isNumber(name string) func(string) error {
	return func(s string) error {
		if _, err := strconv.Atoi(strings.TrimSpace(s)); err != nil {
			return errors.New(name + " must be a number")
		}
		return nil
	}
}

func newPaymentForm() *huh.Form {
	return huh.NewForm(
		huh.NewGroup(
			huh.NewInput().Key("number").Title("Card number").Validate(required("card number")),
			huh.NewInput().Key("month").Title("Expiry month (MM)").Validate(isNumber("month")),
			huh.NewInput().Key("year").Title("Expiry year (YYYY)").Validate(isNumber("year")),
			huh.NewInput().Key("cvc").Title("CVC").Password(true).Validate(required("CVC")),
		),
	).WithShowHelp(false).WithKeyMap(formKeyMap())
}

// payDoneMsg is the answer of the payment command.
type payDoneMsg struct {
	order apiclient.Order
	err   error
}

func payCmd(api *apiclient.Client, card apiclient.Card) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), requestTimeout)
		defer cancel()
		order, err := api.Pay(ctx, card)
		return payDoneMsg{order: order, err: err}
	}
}

// openPayment shows the card form.
func (m Model) openPayment() (tea.Model, tea.Cmd) {
	m.screen, m.err = screenPayment, ""
	m.payment = paymentState{form: newPaymentForm()}
	return m, m.payment.form.Init()
}

// updatePayment passes the message to the form and, once it is submitted, pays.
func (m Model) updatePayment(msg tea.Msg) (tea.Model, tea.Cmd) {
	form, cmd := m.payment.form.Update(msg)
	if f, ok := form.(*huh.Form); ok {
		m.payment.form = f
	}
	if m.payment.form.State != huh.StateCompleted {
		return m, cmd
	}

	month, _ := strconv.Atoi(strings.TrimSpace(m.payment.form.GetString("month")))
	year, _ := strconv.Atoi(strings.TrimSpace(m.payment.form.GetString("year")))
	card := apiclient.Card{
		Number: m.payment.form.GetString("number"), ExpMonth: month, ExpYear: year, CVC: m.payment.form.GetString("cvc"),
	}
	// The details leave the model right away: they only travel inside the command.
	m.payment.form = newPaymentForm()
	m.payment.loading, m.err = true, ""
	return m, tea.Batch(cmd, m.spinner.Tick, payCmd(m.api, card))
}

// handlePay shows the receipt, or the error and a fresh, empty form.
func (m Model) handlePay(msg payDoneMsg) (tea.Model, tea.Cmd) {
	m.payment.loading = false
	if msg.err != nil {
		m.err = errorText(msg.err)
		m.payment.form = newPaymentForm()
		return m, m.payment.form.Init()
	}
	m.screen, m.err = screenReceipt, ""
	m.payment.order = msg.order
	m.cart = cartState{}
	return m, nil
}

func (m Model) paymentView() string {
	out := titleStyle.Render("Payment") + "\n\n" +
		"Total to pay: " + euros(m.cart.cart.TotalTTCCents) + "\n\n"
	if m.payment.loading {
		return out + m.spinner.View() + " Paying..."
	}
	out += m.payment.form.View()
	if m.err != "" {
		out += "\n" + errorStyle.Render(m.err)
	}
	return out + "\n\n" + helpStyle.Render("enter: next  up: previous field  esc: back to the cart  ctrl+c: quit")
}

func (m Model) receiptView() string {
	return titleStyle.Render("Payment accepted") + "\n\n" + renderOrder(m.payment.order) +
		"\n" + helpStyle.Render("enter: back to the menu  q: quit")
}
