// ntcharts3d - Copyright (c) 2026 Neomantra Corp.

package ntcharts3d

import (
	"image"
	"image/color"
	"math"
	"testing"

	uv "github.com/charmbracelet/ultraviolet"
	nt3dmath "nimbleterminal.dev/nt3d/math"
	picture "nimbleterminal.dev/ntpicture"
)

// Package-level sinks prevent dead-code elimination across Go and TinyGo/LLVM.
var (
	benchGeometrySink int
	benchFrameSink    int
	benchPickSink     int
	benchImageSink    color.Color
	benchStringSink   int
)

type countingDiscard struct{ bytes int64 }

func (c *countingDiscard) Write(p []byte) (int, error) {
	c.bytes += int64(len(p))
	return len(p), nil
}

func benchScatterData(n int) Scatter {
	x := make([]float32, n)
	y := make([]float32, n)
	z := make([]float32, n)
	golden := math.Pi * (3 - math.Sqrt(5))
	for i := range n {
		t := 1 - (float64(i)+.5)*2/float64(n)
		r := math.Sqrt(max(0, 1-t*t))
		theta := golden * float64(i)
		jitter := 1 + .08*math.Sin(float64(i)*1.7)
		x[i] = float32(r * math.Cos(theta) * jitter)
		y[i] = float32(r * math.Sin(theta) * jitter)
		z[i] = float32(t * jitter)
	}
	return Scatter{X: x, Y: y, Z: z}
}

func benchSurfaceData(nx, ny int, wire bool, tex *Texture) Surface {
	z := make([]float32, nx*ny)
	for iy := range ny {
		fy := -2 + 4*float64(iy)/float64(ny-1)
		for ix := range nx {
			fx := -2 + 4*float64(ix)/float64(nx-1)
			z[iy*nx+ix] = float32(math.Sin(fx*1.8)*math.Cos(fy*1.6) + .35*math.Sin(fx*3.7+fy*2.9))
		}
	}
	var mat *Material
	if tex != nil {
		mat = &Material{Texture: tex}
	}
	return Surface{
		NX: nx, NY: ny,
		Z:    z,
		MinX: -2, MaxX: 2,
		MinY: -2, MaxY: 2,
		Wireframe: wire,
		Material:  mat,
	}
}

func benchBarsData(nx, ny int) Bars {
	vals := make([]float32, nx*ny)
	for i := range vals {
		ix, iy := i%nx, i/nx
		vals[i] = float32(math.Sin(float64(ix)*.6)*2 + math.Cos(float64(iy)*.8)*1.5)
	}
	return Bars{NX: nx, NY: ny, Values: vals}
}

func benchVectorFieldData(nx, ny, nz int) (VectorField, Lines) {
	n := nx * ny * nz
	origins := make([]nt3dmath.Vec3, 0, n)
	vectors := make([]nt3dmath.Vec3, 0, n)
	for iz := range nz {
		fz := -1 + 2*float64(iz)/float64(max(1, nz-1))
		for iy := range ny {
			fy := -1 + 2*float64(iy)/float64(max(1, ny-1))
			for ix := range nx {
				fx := -1 + 2*float64(ix)/float64(max(1, nx-1))
				origins = append(origins, nt3dmath.Vec3{X: float32(fx), Y: float32(fy), Z: float32(fz)})
				vectors = append(vectors, nt3dmath.Vec3{
					X: float32(-fy + .25*fx),
					Y: float32(fx + .25*fy),
					Z: float32(.4 * math.Cos(math.Pi*fz)),
				})
			}
		}
	}
	const segs = 128
	starts := make([]nt3dmath.Vec3, segs)
	ends := make([]nt3dmath.Vec3, segs)
	for i := range segs {
		a0 := float64(i) * .15
		a1 := float64(i+1) * .15
		starts[i] = nt3dmath.Vec3{X: float32(math.Cos(a0)), Y: float32(math.Sin(a0)), Z: -1 + 2*float32(i)/segs}
		ends[i] = nt3dmath.Vec3{X: float32(math.Cos(a1)), Y: float32(math.Sin(a1)), Z: -1 + 2*float32(i+1)/segs}
	}
	return VectorField{Origins: origins, Vectors: vectors, Scale: .18, Width: 2, HeadSize: 8},
		Lines{Start: starts, End: ends, Width: 2}
}

