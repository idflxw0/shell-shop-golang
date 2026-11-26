package main

import (
	"fmt"
	"os"

	tea "charm.land/bubbletea/v2"

	"github.com/idflxw0/shell-shop-golang/internal/tui/client"
)

func main() {
	if _, err := tea.NewProgram(client.New()).Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
