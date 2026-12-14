// ntcharts3d - Copyright (c) 2026 Neomantra Corp.

package ntcharts3d

import (
	"encoding/binary"
	"image/color"
	"math"
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"
	nt3dmath "nimbleterminal.dev/nt3d/math"
)

// fuzzFloats decodes little-endian float32s from raw fuzz input.
func fuzzFloats(b []byte) []float32 {
	out := make([]float32, len(b)/4)
	for i := range out {
		out[i] = math.Float32frombits(binary.LittleEndian.Uint32(b[i*4:]))
	}
	return out
}

func FuzzNumericTicks(f *testing.F) {
	f.Add(float32(0), float32(1), 5)
	f.Add(float32(-3.7), float32(1e7), 0)
	f.Add(float32(2), float32(2), 64)
	f.Add(float32(1e-30), float32(2e-30), 3)
	f.Add(float32(-math.MaxFloat32), float32(math.MaxFloat32), 2)
	f.Fuzz(func(t *testing.T, lo, hi float32, count int) {
		ticks := numericTicks(lo, hi, count, nil)
		if !validFloat(lo, hi) || lo > hi {
			if ticks != nil {
				t.Fatalf("invalid range [%v,%v] produced ticks %+v", lo, hi, ticks)
			}
			return
		}
		if len(ticks) == 0 || len(ticks) > 64 {
			t.Fatalf("[%v,%v] count %d: %d ticks", lo, hi, count, len(ticks))
		}
		for i, tick := range ticks {
			if tick.Value < lo || tick.Value > hi || tick.Label == "" {
				t.Fatalf("[%v,%v] bad tick %d: %+v", lo, hi, i, tick)
			}
			if i > 0 && tick.Value <= ticks[i-1].Value {
				t.Fatalf("[%v,%v] ticks not ascending: %+v", lo, hi, ticks)
			}
		}
	})
}

func FuzzDisplayText(f *testing.F) {
	f.Add("temperature", 8)
	f.Add("αβγ\x00\tx́", 4)
	f.Add("\xff\xfe", 1)
	f.Fuzz(func(t *testing.T, s string, limit int) {
		limit = limit % 256
		got := displayText(s, limit)
		if !utf8.ValidString(got) {
			t.Fatalf("invalid UTF-8 %q", got)
		}
		if n := utf8.RuneCountInString(got); n > max(0, limit) {
			t.Fatalf("%d runes exceeds limit %d", n, limit)
		}
		for _, r := range got {
			if unicode.IsControl(r) || unicode.Is(unicode.Mn, r) {
				t.Fatalf("unsanitized rune %U in %q", r, got)
			}
		}
	})
}

func FuzzPaletteAt(f *testing.F) {
	f.Add([]byte{1, 2, 3, 4, 5, 6, 7, 8}, .5)
	f.Add([]byte{}, 0.)
	f.Add([]byte{255, 255, 255, 255}, math.NaN())
	f.Add([]byte{1, 2, 3, 4, 5, 6, 7, 8}, math.NaN())
	f.Fuzz(func(t *testing.T, stops []byte, at float64) {
		p := make(Palette, len(stops)/4)
		for i := range p {
			p[i] = color.RGBA{stops[i*4], stops[i*4+1], stops[i*4+2], stops[i*4+3]}
		}
		p.At(at) // Must not panic, including for NaN and ±Inf.
	})
}

func fuzzBounds(v []float32) (nt3dmath.AABB, bool) {
	b := nt3dmath.AABB{
		Min: nt3dmath.Vec3{X: min(v[0], v[3]), Y: min(v[1], v[4]), Z: min(v[2], v[5])},
		Max: nt3dmath.Vec3{X: max(v[0], v[3]), Y: max(v[1], v[4]), Z: max(v[2], v[5])},
	}
	return b, validFloat(v[:6]...)
}

