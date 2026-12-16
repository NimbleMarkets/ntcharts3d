//go:build nt3dvolumes

// ntcharts3d - Copyright (c) 2026 Neomantra Corp.

// A synthetic double helix in one anisotropic scalar field.
package main

import (
	"flag"
	"fmt"
	"image/color"
	"image/png"
	"math"
	"os"

	tea "charm.land/bubbletea/v2"
	charts "github.com/NimbleMarkets/ntcharts3d"
	"nimbleterminal.dev/nt3d"
	m "nimbleterminal.dev/nt3d/math"
)

func helix() nt3d.VolumeGrid {
	const n = 64
	samples := make([]float32, n*n*n)
	for z := range n {
		a := float64(z) * math.Pi / 22
		for y := range n {
			for x := range n {
				u, v := float64(x)-31.5, float64(y)-31.5
				along := u*math.Cos(a) + v*math.Sin(a)
				across := v*math.Cos(a) - u*math.Sin(a)
				d := math.Abs(along) - 19
				value := math.Exp(-(d*d + across*across) / 24)
				if along < 0 {
					value *= .72
				}
				if math.Abs(along) < 19 {
					dz := math.Remainder(float64(z)-3, 7)
					value = max(value, .46*math.Exp(-(across*across+dz*dz)/4))
				}
				samples[x+n*(y+n*z)] = float32(value)
			}
		}
	}
	return nt3d.VolumeGrid{Size: [3]int{n, n, n}, Spacing: m.Vec3{X: 1, Y: 1, Z: 1.4}, Float32: samples}
}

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
	series, err := charts.NewVolumeSeries("Helix", helix())
	if err != nil {
		return err
	}
	series.Style.Range = [2]float32{0, 1}
	series.Style.Opacity = []nt3d.VolumeOpacityStop{{Value: .03}, {Value: .42, Opacity: 1}}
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
