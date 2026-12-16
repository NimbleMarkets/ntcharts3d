package volume

import "math"

// Plane places a row-major array of sample centres in world space.
// Right and Down are perpendicular unit vectors. Spacing is the distance
// between adjacent columns and rows. Origin is the top-left sample centre.
type Plane struct {
	Width, Height       int
	Origin, Right, Down Point
	Spacing             [2]float64
}

func addScaled(p, dir Point, s float64) Point {
	for i := range p {
		p[i] += dir[i] * s
	}
	return p
}

// Unit returns the direction of a nonzero finite vector.
func (p Point) Unit() (Point, error) {
	n := math.Hypot(p[0], math.Hypot(p[1], p[2]))
	if !finite(n) || n == 0 {
		return Point{}, ErrInvalid
	}
	for i := range p {
		p[i] /= n
	}
	return p, nil
}

// NewPlane places a square-pixel plane at center, normalizing the axes.
func NewPlane(center, right, down Point, width, height int, pixel float64) (Plane, error) {
	r, e := right.Unit()
	if e != nil {
		return Plane{}, e
	}
	d, e := down.Unit()
	if e != nil {
		return Plane{}, e
	}
	if !(pixel > 0) {
		return Plane{}, ErrInvalid
	}
	if width < 1 || height < 1 || width > MaxSamples/height {
		return Plane{}, ErrInvalid
	}
	p := Plane{Width: width, Height: height, Right: r, Down: d, Spacing: [2]float64{pixel, pixel}}
	p.Origin = addScaled(addScaled(center, r, -float64(width-1)*pixel/2), d, -float64(height-1)*pixel/2)
	if !p.valid() {
		return Plane{}, ErrInvalid
	}
	return p, nil
}
func (p Plane) valid() bool {
	if p.Width < 1 || p.Height < 1 || p.Width > MaxSamples/p.Height || !validPoint(p.Origin) || !validPoint(p.Right) || !validPoint(p.Down) {
		return false
	}
	for _, s := range p.Spacing {
		if !finite(s) || s < 0 {
			return false
		}
	}
	// Right and Down can cancel at one far corner and not at another.
	return math.Abs(dot(p.Right, p.Right)-1) <= 1e-6 && math.Abs(dot(p.Down, p.Down)-1) <= 1e-6 && math.Abs(dot(p.Right, p.Down)) <= 1e-6 &&
		validPoint(p.World(p.Width-1, 0)) && validPoint(p.World(0, p.Height-1)) && validPoint(p.World(p.Width-1, p.Height-1))
}

// Normal follows the right-hand rule from Right to Down.
func (p Plane) Normal() Point { return cross(p.Right, p.Down) }

// Steps returns the world displacements for one column and one row.
func (p Plane) Steps() (Point, Point) {
	return addScaled(Point{}, p.Right, p.Spacing[0]), addScaled(Point{}, p.Down, p.Spacing[1])
}

// World maps a column and row to the corresponding world point.
func (p Plane) World(x, y int) Point {
	dx, dy := p.Steps()
	return addScaled(addScaled(p.Origin, dy, float64(y)), dx, float64(x))
}

// Center returns the midpoint of the sample grid.
func (g Grid) Center() Point {
	var p Point
	for i, n := range g.Size {
		p[i] = float64(n-1) / 2
	}
	return g.World(p)
}

// ProjectedSpan is the difference between the extreme dot products
// of the full voxel box with direction. Use a unit direction for length.
func (g Grid) ProjectedSpan(direction Point) float64 {
	var length float64
	for i, axis := range g.Axes {
		length += math.Abs(dot(direction, axis)) * g.Spacing[i] * float64(g.Size[i])
	}
	return length
}

// Diagonal includes the outer half cells on each side of the grid.
func (g Grid) Diagonal() float64 {
	var d float64
	for i, n := range g.Size {
		d = math.Hypot(d, float64(n)*g.Spacing[i])
	}
	return d
}