// nearlyInside allows float32 rounding at the clip plane.
func nearlyInside(b nt3dmath.AABB, p nt3dmath.Vec3) bool {
	lo, hi, q := components(b.Min), components(b.Max), components(p)
	for i := range 3 {
		tol := 1e-4 * max(1, float32(math.Abs(float64(lo[i]))), float32(math.Abs(float64(hi[i]))))
		if !(q[i] >= lo[i]-tol && q[i] <= hi[i]+tol) {
			return false
		}
	}
	return true
}

func FuzzClip(f *testing.F) {
	seed := func(v ...float32) []byte {
		b := make([]byte, 4*len(v))
		for i, x := range v {
			binary.LittleEndian.PutUint32(b[i*4:], math.Float32bits(x))
		}
		return b
	}
	f.Add(seed(-1, -1, -1, 1, 1, 1, -2, 0, 0, 2, 0, 0, 0, 3, 0))
	f.Add(seed(0, 0, 0, 1, 1, 1, .5, .5, .5, 5, 5, 5, -5, .5, .5))
	f.Fuzz(func(t *testing.T, raw []byte) {
		v := fuzzFloats(raw)
		if len(v) < 15 {
			return
		}
		b, ok := fuzzBounds(v)
		if !ok {
			return
		}
		pts := make([]nt3dmath.Vec3, 3)
		for i := range pts {
			pts[i] = vector([3]float32{v[6+i*3], v[7+i*3], v[8+i*3]})
			if !finiteVec(pts[i]) {
				return
			}
		}
		if a, z, ok := clipLine(Vertex{Position: pts[0]}, Vertex{Position: pts[1]}, b); ok {
			if !nearlyInside(b, a.Position) || !nearlyInside(b, z.Position) {
				t.Fatalf("clipLine left bounds %+v: %+v %+v", b, a.Position, z.Position)
			}
		}
		poly := clipTriangle(Vertex{Position: pts[0]}, Vertex{Position: pts[1]}, Vertex{Position: pts[2]}, b)
		if len(poly) > 9 {
			t.Fatalf("triangle clipped to %d vertices", len(poly))
		}
		for _, p := range poly {
			if !nearlyInside(b, p.Position) {
				t.Fatalf("clipTriangle left bounds %+v: %+v", b, p.Position)
			}
		}
	})
}

// FuzzModelRender drives arbitrary scatter and line data through validation,
// framing, and the software renderer.
func FuzzModelRender(f *testing.F) {
	f.Add([]byte{0, 0, 128, 63, 0, 0, 0, 64, 0, 0, 64, 64, 0, 0, 128, 64}, []byte{0, 0, 128, 63}, uint8(0))
	f.Add([]byte{0, 0, 192, 127, 0, 0, 128, 127}, []byte{}, uint8(3))
	f.Fuzz(func(t *testing.T, scatterRaw, linesRaw []byte, flags uint8) {
		s := fuzzFloats(scatterRaw)
		n := min(len(s)/4, 256)
		m := New(24, 8, WithRenderMode(Software), WithSharedColorDomain(flags&1 != 0))
		defer m.Close()
		if n > 0 {
			d := Scatter{X: s[:n], Y: s[n : 2*n], Z: s[2*n : 3*n]}
			if flags&2 != 0 {
				d.Size = s[3*n : 4*n]
			}
			m.SetScatter("s", d)
		}
		l := fuzzFloats(linesRaw)
		segs := min(len(l)/6, 256)
		if segs > 0 {
			d := Lines{Start: make([]nt3dmath.Vec3, segs), End: make([]nt3dmath.Vec3, segs), Width: float32(flags>>2) * 2}
			for i := range segs {
				d.Start[i] = vector([3]float32{l[i*6], l[i*6+1], l[i*6+2]})
				d.End[i] = vector([3]float32{l[i*6+3], l[i*6+4], l[i*6+5]})
			}
			m.SetLines("l", d)
		}
		if flags&4 != 0 {
			m.SetPlotAspect(nt3dmath.Vec3{X: 1, Y: 2, Z: .5})
		}
		frame := m.frame()
		if img := softwareRender(frame); img == nil {
			t.Fatal("nil image")
		}
	})
}