func benchMapTexture(tb testing.TB, w, h int) *Texture {
	tb.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			img.SetRGBA(x, y, color.RGBA{
				R: uint8((x * 255) / max(1, w)),
				G: uint8((y * 255) / max(1, h)),
				B: uint8(((x ^ y) & 63) * 4),
				A: 255,
			})
		}
	}
	tex, err := NewTexture(img)
	if err != nil {
		tb.Fatal(err)
	}
	return tex
}

func BenchmarkSeriesCompile(b *testing.B) {
	palette := defaultPalette()
	scatter16k := benchScatterData(16_000)
	surf96 := benchSurfaceData(96, 96, false, nil)
	surf96Wire := benchSurfaceData(96, 96, true, nil)
	tex := benchMapTexture(b, 768, 576)
	surf96Tex := benchSurfaceData(96, 96, false, tex)
	bars12x7 := benchBarsData(12, 7)
	bars32x32 := benchBarsData(32, 32)
	vf1152, _ := benchVectorFieldData(12, 12, 8)
	_, lines128 := benchVectorFieldData(2, 2, 2)
	lines2000 := Lines{
		Start: make([]nt3dmath.Vec3, 2000),
		End:   make([]nt3dmath.Vec3, 2000),
		Width: 2,
	}
	for i := range 2000 {
		lines2000.Start[i] = lines128.Start[i%len(lines128.Start)]
		lines2000.End[i] = lines128.End[i%len(lines128.End)]
	}

	cases := []struct {
		name   string
		series Series
	}{
		{"Scatter-16k", scatterSeries{"s", scatter16k}},
		{"Surface-96x96", surfaceSeries{"s", surf96}},
		{"Surface-96x96-Wireframe", surfaceSeries{"s", surf96Wire}},
		{"Surface-96x96-Textured", surfaceSeries{"s", surf96Tex}},
		{"Bars-12x7", barSeries{"b", bars12x7}},
		{"Bars-32x32", barSeries{"b", bars32x32}},
		{"VectorField-1152", vectorSeries{"v", vf1152}},
		{"Lines-2000", lineSeries{"l", lines2000}},
	}

	for _, tc := range cases {
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			total := 0
			for b.Loop() {
				g, err := tc.series.Geometry(palette)
				if err != nil {
					b.Fatal(err)
				}
				total += len(g.Points) + len(g.Vertices) + len(g.Boxes) + len(g.Arrows) + len(g.Lines)
			}
			benchGeometrySink = total
		})
	}
}

