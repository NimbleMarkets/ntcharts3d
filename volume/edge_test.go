package volume

import (
	"math"
	"slices"
	"testing"
)

// unitGrid has identity axes, unit spacing and its first centre at the origin.
func unitGrid(size Index) Grid {
	return Grid{Size: size, Spacing: Point{1, 1, 1}, Axes: [3]Point{{1, 0, 0}, {0, 1, 0}, {0, 0, 1}}}
}

func TestSlicePlaneKeepsPixelsSquare(t *testing.T) {
	g := unitGrid(Index{2, 10, 1})
	p, e := g.SlicePlane(0, 100)
	if e != nil || p.Height != 100 {
		t.Fatal(p, e)
	}
	if math.Abs(p.Spacing[0]-p.Spacing[1]) > 1e-12 {
		t.Fatalf("isotropic slice has %g by %g pixels", p.Spacing[0], p.Spacing[1])
	}
	if !closePoint(p.Origin, g.World(Point{})) || !closePoint(p.World(p.Width-1, p.Height-1), g.World(Point{1, 9, 0})) {
		t.Fatalf("corners %v and %v miss the first and last centres", p.Origin, p.World(p.Width-1, p.Height-1))
	}
	// Whatever the edge, rounding to whole pixels is the only distortion.
	for edge := 2; edge < 200; edge++ {
		p, e := g.SlicePlane(0, edge)
		if e != nil || max(p.Width, p.Height) != edge {
			t.Fatal(edge, p, e)
		}
		if p.Width > 1 && math.Abs(p.Spacing[0]/p.Spacing[1]-1) > .5/float64(p.Width-1)+1e-12 {
			t.Fatalf("edge %d: %d by %d samples with %g by %g pixels", edge, p.Width, p.Height, p.Spacing[0], p.Spacing[1])
		}
	}
	// One output sample sits at the centre and has no step.
	p, e = g.SlicePlane(0, 1)
	if e != nil || p.Width != 1 || p.Height != 1 || p.Origin != g.Center() || p.Spacing != [2]float64{} {
		t.Fatal(p, e)
	}
	// A singleton axis is repeated across the width its voxel takes up.
	p, e = unitGrid(Index{1, 10, 1}).SlicePlane(0, 100)
	if e != nil || p.Width != 11 || p.Height != 100 || p.Spacing[0] != 0 || !closePoint(p.World(10, 0), Point{}) {
		t.Fatal(p, e)
	}
	wide := unitGrid(Index{1, 10, 1})
	wide.Spacing[0] = 100
	p, e = wide.SlicePlane(0, 100)
	if e != nil || p.Width != 100 || p.Height != 10 || p.World(99, 9) != (Point{0, 9, 0}) {
		t.Fatal(p, e)
	}
}

func TestBinBoundariesBelongToTheOuterBin(t *testing.T) {
	f := Field{Grid: unitGrid(Index{50, 1, 1}), Values: make([]float64, 50)}
	for i := range f.Values {
		f.Values[i] = float64(i)
	}
	want := make([]int, 49)
	for i := range want {
		want[i] = 1
	}
	want[48] = 2 // the inclusive upper endpoint
	bins, e := f.Histogram(nil, 0, 49, 49)
	if e != nil || !slices.Equal(bins, want) {
		t.Fatal(bins, e)
	}
	shells, e := f.RadialProfile(Point{}, 49, 49)
	if e != nil {
		t.Fatal(e)
	}
	for i, b := range shells {
		if b.Count != want[i] {
			t.Fatalf("shell %d holds %d centres, want %d", i, b.Count, want[i])
		}
	}
	// A range too wide to scale by the bin count still bins in order.
	wide := Field{Grid: unitGrid(Index{3, 1, 1}), Values: []float64{-8e307, 0, 8e307}}
	bins, e = wide.Histogram(nil, -8e307, 8e307, 4)
	if e != nil || !slices.Equal(bins, []int{1, 0, 1, 1}) {
		t.Fatal(bins, e)
	}
}

