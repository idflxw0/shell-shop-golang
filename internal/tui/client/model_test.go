package client

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/idflxw0/shell-shop-golang/internal/apiclient"
)

func newModel() Model {
	return New(apiclient.New("http://example.invalid"))
}

func TestQuitKeys(t *testing.T) {
	for _, key := range []tea.KeyPressMsg{
		{Code: 'q', Text: "q"},
		{Code: 'c', Mod: tea.ModCtrl},
	} {
		_, cmd := newModel().Update(key)
		if cmd == nil {
			t.Fatalf("%q must return a command", key.String())
		}
		if _, ok := cmd().(tea.QuitMsg); !ok {
			t.Errorf("%q must quit the program", key.String())
		}
	}
}

func TestOtherKeysDoNothing(t *testing.T) {
	updated, cmd := newModel().Update(tea.KeyPressMsg{Code: 'x', Text: "x"})
	if cmd != nil {
		t.Error("an ordinary key must not trigger a command")
	}
	if _, ok := updated.(Model); !ok {
		t.Errorf("Update must keep returning a Model, got %T", updated)
	}
}

func TestViewShowsTheTitleAndUsesTheFullScreen(t *testing.T) {
	v := newModel().View()
	if !strings.Contains(v.Content, "Shell Shop") || !strings.Contains(v.Content, "q to quit") {
		t.Errorf("view: %q", v.Content)
	}
	if !v.AltScreen {
		t.Error("the app takes over the whole terminal")
	}
}

func TestModelIsABubbleTeaModel(t *testing.T) {
	var _ tea.Model = newModel()
}
