// Package uitest runs Bubble Tea models in tests without a terminal.
package uitest

import (
	"sync/atomic"
	"testing"
	"time"

	"charm.land/bubbles/v2/spinner"
	tea "charm.land/bubbletea/v2"
)

// Enter is the enter key.
var Enter = tea.KeyPressMsg{Code: tea.KeyEnter}

// Key builds a key press from its name, for example "down", "esc" or "a".
func Key(name string) tea.KeyPressMsg {
	switch name {
	case "enter":
		return Enter
	case "esc":
		return tea.KeyPressMsg{Code: tea.KeyEscape}
	case "up":
		return tea.KeyPressMsg{Code: tea.KeyUp}
	case "down":
		return tea.KeyPressMsg{Code: tea.KeyDown}
	case "tab":
		return tea.KeyPressMsg{Code: tea.KeyTab}
	case "backspace":
		return tea.KeyPressMsg{Code: tea.KeyBackspace}
	}
	r := []rune(name)[0]
	return tea.KeyPressMsg{Code: r, Text: name}
}

// Type sends the characters of text as key presses.
func Type(m tea.Model, text string) tea.Model {
	for _, r := range text {
		m, _ = m.Update(tea.KeyPressMsg{Code: r, Text: string(r)})
	}
	return m
}

// Settle behaves like the Bubble Tea runtime for a command: it runs it and delivers the messages it
// produces to Update (and so on, for the commands those return). Timers (spinner, cursor blink) are
// dropped. A message for which hold returns true is not delivered but returned, so a test can look at
// the model while a request is still in progress, then deliver it with Deliver.
func Settle(m tea.Model, cmd tea.Cmd, hold func(tea.Msg) bool) (tea.Model, []tea.Msg) {
	var held []tea.Msg
	pending := []tea.Cmd{cmd}
	for round := 0; round < 5 && len(pending) > 0; round++ {
		var next []tea.Cmd
		for _, msg := range runAll(pending...) {
			if _, ok := msg.(spinner.TickMsg); ok {
				continue
			}
			if hold != nil && hold(msg) {
				held = append(held, msg)
				continue
			}
			var nc tea.Cmd
			m, nc = m.Update(msg)
			if nc != nil {
				next = append(next, nc)
			}
		}
		pending = next
	}
	return m, held
}

// Deliver gives held-back messages to the model and settles what follows.
func Deliver(m tea.Model, held []tea.Msg) tea.Model {
	for _, msg := range held {
		var cmd tea.Cmd
		m, cmd = m.Update(msg)
		m, _ = Settle(m, cmd, nil)
	}
	return m
}

// Start does what the program does at startup: run Init and deliver its messages.
func Start(m tea.Model) tea.Model {
	m, _ = Settle(m, m.Init(), nil)
	return m
}

// Press sends a key and settles what follows.
func Press(m tea.Model, name string) tea.Model {
	m, cmd := m.Update(Key(name))
	m, _ = Settle(m, cmd, nil)
	return m
}

// Content returns the text of the current view.
func Content(m tea.Model) string {
	return m.View().Content
}

// Fatalf is here so helpers can fail a test with a view.
func Fatalf(t *testing.T, m tea.Model, format string, args ...any) {
	t.Helper()
	t.Fatalf(format+"\n%s", append(args, Content(m))...)
}

// runAll runs commands concurrently, expands batches, and returns the messages produced within a
// moment. A command that waits for a timer (cursor blink, spinner) is simply abandoned.
func runAll(cmds ...tea.Cmd) []tea.Msg {
	results := make(chan tea.Msg, 256)
	var inflight atomic.Int32
	var spawn func(c tea.Cmd)
	spawn = func(c tea.Cmd) {
		if c == nil {
			return
		}
		inflight.Add(1)
		go func() {
			defer inflight.Add(-1)
			msg := c()
			if batch, ok := msg.(tea.BatchMsg); ok {
				for _, child := range batch {
					spawn(child)
				}
			} else if msg != nil {
				results <- msg
			}
		}()
	}
	for _, c := range cmds {
		spawn(c)
	}

	deadline := time.Now().Add(40 * time.Millisecond)
	for inflight.Load() > 0 && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	var out []tea.Msg
	for {
		select {
		case msg := <-results:
			out = append(out, msg)
		default:
			return out
		}
	}
}