func BenchmarkFrameBuild(b *testing.B) {
	surf := benchSurfaceData(96, 96, false, nil)
	scatter := benchScatterData(16_000)

	b.Run("Unclipped/Surface-96x96", func(b *testing.B) {
		m := New(80, 24, WithRenderMode(Software), WithAutoRotate(false))
		b.Cleanup(func() { _ = m.Close() })
		m.SetSurface("surf", surf)
		_ = m.frame()
		b.ReportAllocs()
		acc := 0
		i := 0
		for b.Loop() {
			m.camera.Beta = float64((i * 5) % 360)
			i++
			f := m.frame()
			acc += len(f.Geometry) + len(f.GridLines)
		}
		benchFrameSink = acc
	})

	b.Run("Clipped/Surface-96x96", func(b *testing.B) {
		r := Range{Min: -1.2, Max: 1.2}
		rz := Range{Min: -.8, Max: .8}
		m := New(80, 24, WithRenderMode(Software), WithAutoRotate(false),
			WithAxes(Axes{X: Axis{Name: "X", Range: &r}, Y: Axis{Name: "Y", Range: &r}, Z: Axis{Name: "Z", Range: &rz}}))
		b.Cleanup(func() { _ = m.Close() })
		m.SetSurface("surf", surf)
		b.ReportAllocs()
		acc := 0
		for b.Loop() {
			m.revision++ // Force preparedGeometry clipping pass.
			f := m.frame()
			acc += len(f.Geometry[0].Indices)
		}
		benchFrameSink = acc
	})

	b.Run("Clipped/Scatter-16k", func(b *testing.B) {
		r := Range{Min: -.7, Max: .7}
		m := New(80, 24, WithRenderMode(Software), WithAutoRotate(false),
			WithAxes(Axes{X: Axis{Name: "X", Range: &r}, Y: Axis{Name: "Y", Range: &r}, Z: Axis{Name: "Z", Range: &r}}))
		b.Cleanup(func() { _ = m.Close() })
		m.SetScatter("pts", scatter)
		b.ReportAllocs()
		acc := 0
		for b.Loop() {
			m.revision++
			f := m.frame()
			acc += len(f.Geometry[0].Points)
		}
		benchFrameSink = acc
	})

	b.Run("PlotAspect/Surface-96x96", func(b *testing.B) {
		m := New(80, 24, WithRenderMode(Software), WithAutoRotate(false),
			WithPlotAspect(nt3dmath.Vec3{X: 1, Y: .7, Z: .5}))
		b.Cleanup(func() { _ = m.Close() })
		m.SetSurface("surf", surf)
		b.ReportAllocs()
		acc := 0
		for b.Loop() {
			m.revision++
			f := m.frame()
			acc += len(f.Geometry[0].Vertices)
		}
		benchFrameSink = acc
	})

	for _, res := range []struct {
		name string
		w, h int
	}{
		{"Overlays-640x320", 80, 22},
		{"Overlays-1280x720", 160, 47},
	} {
		b.Run(res.name, func(b *testing.B) {
			m := New(res.w, res.h,
				WithRenderMode(Software),
				WithAutoRotate(false),
				WithGrid(Grid{Show: true}),
				WithEmphasis(Emphasis{ShowLabel: true, MaxWidth: 20, MaxLines: 3}),
			)
			b.Cleanup(func() { _ = m.Close() })
			m.SetSurface("terrain", surf)
			m.hover = &PickMsg{
				ModelID:     m.ID(),
				SeriesIndex: 0,
				SeriesName:  "terrain",
				Datum:       4650,
				Position:    nt3dmath.Vec3{X: .25, Y: -.15, Z: .62},
				Label:       "Cedar Ridge station elevation reading",
			}
			_ = m.frame()
			b.ReportAllocs()
			acc := 0
			i := 0
			for b.Loop() {
				m.camera.Beta = float64((i * 7) % 360)
				i++
				ef := engineFrame(m.frame())
				acc += len(ef.Overlays) + len(ef.DynamicLines)
			}
			benchFrameSink = acc
		})
	}
}

func BenchmarkPick(b *testing.B) {
	setup := func(b *testing.B, opts ...Option) *Model {
		base := []Option{WithRenderMode(Software), WithAutoRotate(false)}
		m := New(80, 24, append(base, opts...)...)
		b.Cleanup(func() { _ = m.Close() })
		return m
	}

	b.Run("Scatter-16k", func(b *testing.B) {
		m := setup(b)
		m.SetScatter("pts", benchScatterData(16_000))
		_ = m.frame()
		cols, rows := m.plotWidth(), m.plotHeight()
		b.ReportAllocs()
		hits, i := 0, 0
		for b.Loop() {
			x := (i * 11) % cols
			y := (i * 7) % rows
			i++
			if m.Pick(x, y) != nil {
				hits++
			}
		}
		b.ReportMetric(float64(hits)/float64(b.N), "hits/op")
		benchPickSink = hits
	})

	b.Run("Surface-96x96", func(b *testing.B) {
		m := setup(b)
		m.SetSurface("surf", benchSurfaceData(96, 96, false, nil))
		_ = m.frame()
		cols, rows := m.plotWidth(), m.plotHeight()
		b.ReportAllocs()
		hits, i := 0, 0
		for b.Loop() {
			x := (i * 13) % cols
			y := (i * 5) % rows
			i++
			if m.Pick(x, y) != nil {
				hits++
			}
		}
		b.ReportMetric(float64(hits)/float64(b.N), "hits/op")
		benchPickSink = hits
	})

	b.Run("Bars-16x16", func(b *testing.B) {
		m := setup(b)
		m.SetBars("bars", benchBarsData(16, 16))
		_ = m.frame()
		cols, rows := m.plotWidth(), m.plotHeight()
		b.ReportAllocs()
		hits, i := 0, 0
		for b.Loop() {
			x := (i * 9) % cols
			y := (i * 5) % rows
			i++
			if m.Pick(x, y) != nil {
				hits++
			}
		}
		b.ReportMetric(float64(hits)/float64(b.N), "hits/op")
		benchPickSink = hits
	})

	b.Run("VectorField-512", func(b *testing.B) {
		m := setup(b)
		vf, lines := benchVectorFieldData(8, 8, 8)
		m.SetVectorField("flow", vf)
		m.SetLines("stream", lines)
		_ = m.frame()
		cols, rows := m.plotWidth(), m.plotHeight()
		b.ReportAllocs()
		hits, i := 0, 0
		for b.Loop() {
			x := (i * 7) % cols
			y := (i * 3) % rows
			i++
			if m.Pick(x, y) != nil {
				hits++
			}
		}
		b.ReportMetric(float64(hits)/float64(b.N), "hits/op")
		benchPickSink = hits
	})

	b.Run("ClippedSurface-48x48", func(b *testing.B) {
		r := Range{Min: -1.2, Max: 1.2}
		m := setup(b, WithAxes(Axes{X: Axis{Range: &r}, Y: Axis{Range: &r}, Z: Axis{Range: &r}}))
		m.SetSurface("surf", benchSurfaceData(48, 48, false, nil))
		_ = m.frame()
		cols, rows := m.plotWidth(), m.plotHeight()
		b.ReportAllocs()
		hits, i := 0, 0
		for b.Loop() {
			x := (i * 11) % cols
			y := (i * 7) % rows
			i++
			if m.Pick(x, y) != nil {
				hits++
			}
		}
		b.ReportMetric(float64(hits)/float64(b.N), "hits/op")
		benchPickSink = hits
	})
}

