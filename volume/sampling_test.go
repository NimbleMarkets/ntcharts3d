package volume

import (
	"math"
	"slices"
	"testing"
)

// World-space linear function on a rotated grid with unequal spacing.
func rampField() Field {
	g := Grid{Size: Index{5, 5, 5}, Origin: Point{10, 20, 30}, Spacing: Point{1, 2, 3}, Axes: [3]Point{{0, 1, 0}, {-1, 0, 0}, {0, 0, 1}}}
	f := Field{Grid: g, Values: make([]float64, g.Count())}
	for i := range f.Values {
		p := f.World(f.AtIndex(i).Point())
		f.Values[i] = 4000 + p[0] + 2*p[1] + 3*p[2]
	}
	return f
}

func TestSamplePoints(t *testing.T) {
	f := rampField()
	c := f.Center()
	if c != (Point{6, 22, 36}) {
		t.Fatal(c)
	}
	p := c
	p[1] += .25
	for mode, want := range map[Interpolation]float64{Nearest: 4158, Trilinear: 4158.5} {
		s, e := f.SampleAt(p, mode)
		if e != nil || !s.Valid || s.Value != want {
			t.Fatal(s, e)
		}
		batch, e := f.SamplePoints([]Point{p, {}, c}, mode)
		if e != nil || batch[0] != s || batch[1].Valid || batch[2].Value != 4158 {
			t.Fatal(batch, e)
		}
	}
	// Zero-weight neighbours never invalidate an exact grid sample.
	f.Values[f.Offset(Index{3, 2, 2})] = math.NaN()
	s, _ := f.SamplePoints([]Point{c, p}, Trilinear)
	if !s[0].Valid || s[1].Valid {
		t.Fatal(s)
	}
	line, e := f.Profile(c, p, 2)
	if e != nil || line[0] != s[0] || line[1].Valid || line[1].Distance != .25 {
		t.Fatal(line, e)
	}
}

func TestPatchAndStatistics(t *testing.T) {
	f := rampField()
	p, start, e := f.Patch(f.Origin, Index{3, 3, 3})
	if e != nil || start != (Index{-1, -1, -1}) || p.Center() != f.Origin || p.Valid[0] != 0 || p.Valid[13] != 1 || p.Values[13] != f.Values[0] {
		t.Fatal(p, start, e)
	}
	p.Values[13] = 0
	if f.Values[0] == 0 {
		t.Fatal("patch aliases input")
	}
	a, e := f.BoxStatistics(f.Center(), Point{4, 2, 6})
	if e != nil || a.Count != 27 || a.Volume != 162 || math.Abs(a.Mean-4158) > 1e-9 {
		t.Fatal(a, e)
	}
	if _, e = f.BoxStatistics(Point{}, Point{1, 1, 1}); e != ErrEmpty {
		t.Fatal(e)
	}
	original := slices.Clone(f.Values)
	mask := make(Mask, len(f.Values))
	mask[0] = 1
	mask[1] = 1
	mask[2] = 1
	f.Valid = slices.Clone(mask)
	f.Valid[2] = 0
	vals, n, e := f.Percentiles(mask, []float64{100, 25, 0, 50})
	if e != nil || n != 2 || !slices.Equal(vals, []float64{4142, 4140.5, 4140, 4141}) || !slices.Equal(original, f.Values) {
		t.Fatal(vals, n, e)
	}
	clear(mask)
	if _, _, e = f.Percentiles(mask, []float64{50}); e != ErrEmpty {
		t.Fatal(e)
	}
}

func TestGradientAndShells(t *testing.T) {
	f := rampField()
	g, m, e := f.Gradient(f.Center(), 1)
	if e != nil || !m.Valid || math.Abs(m.Value-math.Sqrt(14)) > 1e-8 {
		t.Fatal(g, m, e)
	}
	for i, d := range g {
		if !d.Valid || math.Abs(d.Value-float64(i+1)) > 1e-8 {
			t.Fatal(g)
		}
	}
	c := f.Center()
	c[2] = 30
	g, m, e = f.Gradient(c, 1)
	if e != nil || m.Valid || !g[0].Valid || !g[1].Valid || g[2].Valid {
		t.Fatal(g, m, e)
	}
	shells, e := f.RadialProfile(f.Center(), 2, 2)
	if e != nil || shells[0] != (Bin{4158, 1}) || shells[1] != (Bin{4158, 6}) {
		t.Fatal(shells, e)
	}
}

func TestPlaneAndSlab(t *testing.T) {
	f := rampField()
	p, e := NewPlane(f.Center(), Point{2, 0, 0}, Point{0, 4, 0}, 3, 3, 1)
	if e != nil || p.World(1, 1) != f.Center() || p.Normal() != (Point{0, 0, 1}) {
		t.Fatal(p, e)
	}
	section, e := f.Reslice(p)
	if e != nil || section[0].Value != 4155 || section[8].Value != 4161 {
		t.Fatal(section, e)
	}
	for y := range p.Height {
		row, e := f.PlaneRow(p, y)
		if e != nil {
			t.Fatal(e)
		}
		for x, s := range row {
			if !s.Valid || s.Value != section[y*p.Width+x].Value || s.Distance != float64(x) {
				t.Fatal(s)
			}
		}
	}
	for method, want := range map[Reduction]float64{Mean: 4158, Maximum: 4167, Minimum: 4149} {
		slab, e := f.Slab(p, 6, 3, method)
		if e != nil || slab[4] != (Bin{want, 3}) {
			t.Fatal(method, slab, e)
		}
	}
	f.Valid = make(Mask, len(f.Values))
	f.Valid[f.Offset(Index{2, 2, 1})] = 1
	slab, e := f.Slab(p, 6, 3, Mean)
	if e != nil || slab[4] != (Bin{4149, 1}) || slab[0].Count != 0 {
		t.Fatal(slab, e)
	}
}