func TestBrushErasesInvalidVoxels(t *testing.T) {
	f := Field{Grid: unitGrid(Index{3, 1, 1}), Values: []float64{1, math.NaN(), 3}, Valid: Mask{1, 1, 0}}
	m, e := f.Brush(Mask{1, 1, 1}, Point{1, 0, 0}, 5, true)
	if e != nil || !slices.Equal(m, Mask{0, 0, 0}) {
		t.Fatal(m, e)
	}
	// Painting still leaves voxels without data alone.
	m, e = f.Brush(nil, Point{1, 0, 0}, 5, false)
	if e != nil || !slices.Equal(m, Mask{1, 0, 0}) {
		t.Fatal(m, e)
	}
}

func TestWideFiniteRanges(t *testing.T) {
	f := Field{Grid: unitGrid(Index{2, 1, 1}), Values: []float64{-1e308, 1e308}}
	bins, err := f.RadialProfile(f.Center(), 1, 1)
	if err != nil || bins[0] != (Bin{Count: 2, Value: 0}) {
		t.Fatal(bins, err)
	}
	got, n, e := f.Percentiles(nil, []float64{0, 50, 100})
	if e != nil || n != 2 || !slices.Equal(got, []float64{-1e308, 0, 1e308}) {
		t.Fatal(got, n, e)
	}
	// Three finite derivatives whose magnitude is not: no valid sample is infinite.
	g := unitGrid(Index{3, 3, 3})
	g.Spacing = Point{.5, .5, .5}
	steep := Field{Grid: g, Values: make([]float64, 27)}
	for i := range steep.Values {
		p := g.AtIndex(i)
		steep.Values[i] = .55e308 * float64(p[0]+p[1]+p[2]-3)
	}
	parts, mag, e := steep.Gradient(g.Center(), .125)
	if e != ErrInvalid || mag.Valid || parts != ([3]Sample{}) {
		t.Fatal(parts, mag, e)
	}
}

func TestNearestAtHalfCellBoundaries(t *testing.T) {
	g := unitGrid(Index{1, 1, 1})
	for _, x := range []float64{-.5, 0, math.Nextafter(.5, 0)} {
		if i := g.Nearest(Point{x, 0, 0}); i != 0 {
			t.Errorf("x = %v inside the only voxel gave %d", x, i)
		}
	}
	for _, x := range []float64{math.Nextafter(-.5, -1), .5} {
		if i := g.Nearest(Point{x, 0, 0}); i != -1 {
			t.Errorf("x = %v outside the only voxel gave %d", x, i)
		}
	}
	f := Field{Grid: g, Values: []float64{7}}
	if s, e := f.SampleAt(Point{math.Nextafter(.5, 0), 0, 0}, Nearest); e != nil || s != (Sample{Value: 7, Valid: true}) {
		t.Fatal(s, e)
	}
	if i := (Grid{}).Nearest(Point{}); i != -1 {
		t.Fatalf("a grid without samples gave %d", i)
	}
	if i := (Grid{Size: Index{2, 2, 2}, Spacing: Point{1, 1, 1}}).Nearest(Point{5, 5, 5}); i != -1 {
		t.Fatalf("a grid without axes gave %d", i)
	}
}

func TestPlaneChecksEveryCorner(t *testing.T) {
	// The top-right corner overflows though the bottom-right cancels back.
	r := math.Sqrt2 / 2
	p := Plane{Width: 1000, Height: 1000, Origin: Point{1.7e308, 0, 0}, Right: Point{r, r, 0}, Down: Point{-r, r, 0}, Spacing: [2]float64{1e305, 1e305}}
	if validPoint(p.World(p.Width-1, 0)) || !validPoint(p.World(p.Width-1, p.Height-1)) {
		t.Fatal("the plane does not overflow at one corner only")
	}
	f := field()
	if _, e := f.Reslice(p); e != ErrInvalid {
		t.Fatal(e)
	}
	if _, e := f.PlaneRow(p, 1); e != ErrInvalid {
		t.Fatal(e)
	}
}