func BenchmarkRenderModes(b *testing.B) {
	b.Run("Software/Scatter-16k", func(b *testing.B) {
		m := New(80, 22, WithRenderMode(Software), WithAutoRotate(false))
		b.Cleanup(func() { _ = m.Close() })
		m.SetScatter("pts", benchScatterData(16_000))
		if _, _, err := m.Snapshot(640, 320); err != nil {
			b.Fatal(err)
		}
		b.ReportAllocs()
		i := 0
		for b.Loop() {
			m.camera.Beta = float64((i * 5) % 360)
			i++
			img, _, err := m.Snapshot(640, 320)
			if err != nil {
				b.Fatal(err)
			}
			benchImageSink = img.At(320, 160)
		}
	})

	b.Run("Software/Surface-96x96", func(b *testing.B) {
		m := New(80, 22, WithRenderMode(Software), WithAutoRotate(false), WithGrid(Grid{Show: true}))
		b.Cleanup(func() { _ = m.Close() })
		m.SetSurface("surf", benchSurfaceData(96, 96, false, nil))
		if _, _, err := m.Snapshot(640, 320); err != nil {
			b.Fatal(err)
		}
		b.ReportAllocs()
		i := 0
		for b.Loop() {
			m.camera.Beta = float64((i * 5) % 360)
			i++
			img, _, err := m.Snapshot(640, 320)
			if err != nil {
				b.Fatal(err)
			}
			benchImageSink = img.At(320, 160)
		}
	})

	b.Run("Software/TexturedSurface-96x72", func(b *testing.B) {
		m := New(80, 22, WithRenderMode(Software), WithAutoRotate(false))
		b.Cleanup(func() { _ = m.Close() })
		tex := benchMapTexture(b, 768, 576)
		m.SetSurface("map", benchSurfaceData(96, 72, false, tex))
		if _, _, err := m.Snapshot(640, 320); err != nil {
			b.Fatal(err)
		}
		b.ReportAllocs()
		i := 0
		for b.Loop() {
			m.camera.Beta = float64((i * 5) % 360)
			i++
			img, _, err := m.Snapshot(640, 320)
			if err != nil {
				b.Fatal(err)
			}
			benchImageSink = img.At(320, 160)
		}
	})

	b.Run("Software/Bars-12x7", func(b *testing.B) {
		m := New(80, 22, WithRenderMode(Software), WithAutoRotate(false), WithPlotAspect(nt3dmath.Vec3{X: 1, Y: .7, Z: .6}))
		b.Cleanup(func() { _ = m.Close() })
		m.SetBars("bars", benchBarsData(12, 7))
		if _, _, err := m.Snapshot(640, 320); err != nil {
			b.Fatal(err)
		}
		b.ReportAllocs()
		i := 0
		for b.Loop() {
			m.camera.Beta = float64((i * 5) % 360)
			i++
			img, _, err := m.Snapshot(640, 320)
			if err != nil {
				b.Fatal(err)
			}
			benchImageSink = img.At(320, 160)
		}
	})

	b.Run("Software/VectorField", func(b *testing.B) {
		m := New(80, 22, WithRenderMode(Software), WithAutoRotate(false))
		b.Cleanup(func() { _ = m.Close() })
		vf, lines := benchVectorFieldData(7, 7, 3)
		m.SetVectorField("flow", vf)
		m.SetLines("stream", lines)
		if _, _, err := m.Snapshot(640, 320); err != nil {
			b.Fatal(err)
		}
		b.ReportAllocs()
		i := 0
		for b.Loop() {
			m.camera.Beta = float64((i * 5) % 360)
			i++
			img, _, err := m.Snapshot(640, 320)
			if err != nil {
				b.Fatal(err)
			}
			benchImageSink = img.At(320, 160)
		}
	})

	b.Run("Wireframe/Surface-48x48-80x24", func(b *testing.B) {
		m := New(80, 24, WithRenderMode(Wireframe), WithAutoRotate(false))
		b.Cleanup(func() { _ = m.Close() })
		m.SetSurface("surf", benchSurfaceData(48, 48, true, nil))
		b.ReportAllocs()
		acc, i := 0, 0
		for b.Loop() {
			m.camera.Beta = float64((i * 5) % 360)
			i++
			wire, err := renderWireframe(m.frame(), m.plotWidth(), m.plotHeight())
			if err != nil {
				b.Fatal(err)
			}
			acc += len(wire)
		}
		benchStringSink = acc
	})

	b.Run("Wireframe/VectorField-120x40", func(b *testing.B) {
		m := New(120, 40, WithRenderMode(Wireframe), WithAutoRotate(false))
		b.Cleanup(func() { _ = m.Close() })
		vf, lines := benchVectorFieldData(7, 7, 3)
		m.SetVectorField("flow", vf)
		m.SetLines("stream", lines)
		b.ReportAllocs()
		acc, i := 0, 0
		for b.Loop() {
			m.camera.Beta = float64((i * 5) % 360)
			i++
			wire, err := renderWireframe(m.frame(), m.plotWidth(), m.plotHeight())
			if err != nil {
				b.Fatal(err)
			}
			acc += len(wire)
		}
		benchStringSink = acc
	})
}

