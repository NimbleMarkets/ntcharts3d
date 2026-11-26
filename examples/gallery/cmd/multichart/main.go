// ntcharts3d - Copyright (c) 2026 Neomantra Corp.

// Command multichart connects the dashboard to the gallery's browser terminal.
package main

import (
	"fmt"
	"os"

	tea "charm.land/bubbletea/v2"
	"github.com/NimbleMarkets/ntcharts3d/examples/multichart/dashboard"
	"nimbleterminal.dev/booba"
)

func main() {
	err := dashboard.Run(func(m tea.Model) error {
		return booba.Run(m, tea.WithoutSignalHandler())
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