func TestSmoothWithExtremeSpacing(t *testing.T) {
	g := unitGrid(Index{1, 3, 3})
	g.Spacing = Point{1e-12, 10, 10}
	f := Field{Grid: g, Values: make([]float64, 9)}
	m := Mask{1, 1, 1, 1, 0, 1, 1, 1, 1}
	out, e := f.Smooth(m)
	if e != nil || out[4] != 1 {
		t.Fatalf("four unanimous neighbours left the centre at %d: %v", out[4], e)
	}
	// An even split keeps the voxel as it was.
	for _, own := range []uint8{0, 1} {
		out, _ = f.Smooth(Mask{0, 1, 0, 1, own, 0, 0, 0, 0})
		if out[4] != own {
			t.Fatalf("a tie changed the centre from %d: %v", own, out)
		}
	}
}

func TestWindowDiagonalAndDefaultSpan(t *testing.T) {
	if r, e := (Window{Level: 40, Width: 400}).Range(); e != nil || r != [2]float64{-160, 240} {
		t.Fatal(r, e)
	}
	for _, w := range []Window{{}, {Level: 1, Width: -2}, {Level: math.NaN(), Width: 1}, {Level: 1e308, Width: 1.7e308}} {
		if _, e := w.Range(); e != ErrInvalid {
			t.Errorf("%+v: %v", w, e)
		}
	}
	g := unitGrid(Index{2, 3, 6})
	if d := g.Diagonal(); d != 7 {
		t.Fatal(d)
	}
	// A zero span covers the diagonal, so no rotation of the grid is cut off.
	planes, e := g.OrthogonalPlanes(g.Center(), 0, 8)
	if e != nil {
		t.Fatal(e)
	}
	for _, p := range planes {
		if p.Spacing != [2]float64{1, 1} || p.Width != 8 || !closePoint(p.World(0, 0), addScaled(addScaled(g.Center(), p.Right, -3.5), p.Down, -3.5)) {
			t.Fatal(p)
		}
	}
}

func TestBricksRejectsNilContext(t *testing.T) {
	//lint:ignore SA1012 a nil context is the case under test
	if e := unitGrid(Index{2, 2, 2}).Bricks(nil, 8, 1, 2, func(Brick) error { return nil }); e != ErrInvalid { //nolint:staticcheck
		t.Fatal(e)
	}
}

// Statistics over a region must not depend on how the voxels are reached.
func TestRegionsMatchAFullScan(t *testing.T) {
	f := rampField()
	f.Values[f.Offset(Index{2, 2, 2})] = math.NaN()
	for _, c := range []Point{f.Center(), f.Origin, f.World(Point{4, 4, 4}), f.World(Point{-3, 2, 9}), {6.3, 21.1, 35.2}} {
		for _, size := range []Point{{.1, .1, .1}, {2, 4, 6}, {3.5, 1, 9}, {100, 100, 100}} {
			var want Stats
			var sum float64
			for i, x := range f.Values {
				q := f.World(f.AtIndex(i).Point())
				if !finite(x) || math.Abs(q[0]-c[0]) > size[0]/2 || math.Abs(q[1]-c[1]) > size[1]/2 || math.Abs(q[2]-c[2]) > size[2]/2 {
					continue
				}
				if want.Count == 0 {
					want.Min, want.Max = x, x
				}
				want.Count++
				want.Min, want.Max = min(want.Min, x), max(want.Max, x)
				delta := x - want.Mean
				want.Mean += delta / float64(want.Count)
				sum += delta * (x - want.Mean)
			}
			got, e := f.BoxStatistics(c, size)
			if want.Count == 0 {
				if e != ErrEmpty {
					t.Fatalf("box %v at %v: %v", size, c, e)
				}
				continue
			}
			want.StdDev = math.Sqrt(sum / float64(want.Count))
			want.Volume = float64(want.Count) * 6
			if e != nil || got != want {
				t.Fatalf("box %v at %v: got %+v, want %+v (%v)", size, c, got, want, e)
			}
		}
		for _, radius := range []float64{.5, 2.5, 7, 1000} {
			want := make([]Bin, 4)
			for i, x := range f.Values {
				q := sub(f.World(f.AtIndex(i).Point()), c)
				d := math.Hypot(q[0], math.Hypot(q[1], q[2]))
				if finite(x) && d <= radius {
					want[min(3, int(d*4/radius))].mean(x)
				}
			}
			got, e := f.RadialProfile(c, radius, 4)
			if e != nil || !slices.Equal(got, want) {
				t.Fatalf("radius %g at %v: got %v, want %v (%v)", radius, c, got, want, e)
			}
		}
	}
}

