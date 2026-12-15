// Package volume analyzes regularly sampled scalar fields. Coordinates refer
// to sample centres. Arrays are x-fastest, then y, then z. All distances use
// the caller's unit. Inputs are borrowed and must remain immutable.
package volume

import (
	"errors"
	"math"
)

// Point is a position or direction: x, y, z in world coordinates, or
// fractional sample coordinates along a grid's three axes.
type Point [3]float64

// Index is a sample's whole-number position along a grid's three axes.
type Index [3]int

// Grid places Size samples in world space. Origin is the centre of sample
// {0, 0, 0}. Spacing is the distance between neighbouring centres along each
// axis, above zero and at most 1e12. Axes are the world directions of the
// grid's axes and must be orthonormal.
type Grid struct {
	Size            Index
	Origin, Spacing Point
	Axes            [3]Point
}

// Field is a grid of scalar values. Values has one entry a sample, x-fastest.
// A sample is valid when its value is finite and Valid, if set, is nonzero there.
type Field struct {
	Grid
	Values []float64
	Valid  Mask // nil includes all samples
}

// Mask selects samples of a grid: nonzero is selected. It has one entry a sample.
type Mask []uint8

// ErrInvalid reports a grid, field, mask or argument that cannot be used.
var ErrInvalid = errors.New("invalid volume or selection")

// ErrEmpty reports a selection without a valid sample.
var ErrEmpty = errors.New("empty selection")

// MaxSamples is the most samples a grid, plane or slab may hold.
const MaxSamples = 64 << 20

func finite(x float64) bool  { return !math.IsNaN(x) && !math.IsInf(x, 0) }
func dot(a, b Point) float64 { return a[0]*b[0] + a[1]*b[1] + a[2]*b[2] }

// Count returns the number of samples, or zero when the grid is not usable:
// a size below one or a total above MaxSamples, an origin that is not finite,
// a spacing out of range, or axes that are not orthonormal.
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

// World maps fractional sample coordinates to a world position.
func (g Grid) World(p Point) Point {
	out := g.Origin
	for i, a := range g.Axes {
		for j := range out {
			out[j] += p[i] * g.Spacing[i] * a[j]
		}
	}
	return out
}

// Local maps a world position to fractional sample coordinates.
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

// Offset returns the position of sample p in a Values or Mask array, or -1
// when p lies outside the grid.
func (g Grid) Offset(p Index) int {
	for i, x := range p {
		if x < 0 || x >= g.Size[i] {
			return -1
		}
	}
	return (p[2]*g.Size[1]+p[1])*g.Size[0] + p[0]
}

// AtIndex is the inverse of Offset. The grid must be usable and i within
// zero to Count()-1; AtIndex does not check either.
func (g Grid) AtIndex(i int) Index {
	return Index{i % g.Size[0], i / g.Size[0] % g.Size[1], i / (g.Size[0] * g.Size[1])}
}

// Point returns the index as fractional sample coordinates.
func (p Index) Point() Point { return Point{float64(p[0]), float64(p[1]), float64(p[2])} }

// Nearest returns the array position of the sample whose cell holds the
// world point p, or -1 when p lies outside the grid or the grid is not
// usable. Each cell reaches half a spacing either side of its centre and
// owns its lower faces.
func (g Grid) Nearest(p Point) int {
	if g.Count() == 0 {
		return -1
	}
	return g.nearest(p)
}

// nearest is Nearest for a grid already known to be usable.
func (g Grid) nearest(p Point) int {
	q := g.Local(p)
	var a Index
	for i, x := range q {
		if !(x >= -.5 && x < float64(g.Size[i])-.5) {
			return -1
		}
		// Just below the upper face, x+.5 can round up to the next cell.
		a[i] = min(g.Size[i]-1, int(math.Floor(x+.5)))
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

// reach returns the inclusive index range that can hold a sample centre
// within extent, measured along each world axis, of the world point center.
// It over-covers: callers still test each centre.
func (g Grid) reach(center, extent Point) (lo, hi Index, ok bool) {
	p := g.Local(center)
	for a, axis := range g.Axes {
		var r float64
		for k, e := range extent {
			r += math.Abs(axis[k]) * e
		}
		r = r/g.Spacing[a] + 1
		first, last := math.Floor(p[a]-r), math.Ceil(p[a]+r)
		if !(first <= float64(g.Size[a]-1) && last >= 0) { // also refuses NaN
			return lo, hi, false
		}
		lo[a], hi[a] = int(max(0, first)), int(min(float64(g.Size[a]-1), last))
	}
	return lo, hi, true
}

// eachIn calls fn for the valid samples of the inclusive index range, in
// array order.
func (f Field) eachIn(lo, hi Index, fn func(Index, float64)) {
	for z := lo[2]; z <= hi[2]; z++ {
		for y := lo[1]; y <= hi[1]; y++ {
			i := (z*f.Size[1]+y)*f.Size[0] + lo[0]
			for x := lo[0]; x <= hi[0]; x, i = x+1, i+1 {
				if f.valid(i) {
					fn(Index{x, y, z}, f.Values[i])
				}
			}
		}
	}
}

// Resample copies labels by nearest centre. Both grids must share a world frame.
func Resample(src Grid, m Mask, dst Grid) (Mask, error) {
	if src.Count() == 0 || src.Count() != len(m) || dst.Count() == 0 {
		return nil, ErrInvalid
	}
	out := make(Mask, dst.Count())
	for i := range out {
		if j := src.nearest(dst.World(dst.AtIndex(i).Point())); j >= 0 {
			out[i] = m[j]
		}
	}
	return out, nil
}
