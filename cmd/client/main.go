package main

import (
	"flag"
	"fmt"
	"os"

	tea "charm.land/bubbletea/v2"

	"github.com/idflxw0/shell-shop-golang/internal/apiclient"
	"github.com/idflxw0/shell-shop-golang/internal/tui/client"
)

func main() {
	apiURL := flag.String("api", "http://localhost:8080", "base URL of the Shell Shop API")
	flag.Parse()

	model := client.New(apiclient.New(*apiURL))
	if _, err := tea.NewProgram(model).Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