func TestRegistrationInAnyUnit(t *testing.T) {
	g := unitGrid(Index{2, 2, 2})
	// Landmarks a nanometre apart, expressed in metres.
	small := Registration{From: Landmarks{{}, {1e-9, 0, 0}, {0, 1e-9, 0}}, To: Landmarks{{1, 2, 3}, {1, 2 + 1e-9, 3}, {1 - 1e-9, 2, 3}}, Tolerance: 1e-15}
	got, e := small.Map(g)
	if e != nil || !closePoint(got.Origin, Point{1, 2, 3}) || !closePoint(got.Axes[0], Point{0, 1, 0}) {
		t.Fatal(got, e)
	}
	// Offsets whose squares overflow are still finite lengths.
	large := Registration{From: Landmarks{{}, {1e200, 0, 0}, {0, 1e200, 0}}, To: Landmarks{{}, {0, 1e200, 0}, {-1e200, 0, 0}}, Tolerance: 1e190}
	got, e = large.Map(g)
	if e != nil || !closePoint(got.Axes[0], Point{0, 1, 0}) {
		t.Fatal(got, e)
	}
	// Collinear landmarks are refused at any scale.
	for _, s := range []float64{1e-9, 1, 1e200} {
		line := Registration{From: Landmarks{{}, {s, 0, 0}, {2 * s, 0, 0}}, To: Landmarks{{}, {s, 0, 0}, {2 * s, 0, 0}}}
		if _, e := line.Map(g); e != ErrInvalid {
			t.Errorf("collinear landmarks at scale %g: %v", s, e)
		}
	}
}

// A renderer can keep bricks across camera moves only if every traversal
// cuts the grid the same way.
func TestBrickOrdersShareOnePartition(t *testing.T) {
	g := rampField().Grid
	collect := func(walk func(func(Brick) error) error) []Brick {
		var out []Brick
		if e := walk(func(b Brick) error { out = append(out, b); return nil }); e != nil {
			t.Fatal(e)
		}
		return out
	}
	// Steps of 2 across sizes of 5 leave a short last brick on every axis.
	forward := collect(func(visit func(Brick) error) error { return g.Bricks(t.Context(), 8, 1, 2, visit) })
	if len(forward) != 27 {
		t.Fatal(len(forward))
	}
	for _, direction := range []Point{{1, 0, 0}, {-1, 2, 0}, {.3, -.4, .5}, {-1, -1, -1}, {0, 0, 1}} {
		ordered := collect(func(visit func(Brick) error) error {
			return g.BricksBackToFront(t.Context(), 8, 1, 2, direction, visit)
		})
		if len(ordered) != len(forward) {
			t.Fatal(direction, len(ordered))
		}
		for _, b := range ordered {
			if !slices.Contains(forward, b) {
				t.Fatalf("direction %v: brick at %v of size %v is not one of the grid's bricks", direction, b.Start, b.Size)
			}
		}
		for i, a := range ordered {
			for _, b := range ordered[i+1:] {
				for k, axis := range g.Axes {
					// b is drawn after a, so on no axis may it lie farther along the rays.
					if along := dot(axis, direction); along > 0 && b.Start[k] > a.Start[k] && sameColumn(a, b, k) || along < 0 && b.Start[k] < a.Start[k] && sameColumn(a, b, k) {
						t.Fatalf("direction %v: brick %v is drawn after %v but lies behind it", direction, b.Start, a.Start)
					}
				}
			}
		}
	}
}

