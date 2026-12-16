// ntcharts3d - Copyright (c) 2026 Neomantra Corp.

// Package helix generates a synthetic double helix for the volume demos.
package helix

import (
	"math"

	charts "github.com/NimbleMarkets/ntcharts3d"
	"nimbleterminal.dev/nt3d"
	m "nimbleterminal.dev/nt3d/math"
)

// New returns a maximum-intensity projection of a 64³ density grid.
func New() (charts.VolumeSeries, error) {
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
	grid := nt3d.VolumeGrid{Size: [3]int{n, n, n}, Spacing: m.Vec3{X: 1, Y: 1, Z: 1.4}, Float32: samples}
	series, err := charts.NewVolumeSeries("Helix", grid)
	if err != nil {
		return charts.VolumeSeries{}, err
	}
	series.Style.Range = [2]float32{0, 1}
	series.Style.Opacity = []nt3d.VolumeOpacityStop{{Value: .03}, {Value: .42, Opacity: 1}}
	return series, nil
}