func fuzzFloat64s(b []byte) []float64 {
	out := make([]float64, len(b)/8)
	for i := range out {
		out[i] = math.Float64frombits(binary.LittleEndian.Uint64(b[i*8:]))
	}
	return out
}

func FuzzClipPrimitives(f *testing.F) {
	seed := func(v ...float32) []byte {
		b := make([]byte, 4*len(v))
		for i, x := range v {
			binary.LittleEndian.PutUint32(b[i*4:], math.Float32bits(x))
		}
		return b
	}
	f.Add(seed(-1, -1, -1, 1, 1, 1, -2, -.5, -.5, 1.5, 1, 1, -2, 0, 0, 2, 0, 0, 0, 1, 1, 0, .5, .5), uint16(320), uint16(180))
	f.Add(seed(0, 0, 0, 10, 10, 10, 5, 5, 5, 8, 8, 8, -5, 5, 5, 5, 5, 5, .25, .75, 0, .5, 1, 0), uint16(1), uint16(1))
	f.Fuzz(func(t *testing.T, raw []byte, wRaw, hRaw uint16) {
		v := fuzzFloats(raw)
		if len(v) < 24 {
			return
		}
		b, ok := fuzzBounds(v)
		if !ok {
			return
		}

		// clipBox
		boxMin := nt3dmath.Vec3{X: v[6], Y: v[7], Z: v[8]}
		boxSize := nt3dmath.Vec3{X: abs(v[9]), Y: abs(v[10]), Z: abs(v[11])}
		boxMax := boxMin.Add(boxSize)
		if finiteVec(boxMin) && finiteVec(boxSize) && finiteVec(boxMax) {
			if clipped, ok := clipBox(Box{Min: boxMin, Size: boxSize, Datum: 3}, b); ok {
				if clipped.Size.X < 0 || clipped.Size.Y < 0 || clipped.Size.Z < 0 {
					t.Fatalf("negative clipped box size: %+v", clipped)
				}
				if !nearlyInside(b, clipped.Min) || !nearlyInside(b, clipped.Min.Add(clipped.Size)) {
					t.Fatalf("clipBox left bounds %+v: %+v", b, clipped)
				}
			}
		}

		// clipArrow
		aStart := nt3dmath.Vec3{X: v[12], Y: v[13], Z: v[14]}
		aEnd := nt3dmath.Vec3{X: v[15], Y: v[16], Z: v[17]}
		if finiteVec(aStart) && finiteVec(aEnd) {
			orig := Arrow{Start: aStart, End: aEnd, Width: 2, HeadSize: 8, Datum: 1}
			if clipped, ok := clipArrow(orig, b); ok {
				if !nearlyInside(b, clipped.Start) || !nearlyInside(b, clipped.End) {
					t.Fatalf("clipArrow left bounds %+v: %+v", b, clipped)
				}
				if !contains(b, orig.End) && clipped.HeadSize != 0 {
					t.Fatalf("clipped arrow tip kept HeadSize %v", clipped.HeadSize)
				}
			}
		}

		// clipTriangleUV
		p0 := nt3dmath.Vec3{X: v[6], Y: v[7], Z: v[8]}
		p1 := nt3dmath.Vec3{X: v[12], Y: v[13], Z: v[14]}
		p2 := nt3dmath.Vec3{X: v[15], Y: v[16], Z: v[17]}
		if finiteVec(p0) && finiteVec(p1) && finiteVec(p2) && validFloat(v[18:24]...) {
			poly := clipTriangleUV(
				meshVertex{Vertex: Vertex{Position: p0}, UV: UV{U: v[18], V: v[19]}},
				meshVertex{Vertex: Vertex{Position: p1}, UV: UV{U: v[20], V: v[21]}},
				meshVertex{Vertex: Vertex{Position: p2}, UV: UV{U: v[22], V: v[23]}},
				b,
			)
			if len(poly) > 9 {
				t.Fatalf("clipTriangleUV produced %d vertices", len(poly))
			}
			for _, mv := range poly {
				if !nearlyInside(b, mv.Position) || !validFloat(mv.U, mv.V) {
					t.Fatalf("clipTriangleUV bad vertex in %+v: %+v", b, mv)
				}
			}
		}

		// clipAxisSegment
		width, height := int(wRaw)%2048+1, int(hRaw)%2048+1
		seg := axisSegment{a: axisPoint{v[18], v[19]}, b: axisPoint{v[20], v[21]}}
		if validFloat(seg.a.x, seg.a.y, seg.b.x, seg.b.y) {
			if clipped, ok := clipAxisSegment(seg, width, height); ok {
				if !validFloat(clipped.a.x, clipped.a.y, clipped.b.x, clipped.b.y) {
					t.Fatalf("non-finite clipAxisSegment: %+v -> %+v", seg, clipped)
				}
				tolX := 1e-3 * max(1, float32(width))
				tolY := 1e-3 * max(1, float32(height))
				for _, pt := range []axisPoint{clipped.a, clipped.b} {
					if pt.x < -tolX || pt.x > float32(width-1)+tolX || pt.y < -tolY || pt.y > float32(height-1)+tolY {
						t.Fatalf("clipAxisSegment out of [%d,%d]: %+v (from %+v)", width, height, clipped, seg)
					}
				}
			}
		}
	})
}