// BenchmarkTerminalScreenRender measures Model.View() composed through
// Ultraviolet's TerminalScreen diffing and ANSI escape renderer across Kitty
// Unicode placeholders, TrueColor half-block glyphs, and Braille wireframes.
func BenchmarkTerminalScreenRender(b *testing.B) {
	const cols, rows = 100, 30
	newScreen := func() (*uv.TerminalScreen, *countingDiscard) {
		sink := &countingDiscard{}
		scr := uv.NewTerminalScreen(sink, uv.Environ{"TERM=xterm-kitty", "COLORTERM=truecolor"})
		scr.Resize(cols, rows)
		scr.EnterAltScreen()
		return scr, sink
	}
	newModel := func(b *testing.B, kitty bool, beta float64) *Model {
		b.Helper()
		cap := picture.KittyCapabilityUnsupported
		if kitty {
			cap = picture.KittyCapabilitySupported
		}
		noTmux := false
		session := picture.NewTerminalSession(picture.TerminalOptions{
			Kitty: cap, SharedMemory: picture.KittyCapabilityUnsupported,
			CellPixelWidth: 8, CellPixelHeight: 16, TmuxPassthrough: &noTmux,
		})
		m := New(cols, rows,
			WithRenderMode(Software),
			WithAutoRotate(false),
			WithTerminalSession(session),
			WithColorLegendMode(ColorLegendText),
		)
		m.SetBars("bars", benchBarsData(12, 7))
		c := m.Camera()
		c.Beta = beta
		m.SetCamera(c)
		size := image.Pt(m.plotWidth()*8, m.plotHeight()*16)
		if !kitty {
			size = image.Pt(m.plotWidth(), m.plotHeight()*2)
		}
		p := &presentationPump{tb: b, m: m, size: size}
		b.Cleanup(func() { p.run(m.Dispose()); _ = m.Close(); session.Close() })
		p.run(m.Init())
		wantMode := picture.PictureGlyph
		if kitty {
			wantMode = picture.PictureKitty
		}
		if m.PictureMode() != wantMode {
			b.Fatalf("picture mode = %v, want %v", m.PictureMode(), wantMode)
		}
		return m
	}

	b.Run("KittyPlaceholder/Redraw", func(b *testing.B) {
		m := newModel(b, true, 40)
		scr, sink := newScreen()
		blank := uv.NewStyledString("")
		b.ReportAllocs()
		var emitted int64
		for b.Loop() {
			if err := scr.Display(blank); err != nil {
				b.Fatal(err)
			}
			before := sink.bytes
			v := m.View()
			if err := scr.Display(uv.NewStyledString(v.Content)); err != nil {
				b.Fatal(err)
			}
			emitted += sink.bytes - before
		}
		b.ReportMetric(float64(emitted)/float64(b.N), "ansi-B/op")
	})

	b.Run("KittyPlaceholder/HoverUpdate", func(b *testing.B) {
		m := newModel(b, true, 40)
		scr, sink := newScreen()
		if err := scr.Display(uv.NewStyledString(m.View().Content)); err != nil {
			b.Fatal(err)
		}
		h0 := &PickMsg{ModelID: m.ID(), SeriesName: "bars", Datum: 1, Position: nt3dmath.Vec3{X: 1, Y: 2, Z: 3.5}, Label: "Mon 09:00"}
		h1 := &PickMsg{ModelID: m.ID(), SeriesName: "bars", Datum: 9, Position: nt3dmath.Vec3{X: 4, Y: 1, Z: 7.2}, Label: "Thu 14:00"}
		b.ReportAllocs()
		sink.bytes = 0
		i := 0
		for b.Loop() {
			if i&1 == 0 {
				m.hover = h0
			} else {
				m.hover = h1
			}
			i++
			v := m.View()
			if err := scr.Display(uv.NewStyledString(v.Content)); err != nil {
				b.Fatal(err)
			}
		}
		b.ReportMetric(float64(sink.bytes)/float64(b.N), "ansi-B/op")
	})

	b.Run("GlyphHalfBlock/FrameUpdate", func(b *testing.B) {
		m0 := newModel(b, false, 40)
		m1 := newModel(b, false, 55)
		scr, sink := newScreen()
		if err := scr.Display(uv.NewStyledString(m0.View().Content)); err != nil {
			b.Fatal(err)
		}
		b.ReportAllocs()
		sink.bytes = 0
		i := 0
		for b.Loop() {
			var v string
			if i&1 == 0 {
				v = m1.View().Content
			} else {
				v = m0.View().Content
			}
			i++
			if err := scr.Display(uv.NewStyledString(v)); err != nil {
				b.Fatal(err)
			}
		}
		b.ReportMetric(float64(sink.bytes)/float64(b.N), "ansi-B/op")
	})

	b.Run("Wireframe/FrameUpdate", func(b *testing.B) {
		m0 := New(cols, rows, WithRenderMode(Wireframe), WithAutoRotate(false))
		m1 := New(cols, rows, WithRenderMode(Wireframe), WithAutoRotate(false))
		b.Cleanup(func() { _ = m0.Close(); _ = m1.Close() })
		surf := benchSurfaceData(32, 32, true, nil)
		m0.SetSurface("surf", surf)
		m1.SetSurface("surf", surf)
		m1.camera.Beta += 15
		var err error
		if m0.wire, err = renderWireframe(m0.frame(), m0.plotWidth(), m0.plotHeight()); err != nil {
			b.Fatal(err)
		}
		if m1.wire, err = renderWireframe(m1.frame(), m1.plotWidth(), m1.plotHeight()); err != nil {
			b.Fatal(err)
		}
		scr, sink := newScreen()
		if err := scr.Display(uv.NewStyledString(m0.View().Content)); err != nil {
			b.Fatal(err)
		}
		b.ReportAllocs()
		sink.bytes = 0
		i := 0
		for b.Loop() {
			var v string
			if i&1 == 0 {
				v = m1.View().Content
			} else {
				v = m0.View().Content
			}
			i++
			if err := scr.Display(uv.NewStyledString(v)); err != nil {
				b.Fatal(err)
			}
		}
		b.ReportMetric(float64(sink.bytes)/float64(b.N), "ansi-B/op")
	})
}
