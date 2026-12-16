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

// Map transforms grid placement without resampling. It applies the rotation
// and translation that bring the From landmarks closest to the To landmarks,
// by least squares, so no landmark is favoured and their order does not
// matter. Landmarks that already correspond exactly are mapped exactly. No
// scaling, reflection or deformation is applied, and the fit is refused when
// any landmark is left farther than Tolerance from its target.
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
	// First the rotation that carries one landmark frame onto the other,
	// pivoting on the first landmark. Keep this map if it fits exactly.
	var rot [3]Point // rows: rot[j] gives output component j
	for i, u := range a {
		for j := range rot {
			for k := range u {
				rot[j][k] += b[i][j] * u[k]
			}
		}
	}
	from, to := r.From[0], r.To[0]
	worst := func() float64 {
		var w float64
		for j, p := range r.From {
			d := sub(place(rot, from, to, p), r.To[j])
			w = max(w, math.Hypot(d[0], math.Hypot(d[1], d[2])))
		}
		return w
	}
	if worst() != 0 {
		// Otherwise fit all three: rotate about the centroids.
		if rot, from, to, e = r.fit(); e != nil {
			return Grid{}, e
		}
	}
	// Allow roundoff in the landmarks' units, even for very small grids.
	var scale float64
	for i, p := range r.From {
		for j, x := range p {
			scale = max(scale, math.Abs(x), math.Abs(r.To[i][j]))
		}
	}
	slack := 16 * 0x1p-52 * scale
	if residual := worst(); !finite(residual) || residual > r.Tolerance+slack {
		return Grid{}, ErrInvalid
	}
	g.Origin = place(rot, from, to, g.Origin)
	for j, p := range g.Axes {
		g.Axes[j] = place(rot, Point{}, Point{}, p)
	}
	if g.Count() == 0 {
		return Grid{}, ErrInvalid
	}
	return g, nil
}

// place rotates p about from and moves from onto to.
func place(rot [3]Point, from, to, p Point) Point {
	p = sub(p, from)
	for j := range to {
		to[j] += dot(rot[j], p)
	}
	return to
}

// fit returns the least-squares rotation of From onto To, and the centroids
// it turns about and lands on (Horn's closed form with unit quaternions).
func (r Registration) fit() (rot [3]Point, from, to Point, err error) {
	for i := range r.From {
		for k := range from {
			from[k] += r.From[i][k] / 3
			to[k] += r.To[i][k] / 3
		}
	}
	// Only directions matter to the rotation, so work at unit scale: the
	// products below would overflow or vanish for very large or small units.
	var scale float64
	var p, q Landmarks
	for i := range r.From {
		p[i], q[i] = sub(r.From[i], from), sub(r.To[i], to)
		for k := range from {
			scale = max(scale, math.Abs(p[i][k]), math.Abs(q[i][k]))
		}
	}
	if !finite(scale) || scale == 0 {
		return rot, from, to, ErrInvalid
	}
	var s [3][3]float64 // s[j][k] sums From component j times To component k
	for i := range p {
		for j := range 3 {
			for k := range 3 {
				s[j][k] += p[i][j] / scale * (q[i][k] / scale)
			}
		}
	}
	n := [4][4]float64{
		{s[0][0] + s[1][1] + s[2][2], s[1][2] - s[2][1], s[2][0] - s[0][2], s[0][1] - s[1][0]},
		{0, s[0][0] - s[1][1] - s[2][2], s[0][1] + s[1][0], s[2][0] + s[0][2]},
		{0, 0, -s[0][0] + s[1][1] - s[2][2], s[1][2] + s[2][1]},
		{0, 0, 0, -s[0][0] - s[1][1] + s[2][2]},
	}
	for j := range n {
		for k := range j {
			n[j][k] = n[k][j]
		}
	}
	w, x, y, z := principal(n)
	rot = [3]Point{
		{w*w + x*x - y*y - z*z, 2 * (x*y - w*z), 2 * (x*z + w*y)},
		{2 * (x*y + w*z), w*w - x*x + y*y - z*z, 2 * (y*z - w*x)},
		{2 * (x*z - w*y), 2 * (y*z + w*x), w*w - x*x - y*y + z*z},
	}
	return rot, from, to, nil
}

// principal returns the unit eigenvector of a symmetric matrix that belongs
// to its largest eigenvalue, by Jacobi rotations.
func principal(a [4][4]float64) (w, x, y, z float64) {
	var v [4][4]float64
	for i := range v {
		v[i][i] = 1
	}
	for range 64 {
		var off float64
		for i := range a {
			for j := i + 1; j < 4; j++ {
				off += a[i][j] * a[i][j]
			}
		}
		if off < 1e-30 {
			break
		}
		for i := range 4 {
			for j := i + 1; j < 4; j++ {
				if a[i][j] == 0 {
					continue
				}
				theta := (a[j][j] - a[i][i]) / (2 * a[i][j])
				t := 1 / (math.Abs(theta) + math.Sqrt(theta*theta+1))
				if theta < 0 {
					t = -t
				}
				c := 1 / math.Sqrt(t*t+1)
				s := t * c
				for k := range 4 { // columns i and j
					a[k][i], a[k][j] = c*a[k][i]-s*a[k][j], s*a[k][i]+c*a[k][j]
					v[k][i], v[k][j] = c*v[k][i]-s*v[k][j], s*v[k][i]+c*v[k][j]
				}
				for k := range 4 { // rows i and j
					a[i][k], a[j][k] = c*a[i][k]-s*a[j][k], s*a[i][k]+c*a[j][k]
				}
			}
		}
	}
	best := 0
	for i := 1; i < 4; i++ {
		if a[i][i] > a[best][best] {
			best = i
		}
	}
	w, x, y, z = v[0][best], v[1][best], v[2][best], v[3][best]
	norm := math.Sqrt(w*w + x*x + y*y + z*z)
	return w / norm, x / norm, y / norm, z / norm
}
