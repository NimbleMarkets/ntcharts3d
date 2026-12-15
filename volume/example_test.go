package volume_test

import (
	"fmt"

	"github.com/NimbleMarkets/ntcharts3d/volume"
)

func ExampleField_Slab() {
	f := volume.Field{
		Grid: volume.Grid{
			Size:    volume.Index{2, 2, 2},
			Spacing: volume.Point{1, 1, 2},
			Axes:    [3]volume.Point{{1, 0, 0}, {0, 1, 0}, {0, 0, 1}},
		},
		Values: []float64{1, 2, 3, 4, 5, 6, 7, 8},
	}
	plane, err := volume.NewPlane(f.Center(), volume.Point{1, 0, 0}, volume.Point{0, 1, 0}, 2, 2, 1)
	if err != nil {
		panic(err)
	}
	bins, err := f.Slab(plane, 2, 3, volume.Mean)
	if err != nil {
		panic(err)
	}
	for _, bin := range bins {
		fmt.Println(bin.Value, bin.Count)
	}
	// Output:
	// 3 3
	// 4 3
	// 5 3
	// 6 3
}
