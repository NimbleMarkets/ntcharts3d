// ntcharts3d - Copyright (c) 2026 Neomantra Corp.

// A synthetic double helix in one anisotropic scalar field.
package main

import (
	"flag"
	"fmt"
	"image/color"
	"image/png"
	"os"

	tea "charm.land/bubbletea/v2"
	charts "github.com/NimbleMarkets/ntcharts3d"
	"github.com/NimbleMarkets/ntcharts3d/examples/internal/helix"
)

func run() error {
	renderMode := flag.String("render-mode", "gpu", "initial renderer (gpu, software, wireframe)")
	export := flag.Bool("png", false, "write a PNG snapshot to stdout")
	flag.Parse()
	if flag.NArg() != 0 {
		return fmt.Errorf("unexpected argument %q", flag.Arg(0))
	}
	mode := charts.WebGPU
	switch *renderMode {
	case "gpu":
	case "software":
		mode = charts.Software
	case "wireframe":
		if *export {
			return fmt.Errorf("wireframe has no PNG output")
		}
		mode = charts.Wireframe
	default:
		return fmt.Errorf("invalid render mode %q (choose gpu, software, or wireframe)", *renderMode)
	}
	keys := charts.DefaultKeyMap()
	keys.CycleRenderer = []string{"m"}
	chart := charts.New(100, 36, charts.WithRenderMode(mode), charts.WithKeyMap(keys),
		charts.WithEmphasis(charts.Emphasis{ShowLabel: true}), charts.WithColorLegend("Density"))
	defer chart.Close()
	chart.SetPalette([]color.Color{
		color.NRGBA{R: 14, G: 46, B: 94, A: 255},
		color.NRGBA{R: 16, G: 156, B: 176, A: 255},
		color.NRGBA{R: 241, G: 94, B: 49, A: 255},
		color.NRGBA{R: 125, G: 20, B: 101, A: 255},
	})
	series, err := helix.New()
	if err != nil {
		return err
	}
	chart.SetSeries(series)
	if chart.Err() != nil {
		return chart.Err()
	}
	if *export {
		img, _, err := chart.Snapshot(720, 540)
		if err != nil {
			return err
		}
		return png.Encode(os.Stdout, img)
	}
	_, err = tea.NewProgram(chart).Run()
	return err
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