func TestOrthogonalAndSlicePlanes(t *testing.T) {
	f := rampField()
	planes, e := f.OrthogonalPlanes(f.Center(), 4, 5)
	if e != nil {
		t.Fatal(e)
	}
	for i, p := range planes {
		if p.World(2, 2) != f.Center() {
			t.Fatal(p)
		}
		row, e := f.PlaneRow(p, 2)
		if e != nil || row[2].Value != 4158 {
			t.Fatal(row, e)
		}
		if i > 0 && p.Down != (Point{0, 0, -1}) {
			t.Fatal(p)
		}
	}
	p, e := f.SlicePlane(3, 10)
	// Spans of 4 and 8 between centres: 9 steps down, and 4.5 across rounds to 5.
	if e != nil || p.Width != 6 || p.Height != 10 || !closePoint(p.Origin, f.World(Point{0, 0, 3})) || !closePoint(p.World(5, 9), f.World(Point{4, 4, 3})) {
		t.Fatal(p, e)
	}
	single := field()
	single.Size = Index{1, 1, 1}
	single.Values = single.Values[:1]
	p, e = single.SlicePlane(0, 8)
	if e != nil || p.World(1, 7) != single.Origin {
		t.Fatal(p, e)
	}
	row, e := single.PlaneRow(p, 0)
	if e != nil || !row[0].Valid || row[0].Value != -4 {
		t.Fatal(row, e)
	}
}

func TestMaskAndBrickGeometry(t *testing.T) {
	f := rampField()
	labels := make(Mask, len(f.Values))
	for i := range labels {
		labels[i] = 1
	}
	edge, e := f.SliceOutline(labels, 1)
	if e != nil || edge[0] != 1 || edge[12] != 0 || labels[37] != 1 {
		t.Fatal(edge, e)
	}
	if f.ProjectedSpan(Point{1, 0, 0}) != 10 || f.ProjectedSpan(Point{0, -1, 0}) != 5 {
		t.Fatal("projected spans")
	}
	for _, sign := range []float64{1, -1} {
		var starts []int
		err := f.BricksBackToFront(t.Context(), 50, 1, 5, Point{0, 0, sign}, func(b Brick) error {
			starts = append(starts, b.Start[2])
			if b.Origin != f.World(b.Start.Point()) || b.Count() > 50 {
				t.Fatal(b)
			}
			return nil
		})
		want := []int{3, 1, 0}
		if sign < 0 {
			want = []int{0, 2, 4}
		}
		if err != nil || !slices.Equal(starts, want) {
			t.Fatal(starts, err)
		}
	}
}

func TestRejectInvalidSampling(t *testing.T) {
	f := field()
	p, _ := NewPlane(f.Center(), Point{1, 0, 0}, Point{0, 1, 0}, 3, 3, 1)
	_, a := f.SampleAt(Point{math.NaN(), 0, 0}, Nearest)
	_, b := f.SamplePoints([]Point{{}}, Interpolation(9))
	_, _, c := f.Patch(f.Origin, Index{math.MaxInt, 3, 3})
	_, _, d := f.Patch(f.Origin, Index{2, 1, 1})
	_, e := NewPlane(f.Origin, Point{0, 1, 0}, Point{0, 1, 0}, 2, 2, 1)
	_, g := f.Slab(p, 1, math.MaxInt, Minimum)
	_, h := f.Slab(p, 1, 2, "median")
	_, i := f.RadialProfile(f.Origin, math.Inf(1), 1)
	_, _, j := f.Percentiles(nil, []float64{math.NaN()})
	_, _, k := f.Gradient(f.Origin, 0)
	_, l := f.SliceOutline(nil, 0)
	_, m := f.Reslice(Plane{Width: math.MaxInt, Height: 2})
	for n, err := range []error{a, b, c, d, e, g, h, i, j, k, l, m} {
		if err != ErrInvalid {
			t.Errorf("case %d got %v", n, err)
		}
	}
}

func closePoint(a, b Point) bool {
	for i := range a {
		if math.Abs(a[i]-b[i]) > 1e-10 {
			return false
		}
	}
	return true
}

// Invalid inputs should fail without allocating a volume-sized output.
func FuzzSection(f *testing.F) {
	f.Add(3, 5, 3, 1., 2.)
	f.Add(0, -1, 0, math.NaN(), 0.)
	f.Fuzz(func(t *testing.T, w, h, n int, angle, pixel float64) {
		data := field()
		s, c := math.Sincos(angle)
		p, e := NewPlane(data.Center(), Point{c, s, 0}, Point{-s, c, 0}, w, h, pixel)
		if e != nil {
			return
		}
		if w < 1 || h < 1 || w > MaxSamples/h {
			t.Fatal("unbounded plane")
		}
		if w > 16 || h > 16 || n > 16 {
			return
		}
		bins, e := data.Slab(p, 1, n, Mean)
		if e != nil {
			return
		}
		if len(bins) != w*h {
			t.Fatal("invalid shape")
		}
		for _, b := range bins {
			if b.Count < 0 || b.Count > n || !finite(b.Value) {
				t.Fatal(b)
			}
		}
	})
}