func FuzzEmphasisLabelLines(f *testing.F) {
	f.Add("Cedar Harbor: 14.2 m elevation", 16, 3, 40)
	f.Add("   leading and trailing   \n\t\x00", 8, 2, 12)
	f.Add("supercalifragilisticexpialidocious", 6, 4, 5)
	f.Add("αβγ\u0301δεζ ηθι κλμ", 0, 0, 10)
	f.Add("\xff\xfe", -3, 9, 0)
	f.Fuzz(func(t *testing.T, label string, maxWidth, maxLines, available int) {
		maxWidth %= 200
		maxLines %= 16
		available %= 200
		e := &EmphasisFrame{Label: label, MaxWidth: maxWidth, MaxLines: maxLines}
		lines := e.labelLines(available)
		if available <= 0 || label == "" {
			if lines != nil {
				t.Fatalf("expected nil lines for available=%d label=%q, got %q", available, label, lines)
			}
			return
		}
		wantLines := 1
		wantRunes := min(64, available)
		if maxWidth > 0 {
			wantLines = max(1, min(4, maxLines))
			wantRunes = min(maxWidth, available)
		}
		if len(lines) > wantLines {
			t.Fatalf("got %d lines, want at most %d: %q", len(lines), wantLines, lines)
		}
		for _, line := range lines {
			if !utf8.ValidString(line) {
				t.Fatalf("invalid UTF-8 line %q", line)
			}
			if n := utf8.RuneCountInString(line); n > wantRunes {
				t.Fatalf("line %q has %d runes, limit %d", line, n, wantRunes)
			}
			for _, r := range line {
				if unicode.IsControl(r) || unicode.Is(unicode.Mn, r) {
					t.Fatalf("unsanitized rune %U in %q", r, line)
				}
			}
		}
	})
}

