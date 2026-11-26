// ntcharts3d - Copyright (c) 2026 Neomantra Corp.

package main

import (
	"fmt"
	"os"

	tea "charm.land/bubbletea/v2"
	"github.com/NimbleMarkets/ntcharts3d/examples/multichart/dashboard"
)

func main() {
	err := dashboard.Run(func(m tea.Model) error {
		_, err := tea.NewProgram(m).Run()
		return err
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
