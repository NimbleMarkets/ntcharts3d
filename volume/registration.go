package volume

import "math"

// Landmarks are three ordered non-collinear points in world coordinates.
type Landmarks [3]Point

// Registration maps From landmarks into To coordinates. Tolerance is the
// maximum allowed residual distance at any landmark in world units.
type Registration struct {
	From      Landmarks `json:"from_mm"`
	To        Landmarks `json:"to_mm"`
	Tolerance float64   `json:"tolerance_mm"`
}

func sub(a, b Point) Point { return Point{a[0] - b[0], a[1] - b[1], a[2] - b[2]} }
func cross(a, b Point) Point {
	return Point{a[1]*b[2] - a[2]*b[1], a[2]*b[0] - a[0]*b[2], a[0]*b[1] - a[1]*b[0]}
}
func (l Landmarks) basis() ([3]Point, error) {
	var axes [3]Point
	// Offsets are lengths in the caller's unit, so any nonzero one will do.
	x, e := sub(l[1], l[0]).Unit()
	if e != nil {
		return axes, e
	}
	y, e := sub(l[2], l[0]).Unit()
	if e != nil {
		return axes, e
	}
	// The sine of the angle between two directions has no unit: below this
	// the landmarks are too nearly in line to orient a plane.
	z := cross(x, y)
	if math.Sqrt(dot(z, z)) < 1e-8 {
		return axes, ErrInvalid
	}
	z, e = z.Unit()
	if e != nil {
		return axes, e
	}
	return [3]Point{x, cross(z, x), z}, nil
}

// Map transforms grid placement without resampling. The first point anchors
// translation, the second defines an axis, and the third orients the plane.
// No scaling, reflection or deformation is applied.
func (r Registration) Map(g Grid) (Grid, error) {
	if g.Count() == 0 || !finite(r.Tolerance) || r.Tolerance < 0 {
		return Grid{}, ErrInvalid
	}
	a, e := r.From.basis()
	if e != nil {
		return Grid{}, e
	}
	b, e := r.To.basis()
	if e != nil {
		return Grid{}, e
	}
	rotate := func(p Point) Point {
		var q Point
		for i, u := range a {
			d := dot(u, p)
			for j, x := range b[i] {
				q[j] += d * x
			}
		}
		return q
	}
	transform := func(p Point) Point {
		q := rotate(sub(p, r.From[0]))
		for j := range q {
			q[j] += r.To[0][j]
		}
		return q
	}
	for j, p := range r.From {
		d := sub(transform(p), r.To[j])
		if !(math.Sqrt(dot(d, d)) <= r.Tolerance+1e-9) {
			return Grid{}, ErrInvalid
		}
	}
	g.Origin = transform(g.Origin)
	for j, p := range g.Axes {
		g.Axes[j] = rotate(p)
	}
	if g.Count() == 0 {
		return Grid{}, ErrInvalid
	}
	return g, nil
}