// SlicePlane fits the grid's z slice into a square of side edge, matching
// the first and last sample centres on both axes. The longer axis takes edge
// samples and the other as many as keep the pixels square, to the nearest
// whole sample. A singleton input axis is repeated with zero step across the
// width of its one voxel. An edge of one gives the slice's centre.
func (g Grid) SlicePlane(z, edge int) (Plane, error) {
	if g.Count() == 0 || z < 0 || z >= g.Size[2] || edge < 1 || edge > MaxSamples {
		return Plane{}, ErrInvalid
	}
	// Pixels are square when the steps between samples, not the samples
	// themselves, are in proportion to the spans between centres.
	var span [2]float64
	var singletonWidth float64
	for a := range span {
		span[a] = float64(g.Size[a]-1) * g.Spacing[a]
		if g.Size[a] == 1 {
			singletonWidth = max(singletonWidth, g.Spacing[a])
		}
	}
	// A singleton consumes whole pixels, while a span between centres
	// consumes one fewer interval than pixels. Fit both into the square.
	longest := max(span[0], span[1])
	steps := float64(edge - 1)
	if longest == 0 || edge > 1 && singletonWidth*steps > longest*float64(edge) {
		longest, steps = singletonWidth, float64(edge)
	}
	var size [2]int
	for a := range size {
		n := span[a]/longest*steps + 1
		if span[a] == 0 && edge > 1 {
			n = g.Spacing[a] / longest * steps
		}
		size[a] = max(1, int(math.Round(n)))
	}
	w, h := size[0], size[1]
	center := g.World(Point{float64(g.Size[0]-1) / 2, float64(g.Size[1]-1) / 2, float64(z)})
	p := Plane{Width: w, Height: h, Right: g.Axes[0], Down: g.Axes[1]}
	for a, n := range size {
		if n > 1 {
			p.Spacing[a] = span[a] / float64(n-1)
		}
	}
	dx, dy := p.Steps()
	p.Origin = addScaled(addScaled(center, dx, -float64(w-1)/2), dy, -float64(h-1)/2)
	if !p.valid() {
		return Plane{}, ErrInvalid
	}
	return p, nil
}

// OrthogonalPlanes returns world XY, XZ and YZ sections through center.
// The last two have positive Z up. A zero span uses the grid diagonal.
func (g Grid) OrthogonalPlanes(center Point, span float64, size int) ([3]Plane, error) {
	var out [3]Plane
	if g.Count() == 0 || size < 2 || size > MaxSamples/size {
		return out, ErrInvalid
	}
	if span == 0 {
		span = g.Diagonal()
	}
	x, y, z := Point{1, 0, 0}, Point{0, 1, 0}, Point{0, 0, -1}
	for i, pair := range [3][2]Point{{x, y}, {x, z}, {y, z}} {
		p, err := NewPlane(center, pair[0], pair[1], size, size, span/float64(size-1))
		if err != nil {
			return [3]Plane{}, err
		}
		out[i] = p
	}
	return out, nil
}

// PlaneRow reads just one row of a section. Distances are measured from
// the first sample in that row. This keeps large image exports bounded.
func (f Field) PlaneRow(p Plane, y int) ([]Sample, error) {
	if !p.valid() || y < 0 || y >= p.Height || f.check(nil) != nil {
		return nil, ErrInvalid
	}
	a, b := p.World(0, y), p.World(p.Width-1, y)
	length := math.Hypot(b[0]-a[0], math.Hypot(b[1]-a[1], b[2]-a[2]))
	if !finite(length) {
		return nil, ErrInvalid
	}
	out := make([]Sample, p.Width)
	f.profile(f.Local(a), f.Local(b), length, out)
	return out, nil
}

// Reduction combines valid samples along a slab normal.
type Reduction string

const (
	Mean    Reduction = "mean"
	Minimum Reduction = "min"
	Maximum Reduction = "max"
)

// Reslice interpolates the field at the plane's sample centres, row by row.
// Each Bin has count one where valid, zero for missing data.
func (f Field) Reslice(p Plane) ([]Bin, error) { return f.reduce(p, 0, 1, Mean) }

// Slab samples equally spaced planes including both faces at half the
// thickness on either side of p. The workload cannot exceed MaxSamples.
func (f Field) Slab(p Plane, thickness float64, steps int, method Reduction) ([]Bin, error) {
	if !finite(thickness) || thickness <= 0 || steps < 2 {
		return nil, ErrInvalid
	}
	return f.reduce(p, thickness, steps, method)
}
func (f Field) reduce(p Plane, thickness float64, steps int, method Reduction) ([]Bin, error) {
	if f.check(nil) != nil || !p.valid() || p.Width*p.Height > MaxSamples/steps || method != Mean && method != Minimum && method != Maximum {
		return nil, ErrInvalid
	}
	out := make([]Bin, p.Width*p.Height)
	row := make([]Sample, p.Width)
	n := p.Normal()
	for k := range steps {
		z := thickness * (float64(k)/float64(max(1, steps-1)) - .5)
		origin := addScaled(p.Origin, n, z)
		for y := range p.Height {
			a := addScaled(origin, p.Down, float64(y)*p.Spacing[1])
			b := addScaled(a, p.Right, float64(p.Width-1)*p.Spacing[0])
			f.profile(f.Local(a), f.Local(b), 0, row)
			for x, s := range row {
				if !s.Valid {
					continue
				}
				bin := &out[y*p.Width+x]
				if bin.Count == 0 {
					*bin = Bin{Value: s.Value, Count: 1}
					continue
				}
				switch method {
				case Mean:
					bin.mean(s.Value)
				case Minimum:
					bin.Value = min(bin.Value, s.Value)
					bin.Count++
				case Maximum:
					bin.Value = max(bin.Value, s.Value)
					bin.Count++
				}
			}
		}
	}
	return out, nil
}