func FuzzCameraAndInteraction(f *testing.F) {
	seed := func(v ...float64) []byte {
		b := make([]byte, 8*len(v))
		for i, x := range v {
			binary.LittleEndian.PutUint64(b[i*8:], math.Float64bits(x))
		}
		return b
	}
	f.Add(seed(.9, .2, 50, 25, 40, 3.4, 0, 0, 0, 10, -15, .85, 1.5), uint8(0), uint16(80), uint16(24))
	f.Add(seed(0, 0, 0, 89, -720, .15, 1e20, -1e20, 1e20, 95, 500, 1/.9, .5), uint8(1), uint16(1), uint16(1))
	f.Add(seed(math.NaN(), -1, 200, math.Inf(1), math.Inf(-1), -5, math.NaN(), 0, 0, math.NaN(), 0, -1, 0), uint8(2), uint16(40), uint16(12))
	f.Fuzz(func(t *testing.T, raw []byte, proj uint8, colsRaw, rowsRaw uint16) {
		v := fuzzFloat64s(raw)
		if len(v) < 13 {
			return
		}
		initial := Interaction{WheelStep: v[0], MinDistance: v[1], MaxDistance: v[2]}
		m := New(24, 10, WithRenderMode(Wireframe), WithInteraction(initial))
		defer m.Close()

		check := func(step string) {
			t.Helper()
			inter := m.Interaction()
			if err := inter.validate(); err != nil {
				t.Fatalf("%s stored invalid interaction %+v: %v", step, inter, err)
			}
			lo, hi := inter.distances()
			c := m.Camera()
			if !nt3dmath.IsFinite(c.Alpha) || c.Alpha < -89 || c.Alpha > 89 {
				t.Fatalf("%s bad Alpha: %+v", step, c)
			}
			if !nt3dmath.IsFinite(c.Beta) || c.Beta <= -360 || c.Beta >= 360 {
				t.Fatalf("%s bad Beta: %+v", step, c)
			}
			if !nt3dmath.IsFinite(c.Distance) || c.Distance < lo || c.Distance > hi {
				t.Fatalf("%s distance %g outside [%g,%g]: %+v", step, c.Distance, lo, hi, c)
			}
			if !finiteVec(c.Target) {
				t.Fatalf("%s non-finite target: %+v", step, c)
			}
			mat := c.Matrix(float32(v[12]))
			for i, elem := range mat {
				if !validFloat(elem) {
					t.Fatalf("%s non-finite camera matrix[%d]=%v for %+v (aspect=%v)", step, i, elem, c, float32(v[12]))
				}
			}
			cols, rows := int(colsRaw)%256, int(rowsRaw)%256
			ray := c.RayFromCell(cols/2, rows/2, cols, rows, 8, 16)
			if !finiteVec(ray.Origin) || !finiteVec(ray.Direction) {
				t.Fatalf("%s non-finite ray %+v for %+v", step, ray, c)
			}
		}

		check("New")
		p := Orthographic
		if proj&1 != 0 {
			p = Perspective
		}
		m.SetCamera(Camera{
			Alpha:       v[3],
			Beta:        v[4],
			Distance:    v[5],
			Target:      nt3dmath.Vec3{X: float32(v[6]), Y: float32(v[7]), Z: float32(v[8])},
			Projection:  p,
			AutoRotate:  proj&2 != 0,
			ResumeAfter: v[0],
		})
		check("SetCamera")
		m.Orbit(v[9], v[10])
		check("Orbit")
		m.Zoom(v[11])
		check("Zoom")
		m.SetInteraction(Interaction{WheelStep: v[11], MinDistance: v[2], MaxDistance: v[1]})
		check("SetInteraction")
	})
}

