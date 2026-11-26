package ui

import (
	"errors"
	"strings"

	keybind "charm.land/bubbles/v2/key"
	"charm.land/huh/v2"

	"github.com/idflxw0/shell-shop-golang/internal/apiclient"
)

// Required returns a validator that refuses an empty answer.
func Required(name string) func(string) error {
	return func(s string) error {
		if strings.TrimSpace(s) == "" {
			return errors.New(name + " is required")
		}
		return nil
	}
}

// FormKeyMap lets the arrow keys move between the fields of a form, as well as enter and shift+tab.
func FormKeyMap() *huh.KeyMap {
	km := huh.NewDefaultKeyMap()
	km.Input.Next = keybind.NewBinding(keybind.WithKeys("enter", "tab", "down"), keybind.WithHelp("enter", "next"))
	km.Input.Prev = keybind.NewBinding(keybind.WithKeys("shift+tab", "up"), keybind.WithHelp("up", "previous"))
	return km
}

// ErrorText turns an error into a sentence for the banner.
func ErrorText(err error) string {
	var apiErr *apiclient.APIError
	if errors.As(err, &apiErr) {
		return apiErr.Message
	}
	return "cannot reach the server"
}