// sameColumn reports whether two bricks differ only along axis k.
func sameColumn(a, b Brick, k int) bool {
	for j := range a.Start {
		if j != k && a.Start[j] != b.Start[j] {
			return false
		}
	}
	return true
}

func TestRegistrationSpreadsLandmarkError(t *testing.T) {
	g := unitGrid(Index{2, 2, 2})
	from := Landmarks{{0, 0, 0}, {10, 0, 0}, {0, 10, 0}}
	to := Landmarks{{.3, 0, 0}, {10, 0, 0}, {0, 10, 0}} // the first landmark was placed 0.3 off
	// Anchoring on the first landmark would leave 0.3 at the other two.
	fit, e := Registration{From: from, To: to, Tolerance: .25}.Map(g)
	if e != nil {
		t.Fatal(e)
	}
	if _, e := (Registration{From: from, To: to, Tolerance: .15}).Map(g); e != ErrInvalid {
		t.Fatal("a residual above the tolerance was accepted:", e)
	}
	// No landmark is privileged: any order gives the same placement.
	for _, order := range [][3]int{{1, 2, 0}, {2, 0, 1}, {2, 1, 0}} {
		r := Registration{Tolerance: .25}
		for i, j := range order {
			r.From[i], r.To[i] = from[j], to[j]
		}
		got, e := r.Map(g)
		if e != nil || !closePoint(got.Origin, fit.Origin) || !closePoint(got.Axes[0], fit.Axes[0]) || !closePoint(got.Axes[2], fit.Axes[2]) {
			t.Fatalf("order %v: got %+v, want %+v (%v)", order, got, fit, e)
		}
	}
	if fit.Count() != 8 {
		t.Fatal("the fitted axes are not orthonormal")
	}
	// Landmarks flipped in y are reached by a half turn about x, not a mirror.
	turned := Registration{From: from, To: Landmarks{{0, 0, 0}, {10, 0, 0}, {0, -10, 0}}, Tolerance: 1e-3}
	got, e := turned.Map(g)
	if e != nil || !closePoint(got.Axes[2], Point{0, 0, -1}) {
		t.Fatalf("a half turn about x fits these landmarks exactly: %+v %v", got, e)
	}
	// A slightly bent copy of the same turn is fitted by the same turn.
	turned.To[2] = Point{.05, -10, .05}
	turned.Tolerance = .1
	got, e = turned.Map(g)
	if e != nil || got.Axes[2][2] > -.99 {
		t.Fatalf("the fit left the half turn: %+v %v", got, e)
	}
}

func TestRegistrationToleranceScalesWithUnits(t *testing.T) {
	g := unitGrid(Index{2, 2, 2})
	for _, scale := range []float64{1e-9, 1, 1e9} {
		r := Registration{
			From:      Landmarks{{}, {10 * scale, 0, 0}, {0, 10 * scale, 0}},
			To:        Landmarks{{.3 * scale, 0, 0}, {10 * scale, 0, 0}, {0, 10 * scale, 0}},
			Tolerance: .15 * scale,
		}
		if _, err := r.Map(g); err != ErrInvalid {
			t.Fatalf("scale %g: accepted excessive residual (%v)", scale, err)
		}
		r.Tolerance = .25 * scale
		if _, err := r.Map(g); err != nil {
			t.Fatalf("scale %g: %v", scale, err)
		}
	}
}