func FuzzSurfaceBarsVectors(f *testing.F) {
	seed := func(v ...float32) []byte {
		b := make([]byte, 4*len(v))
		for i, x := range v {
			binary.LittleEndian.PutUint32(b[i*4:], math.Float32bits(x))
		}
		return b
	}
	f.Add(
		seed(0, .5, 1, .2, -.4, .8, .1, -.2, .3),
		seed(1, -2, 3, 0, 2.5, -1),
		seed(0, 0, 0, 1, 0, 0, 0, 1, 0, 0, 1, 1),
		uint8(3), uint8(3), uint8(7), uint8(10), uint8(4),
	)
	f.Add(
		seed(float32(math.NaN()), 1, 2, 3),
		seed(0, 0, 0, 0),
		seed(1e38, 1e38, 1e38, 1e38, 1e38, 1e38),
		uint8(2), uint8(2), uint8(0xff), uint8(0), uint8(0),
	)
	f.Fuzz(func(t *testing.T, surfRaw, barRaw, vecRaw []byte, nxRaw, nyRaw, flags, pickX, pickY uint8) {
		opts := []Option{
			WithRenderMode(Software),
			WithSharedColorDomain(flags&1 != 0),
			WithGrid(Grid{Show: flags&2 != 0}),
			WithEmphasis(Emphasis{ShowLabel: true, MaxWidth: 16, MaxLines: 3}),
		}
		if flags&4 != 0 {
			r := Range{Min: -1.5, Max: 1.5}
			opts = append(opts, WithAxes(Axes{
				X: Axis{Name: "X", Range: &r},
				Y: Axis{Name: "Y", Range: &r, Categories: []string{"Mon", "Tue", "Wed"}},
				Z: Axis{Name: "Z", Range: &r},
			}))
		}
		m := New(32, 12, opts...)
		defer m.Close()
		if flags&8 != 0 {
			m.SetColorLegendMode(ColorLegendText)
		}

		// Surface
		sVals := fuzzFloats(surfRaw)
		snx, sny := int(nxRaw%8)+2, int(nyRaw%8)+2
		if len(sVals) >= snx*sny {
			m.SetSurface("surf", Surface{
				NX: snx, NY: sny,
				Z:    sVals[:snx*sny],
				MinX: -2, MaxX: 2, MinY: -2, MaxY: 2,
				Wireframe: flags&16 != 0,
			})
		}

		// Bars
		bVals := fuzzFloats(barRaw)
		bnx, bny := int(nxRaw%6)+1, int(nyRaw%6)+1
		if len(bVals) >= bnx*bny {
			bars := Bars{NX: bnx, NY: bny, Values: bVals[:bnx*bny]}
			if flags&32 != 0 && len(bVals) >= 2*bnx*bny {
				bars.ColorValue = bVals[bnx*bny : 2*bnx*bny]
			}
			m.SetBars("bars", bars)
		}

		// VectorField
		vVals := fuzzFloats(vecRaw)
		vn := min(len(vVals)/6, 32)
		if vn > 0 {
			origins := make([]nt3dmath.Vec3, vn)
			vectors := make([]nt3dmath.Vec3, vn)
			for i := range vn {
				origins[i] = nt3dmath.Vec3{X: vVals[i*6], Y: vVals[i*6+1], Z: vVals[i*6+2]}
				vectors[i] = nt3dmath.Vec3{X: vVals[i*6+3], Y: vVals[i*6+4], Z: vVals[i*6+5]}
			}
			m.SetVectorField("vec", VectorField{
				Origins:   origins,
				Vectors:   vectors,
				Normalize: flags&64 != 0,
				Scale:     .5,
			})
		}

		if flags&128 != 0 {
			c := m.Camera()
			c.Projection = Perspective
			m.SetCamera(c)
		}

		px, py := int(pickX)%36-2, int(pickY)%16-2
		hit := m.Pick(px, py)
		if hit != nil {
			if hit.SeriesIndex < 0 || hit.SeriesIndex >= len(m.series) || hit.Datum < 0 || !finiteVec(hit.Position) {
				t.Fatalf("invalid pick %+v", hit)
			}
		}
		m.setHover(hit)

		fr := m.frame()
		if img := softwareRender(fr); img == nil {
			t.Fatal("nil software image")
		}
		wire, err := renderWireframe(fr, m.plotWidth(), m.plotHeight())
		if err != nil {
			t.Fatalf("renderWireframe failed: %v", err)
		}
		if !utf8.ValidString(wire) {
			t.Fatal("invalid UTF-8 wireframe")
		}
		m.wire = wire
		if view := m.View(); !utf8.ValidString(view.Content) || !utf8.ValidString(m.Title()) || !utf8.ValidString(m.Footer()) {
			t.Fatal("invalid UTF-8 view output")
		}
	})
}

