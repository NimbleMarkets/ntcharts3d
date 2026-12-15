// Package volume analyzes regularly sampled scalar fields. Coordinates refer
// to sample centres. Arrays are x-fastest, then y, then z. All distances use
// the caller's unit. Inputs are borrowed and must remain immutable.
package volume

import (
	"errors"
	"math"
)

type Point [3]float64
type Index [3]int
type Grid struct {
	Size            Index
	Origin, Spacing Point
	Axes            [3]Point
}
type Field struct {
	Grid
	Values []float64
	Valid  Mask // nil includes all samples
}
type Mask []uint8

var ErrInvalid = errors.New("invalid volume or selection")
var ErrEmpty = errors.New("empty selection")

const MaxSamples = 64 << 20

func finite(x float64) bool  { return !math.IsNaN(x) && !math.IsInf(x, 0) }
func dot(a, b Point) float64 { return a[0]*b[0] + a[1]*b[1] + a[2]*b[2] }
func (g Grid) Count() int {
	n := 1
	for i, d := range g.Size {
		if d < 1 || d > MaxSamples/n || !finite(g.Origin[i]) || !(g.Spacing[i] > 0 && g.Spacing[i] <= 1e12) {
			return 0
		}
		for j := 0; j <= i; j++ {
			want := 0.
			if i == j {
				want = 1
			}
			if !(math.Abs(dot(g.Axes[i], g.Axes[j])-want) < 1e-6) {
				return 0
			}
		}
		n *= d
	}
	return n
}
func (g Grid) World(p Point) Point {
	out := g.Origin
	for i, a := range g.Axes {
		for j := range out {
			out[j] += p[i] * g.Spacing[i] * a[j]
		}
	}
	return out
}
func (g Grid) Local(p Point) Point {
	for j := range p {
		p[j] -= g.Origin[j]
	}
	var q Point
	for i, a := range g.Axes {
		q[i] = dot(a, p) / g.Spacing[i]
	}
	return q
}
func (g Grid) Offset(p Index) int {
	for i, x := range p {
		if x < 0 || x >= g.Size[i] {
			return -1
		}
	}
	return (p[2]*g.Size[1]+p[1])*g.Size[0] + p[0]
}
func (g Grid) AtIndex(i int) Index {
	return Index{i % g.Size[0], i / g.Size[0] % g.Size[1], i / (g.Size[0] * g.Size[1])}
}
func (p Index) Point() Point { return Point{float64(p[0]), float64(p[1]), float64(p[2])} }
func (g Grid) Nearest(p Point) int {
	q := g.Local(p)
	var a Index
	for i, x := range q {
		if !(x >= -.5 && x < float64(g.Size[i])-.5) {
			return -1
		}
		a[i] = int(math.Floor(x + .5))
	}
	return g.Offset(a)
}
func (f Field) check(m Mask) error {
	n := f.Count()
	if n == 0 || len(f.Values) != n || f.Valid != nil && len(f.Valid) != n || m != nil && len(m) != n {
		return ErrInvalid
	}
	return nil
}
func (f Field) valid(i int) bool { return (f.Valid == nil || f.Valid[i] != 0) && finite(f.Values[i]) }
func (f Field) each(m Mask, fn func(int, float64)) error {
	if err := f.check(m); err != nil {
		return err
	}
	for i, x := range f.Values {
		if (m == nil || m[i] != 0) && f.valid(i) {
			fn(i, x)
		}
	}
	return nil
}

// Resample copies labels by nearest centre. Both grids must share a world frame.
func Resample(src Grid, m Mask, dst Grid) (Mask, error) {
	if src.Count() == 0 || src.Count() != len(m) || dst.Count() == 0 {
		return nil, ErrInvalid
	}
	out := make(Mask, dst.Count())
	for i := range out {
		if j := src.Nearest(dst.World(dst.AtIndex(i).Point())); j >= 0 {
			out[i] = m[j]
		}
	}
	return out, nil
}
