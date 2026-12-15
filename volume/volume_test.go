package volume

import (
	"context"
	"math"
	"slices"
	"testing"
)

func field() Field {
	g := Grid{Size: Index{3, 2, 2}, Spacing: Point{.5, 2, 4}, Origin: Point{5, -3, 20}, Axes: [3]Point{{0, 1, 0}, {-1, 0, 0}, {0, 0, 1}}}
	return Field{g, []float64{-4, -3, 4095, 1, 2, 4094, 1, 2, -1, -3, 3, 65535}, nil}
}
func TestAnalyze(t *testing.T) {
	f := field()
	bins, e := f.Histogram(nil, -4, 65535, 2)
	if e != nil || !slices.Equal(bins, []int{11, 1}) {
		t.Fatal(bins, e)
	}
	m, _ := f.Threshold(4094, 4095)
	s, e := f.Statistics(m)
	if e != nil || s != (Stats{2, 4094.5, .5, 4094, 4095, 8}) {
		t.Fatal(s, e)
	}
	b, _ := f.Histogram(m, 4094, 4095, 2)
	if !slices.Equal(b, []int{1, 1}) {
		t.Fatal(b)
	}
	for axis, want := range [][]float64{{4095, 4094, 2, 65535}, {1, 2, 4095, 1, 3, 65535}, {1, 2, 4095, 1, 3, 65535}} {
		got, e := f.MIP(axis, nil)
		if e != nil || !slices.Equal(got, want) {
			t.Fatal(axis, got)
		}
	}
	line, e := f.Profile(f.Origin, f.World(Point{1, 0, 0}), 3)
	if e != nil || line[1] != (Sample{.25, -3.5, true}) {
		t.Fatal(line, e)
	}
	f.Valid = m
	if _, e = f.Statistics(make(Mask, 12)); e != ErrEmpty {
		t.Fatal(e)
	}
	a, _ := f.MIP(2, nil)
	if !math.IsNaN(a[0]) || a[2] != 4095 {
		t.Fatal(a)
	}
}
func TestSegment(t *testing.T) {
	f := field()
	f.Values[10] = -1
	m, _ := f.Threshold(1, 3)
	labels, n, e := f.Components(m)
	if e != nil || n != 2 || labels[3] != 1 || labels[6] != 2 || labels[10] != 0 {
		t.Fatal(labels, n, e)
	}
	grown, e := f.Grow(Index{0, 0, 1}, 1, 3)
	if e != nil || grown[6] != 1 || grown[3] != 0 {
		t.Fatal(grown, e)
	}
	c := f.World(Point{1, 0, 0})
	a, _ := f.Brush(nil, c, .6, false)
	if !slices.Equal(a, Mask{1, 1, 1, 0, 0, 0, 0, 0, 0, 0, 0, 0}) {
		t.Fatal(a)
	}
	b, _ := f.Brush(a, c, .25, true)
	if a[1] != 1 || b[1] != 0 {
		t.Fatal(a, b)
	}
	sm, _ := f.Smooth(b)
	if sm[1] != 1 {
		t.Fatal(sm)
	}
	g := f.Grid
	g.Origin = c
	mapped, _ := Resample(g, a, f.Grid)
	if mapped[0] != 0 || mapped[1] != 1 {
		t.Fatal(mapped)
	}
}
func TestBricks(t *testing.T) {
	f := field()
	seen := make([]int, 12)
	err := f.Bricks(t.Context(), 8, 4, 16, func(b Brick) error {
		if b.Count() > 2 || b.Origin != f.World(b.Start.Point()) {
			t.Fatal(b)
		}
		for i := range b.Count() {
			seen[f.Nearest(b.World(b.AtIndex(i).Point()))]++
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, x := range seen {
		if x != 1 {
			t.Fatal(seen)
		}
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if f.Bricks(ctx, 24, 4, 2, func(Brick) error { panic("called") }) != context.Canceled {
		t.Fatal("cancellation")
	}
}

func TestRegistration(t *testing.T) {
	f := field()
	r := Registration{From: Landmarks{{0, 0, 0}, {1, 0, 0}, {0, 1, 0}}, To: Landmarks{{1, 2, 3}, {1, 3, 3}, {0, 2, 3}}}
	g, e := r.Map(f.Grid)
	if e != nil || g.Origin != (Point{4, 7, 23}) || g.Spacing != f.Spacing || g.Axes[0] != (Point{-1, 0, 0}) {
		t.Fatal(g, e)
	}
	r.From, r.To = r.To, r.From
	if back, e := r.Map(g); e != nil || back != f.Grid {
		t.Fatal(back, e)
	}
	r.To[1][0] = 2
	if _, err := r.Map(g); err == nil {
		t.Fatal("non-rigid")
	}
	r.To[2] = r.To[0]
	if _, err := r.Map(g); err == nil {
		t.Fatal("collinear")
	}
}