func FuzzUpdateMessages(f *testing.F) {
	f.Add([]byte{0, 40, 16, 1, 2, 10, 5, 3, 12, 6, 4, 12, 6, 5, 10, 5, 6, 1, 7, 2})
	f.Add([]byte{2, 0, 0, 8, 255, 255, 4, 0, 0, 0, 1, 1, 9, 3, 10, 1})
	f.Fuzz(func(t *testing.T, ops []byte) {
		m := New(32, 12, WithRenderMode(Wireframe), WithAutoRotate(false))
		defer m.Close()
		m.SetScatter("pts", Scatter{X: []float32{-1, 0, 1}, Y: []float32{0, 1, -1}, Z: []float32{-.5, .5, 1}, Labels: []string{"a", "b", "c"}})
		m.SetBars("bars", Bars{NX: 2, NY: 2, Values: []float32{1, -1, .5, 2}})
		_ = m.View() // Register zone bounds before mouse events.

		keys := []string{"h", "l", "k", "j", "+", "-", "r", "o", "g", "v", "x"}
		steps := min(len(ops)/3, 48)
		for i := range steps {
			op, a, b := ops[i*3], ops[i*3+1], ops[i*3+2]
			x, y := int(int8(a)), int(int8(b))
			switch op % 10 {
			case 0:
				m.Update(tea.WindowSizeMsg{Width: int(a)%120 - 4, Height: int(b)%50 - 2})
			case 1:
				k := keys[int(a)%len(keys)]
				m.Update(tea.KeyPressMsg{Code: rune(k[0]), Text: k})
			case 2:
				m.Update(tea.MouseClickMsg{X: x, Y: y, Button: tea.MouseLeft})
			case 3:
				m.Update(tea.MouseMotionMsg{X: x, Y: y, Button: tea.MouseLeft})
			case 4:
				m.Update(tea.MouseReleaseMsg{X: x, Y: y, Button: tea.MouseLeft})
			case 5:
				btn := tea.MouseWheelUp
				if b&1 != 0 {
					btn = tea.MouseWheelDown
				}
				m.Update(tea.MouseWheelMsg{X: x, Y: y, Button: btn})
			case 6:
				m.SetChrome(Chrome{HideTitle: a&1 != 0, HideFooter: b&1 != 0})
			case 7:
				m.SetColorLegendVisible(a&1 != 0)
			case 8:
				m.Update(tea.MouseMotionMsg{X: x, Y: y, Button: tea.MouseLeft, Mod: tea.ModShift})
			case 9:
				m.Update(tea.MouseMotionMsg{X: x, Y: y})
			}
		}

		c := m.Camera()
		lo, hi := m.Interaction().distances()
		if !nt3dmath.IsFinite(c.Alpha) || !nt3dmath.IsFinite(c.Beta) || !nt3dmath.IsFinite(c.Distance) || c.Distance < lo || c.Distance > hi || !finiteVec(c.Target) {
			t.Fatalf("camera invariant broken after Update sequence: %+v", c)
		}
		v := m.View()
		if !utf8.ValidString(v.Content) {
			t.Fatal("invalid UTF-8 View content")
		}
		wantRows := m.plotHeight()
		if !m.chrome.HideTitle {
			wantRows++
		}
		if !m.chrome.HideFooter {
			wantRows++
		}
		if got := strings.Count(v.Content, "\n") + 1; got != wantRows {
			t.Fatalf("View line count = %d, want %d (height=%d chrome=%+v)", got, wantRows, m.height, m.chrome)
		}
	})
}
