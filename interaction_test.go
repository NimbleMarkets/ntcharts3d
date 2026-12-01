// ntcharts3d - Copyright (c) 2026 Neomantra Corp.

package ntcharts3d

import (
	"image/color"
	"math"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"nimbleterminal.dev/nt3d"
	nt3dmath "nimbleterminal.dev/nt3d/math"
)

// pointed is a chart whose zone is published, so mouse messages reach it.
func pointed(t *testing.T, opts ...Option) *Model {
	t.Helper()
	m := New(41, 23, append([]Option{WithRenderMode(Software)}, opts...)...)
	t.Cleanup(func() { m.Close() })
	m.SetScatter("a", Scatter{X: []float32{0}, Y: []float32{0}, Z: []float32{0}})
	m.View() // scanning is asynchronous: allow the manager to publish its zones
	for i := 0; i < 100 && !m.zones.Get(m.zoneID).InBounds(tea.MouseClickMsg{X: 20, Y: 11, Button: tea.MouseLeft}); i++ {
		time.Sleep(time.Millisecond)
	}
	return m
}

func drag(m *Model, dx, dy int, mod tea.KeyMod) tea.Cmd {
	m.mouse(tea.MouseClickMsg{X: 20, Y: 11, Button: tea.MouseLeft})
	m.mouse(tea.MouseMotionMsg{X: 20 + dx, Y: 11 + dy, Button: tea.MouseLeft, Mod: mod})
	return m.mouse(tea.MouseReleaseMsg{X: 20 + dx, Y: 11 + dy, Button: tea.MouseLeft})
}

func wheel(m *Model, button tea.MouseButton, n int) {
	for range n {
		m.mouse(tea.MouseWheelMsg{X: 20, Y: 11, Button: button})
	}
}

func TestDragTurnsTheSceneWithThePointer(t *testing.T) {
	for _, step := range []struct {
		name           string
		dx, dy         int
		dAlpha, dBeta  float64
		screenX, moved float32 // which screen axis the scene moves along, and its sign
	}{
		{"3 columns right", 3, 0, 0, -6, 1, 1},
		{"5 columns left", -5, 0, 0, 10, 1, -1},
		{"2 rows down", 0, 2, 4, 0, 0, 1},
	} {
		t.Run(step.name, func(t *testing.T) {
			m := pointed(t)
			before := m.Camera()
			// A point between the target and the eye: the near side of the scene.
			eye, _, _, _ := before.basis()
			near := eye.Sub(before.Target).Normalize().Scale(.5)
			project := func() (x, y float32) {
				f := m.frame()
				x, y, _, ok := m.camera.Matrix(float32(f.Width)/float32(f.Height)).Project(near, f.Width, f.Height)
				if !ok {
					t.Fatal("the near point left the view")
				}
				return x, y
			}
			x0, y0 := project()
			if cmd := drag(m, step.dx, step.dy, 0); cmd != nil {
				t.Fatal("a drag emitted a click")
			}
			after := m.Camera()
			if got := after.Alpha - before.Alpha; got != step.dAlpha {
				t.Errorf("Alpha changed by %g, want %g", got, step.dAlpha)
			}
			if got := after.Beta - before.Beta; got != step.dBeta {
				t.Errorf("Beta changed by %g, want %g", got, step.dBeta)
			}
			x1, y1 := project()
			travel := y1 - y0
			if step.screenX == 1 {
				travel = x1 - x0
			}
			if travel*step.moved <= 0 {
				t.Errorf("the scene moved %g pixels along the drag, against the pointer", travel*step.moved)
			}
		})
	}
}

func TestShiftDragStillPans(t *testing.T) {
	m := pointed(t)
	before := m.Camera()
	_, right, _, _ := before.basis()
	if cmd := drag(m, 3, 0, tea.ModShift); cmd != nil {
		t.Fatal("a pan emitted a click")
	}
	after := m.Camera()
	if after.Alpha != before.Alpha || after.Beta != before.Beta {
		t.Fatal("a shift-drag orbited")
	}
	if moved := after.Target.Sub(before.Target).Dot(right); moved >= 0 {
		t.Fatalf("a shift-drag right moved the target %g along the camera's right, want it to move left", moved)
	}
}

func TestWheelStep(t *testing.T) {
	m := pointed(t)
	d := m.Camera().Distance
	wheel(m, tea.MouseWheelUp, 1)
	if got := m.Camera().Distance; got != d*.9 {
		t.Fatalf("default wheel in gave %g, want %g", got, d*.9)
	}
	in := m.Camera().Distance
	wheel(m, tea.MouseWheelDown, 1)
	if got := m.Camera().Distance; got != in/.9 {
		t.Fatalf("default wheel out gave %g, want %g", got, in/.9)
	}

	m = pointed(t, WithInteraction(Interaction{WheelStep: .97}))
	wheel(m, tea.MouseWheelUp, 1)
	if got := m.Camera().Distance; got != d*.97 {
		t.Fatalf("wheel in at 0.97 gave %g, want %g", got, d*.97)
	}
	wheel(m, tea.MouseWheelDown, 1)
	if got := m.Camera().Distance; math.Abs(got-d) > 1e-12 {
		t.Fatalf("wheel out at 0.97 gave %g, want %g back", got, d)
	}
	before := m.Camera()
	if cmd := m.mouse(tea.MouseWheelMsg{X: 200, Y: 200, Button: tea.MouseWheelUp}); cmd != nil || m.Camera() != before {
		t.Fatal("a wheel event outside the plot changed the chart")
	}
	// The zoom keys are one deliberate step each, whatever the wheel does.
	m.Update(tea.KeyPressMsg{Code: '+', Text: "+"})
	if got := m.Camera().Distance; got != before.Distance*.9 {
		t.Fatalf("zoom key gave %g, want %g", got, before.Distance*.9)
	}
}

func TestDistanceLimits(t *testing.T) {
	limits := Interaction{MinDistance: 1.05, MaxDistance: 5}
	check := func(t *testing.T, m *Model, want float64) {
		t.Helper()
		if got := m.Camera().Distance; got != want {
			t.Fatalf("distance is %g, want %g", got, want)
		}
	}
	t.Run("wheel", func(t *testing.T) {
		m := pointed(t, WithInteraction(limits))
		wheel(m, tea.MouseWheelUp, 200)
		check(t, m, 1.05)
		wheel(m, tea.MouseWheelDown, 200)
		check(t, m, 5)
	})
	t.Run("keys", func(t *testing.T) {
		m := pointed(t, WithInteraction(limits))
		for range 100 {
			m.Update(tea.KeyPressMsg{Code: '+', Text: "+"})
		}
		check(t, m, 1.05)
		for range 100 {
			m.Update(tea.KeyPressMsg{Code: '-', Text: "-"})
		}
		check(t, m, 5)
	})
	t.Run("Zoom", func(t *testing.T) {
		m := pointed(t, WithInteraction(limits))
		m.Zoom(.01)
		check(t, m, 1.05)
		m.Zoom(1000)
		check(t, m, 5)
		for range 100 {
			m.Zoom(1 / .9)
		}
		check(t, m, 5)
	})
	t.Run("SetCamera", func(t *testing.T) {
		m := pointed(t, WithInteraction(limits))
		c := m.Camera()
		c.Distance = .2
		m.SetCamera(c)
		check(t, m, 1.05)
		c.Distance = 50
		m.SetCamera(c)
		check(t, m, 5)
	})
	t.Run("SetInteraction", func(t *testing.T) {
		m := pointed(t)
		check(t, m, 3.4)
		m.started = true // redraws are scheduled only once the chart runs
		if cmd := m.SetInteraction(Interaction{MaxDistance: 2}); cmd == nil {
			t.Fatal("moving the camera to a new limit asked for no redraw")
		}
		check(t, m, 2)
		m.SetInteraction(Interaction{MinDistance: 3})
		check(t, m, 3)
		if m.Err() != nil {
			t.Fatal(m.Err())
		}
	})
	t.Run("option", func(t *testing.T) {
		m := pointed(t, WithInteraction(Interaction{MaxDistance: 2}))
		check(t, m, 2)
	})
}

func TestInvalidInteractionIsRejected(t *testing.T) {
	good := Interaction{WheelStep: .97, MinDistance: 1, MaxDistance: 5}
	for name, bad := range map[string]Interaction{
		"step of one":          {WheelStep: 1},
		"step above one":       {WheelStep: 1.5},
		"negative step":        {WheelStep: -.5},
		"step not a number":    {WheelStep: math.NaN()},
		"minimum over maximum": {MinDistance: 4, MaxDistance: 2},
		"minimum over default": {MinDistance: 200},
		"minimum too near":     {MinDistance: .1},
		"maximum too far":      {MaxDistance: 101},
		"negative maximum":     {MaxDistance: -1},
	} {
		t.Run(name, func(t *testing.T) {
			m := pointed(t, WithInteraction(good))
			before := m.Camera()
			if cmd := m.SetInteraction(bad); cmd != nil || m.Err() == nil {
				t.Fatalf("SetInteraction(%+v) was accepted: err %v", bad, m.Err())
			}
			if m.Interaction() != good || m.Camera() != before {
				t.Fatal("a rejected setting changed the chart")
			}
			m.SetInteraction(good)
			if m.Err() != nil {
				t.Fatalf("a valid setting left the error: %v", m.Err())
			}
			if rejected := New(8, 6, WithInteraction(bad)); rejected.Err() == nil || rejected.Interaction() != (Interaction{}) {
				t.Fatalf("WithInteraction(%+v) was accepted", bad)
			} else {
				rejected.Close()
			}
		})
	}
}

// globe is a sphere of radius 1 about the origin with a bright mark just off
// its surface on +X, and one opposite to keep the scene centered.
type globe struct{}

func (globe) Name() string { return "globe" }
func (globe) Geometry(Palette) (Geometry, error) {
	const rings, sectors = 24, 48
	var g Geometry
	for i := range rings + 1 {
		lat := math.Pi * (float64(i)/rings - .5)
		for j := range sectors + 1 {
			lon := 2 * math.Pi * float64(j) / sectors
			p := nt3dmath.Vec3{X: float32(math.Cos(lat) * math.Cos(lon)), Y: float32(math.Cos(lat) * math.Sin(lon)), Z: float32(math.Sin(lat))}
			g.Vertices = append(g.Vertices, Vertex{Position: p, Normal: p, Color: color.RGBA{30, 60, 160, 255}})
			g.Bounds.Include(p)
		}
	}
	for i := range rings {
		for j := range sectors {
			a := uint32(i*(sectors+1) + j)
			b := a + sectors + 1
			g.Indices = append(g.Indices, a, a+1, b, a+1, b+1, b)
		}
	}
	return g, nil
}

func marked(t *testing.T) *Model {
	t.Helper()
	m := New(42, 23, WithRenderMode(Software), WithChrome(Chrome{HideTitle: true, HideFooter: true}))
	t.Cleanup(func() { m.Close() })
	m.SetSeries(globe{})
	red := uint32(0xff2020ff)
	m.SetScatter("mark", Scatter{X: []float32{1.012, -1.012}, Y: []float32{0, 0}, Z: []float32{0, 0}, Color: []uint32{red, red}})
	m.SetAxes(Axes{X: Axis{Hidden: true}, Y: Axis{Hidden: true}, Z: Axis{Hidden: true}})
	m.SetColorLegendVisible(false)
	if m.Err() != nil {
		t.Fatal(m.Err())
	}
	return m
}

func TestOrthographicZoomDoesNotClip(t *testing.T) {
	for _, distance := range []float64{3.4, 1.0, .5, .15} {
		m := marked(t)
		m.SetCamera(Camera{Alpha: 0, Beta: 0, Distance: distance, Projection: Orthographic})
		if m.Err() != nil {
			t.Fatal(m.Err())
		}
		img, mode, err := m.Snapshot(210, 210)
		if err != nil || mode != Software {
			t.Fatal(mode, err)
		}
		if c := color.RGBAModel.Convert(img.At(105, 105)).(color.RGBA); c.R < 180 || c.G > 100 || c.B > 100 {
			t.Errorf("distance %g: the center of the picture is %v, not the mark", distance, c)
		}
		hit := m.Pick(m.plotWidth()/2, m.plotHeight()/2)
		if hit == nil || hit.SeriesName != "mark" || hit.Datum != 0 {
			t.Errorf("distance %g: picking the center gave %+v, not the mark", distance, hit)
		}
	}
}

// legacy is the engine camera as it was built before orthographic views held
// the eye back: the chart's distance as the eye's, and planes in proportion.
func legacy(c Camera) nt3d.Camera {
	return nt3d.Camera{
		Elevation: c.Alpha, Azimuth: c.Beta, Distance: c.Distance, Target: c.Target, Projection: c.Projection,
		Near: c.Distance * (.01 / 3.4), Far: c.Distance * (200 / 3.4),
	}
}

func TestCameraFramingIsUnchanged(t *testing.T) {
	// The default orthographic picture, and every perspective one, is the one
	// drawn before: the same matrix and the same rays.
	cameras := []Camera{DefaultCamera(), {Alpha: -30, Beta: 135, Distance: 6.8}, {Alpha: 89, Distance: 3.4}, {Distance: 1.76}, {Distance: 100}}
	for _, distance := range []float64{.15, 1, 3.4, 50} {
		cameras = append(cameras, Camera{Alpha: 10, Beta: 20, Distance: distance, Projection: Perspective})
	}
	for _, c := range cameras {
		for _, aspect := range []float32{1, 1.5, 2.25} {
			if c.Matrix(aspect) != legacy(c).Matrix(aspect) {
				t.Errorf("%+v at aspect %g: the matrix changed", c, aspect)
			}
		}
		if c.RayFromCell(3, 2, 40, 20, 8, 16) != legacy(c).RayFromCell(3, 2, 40, 20, 8, 16) {
			t.Errorf("%+v: the ray changed", c)
		}
	}
}

func TestOrthographicScaleFollowsDistance(t *testing.T) {
	// Zoomed inside the scene, the picture's scale is still the distance's:
	// a point projects where the old camera put it, however deep it lies.
	for _, distance := range []float64{.15, .5, 1, 1.8} {
		c := Camera{Alpha: 25, Beta: 40, Distance: distance, Target: nt3dmath.Vec3{X: .1, Y: -.2, Z: .05}}
		got, want := c.Matrix(1.6), legacy(c).Matrix(1.6)
		for _, p := range []nt3dmath.Vec3{{}, {X: .1, Y: -.2, Z: .05}, {X: .12, Y: -.18, Z: .07}} {
			gx, gy, depth, ok := got.Project(p, 800, 500)
			wx, wy, _, _ := want.Project(p, 800, 500)
			if abs(gx-wx) > .01 || abs(gy-wy) > .01 {
				t.Errorf("distance %g: %v projects to (%g, %g), want (%g, %g)", distance, p, gx, gy, wx, wy)
			}
			if _ = ok; depth <= 0 || depth >= 1 {
				t.Errorf("distance %g: %v is clipped (depth %g)", distance, p, depth)
			}
		}
		// Every corner of the normalized scene lies between the planes.
		for i := range 8 {
			corner := nt3dmath.Vec3{X: float32(i&1*2 - 1), Y: float32(i>>1&1*2 - 1), Z: float32(i>>2&1*2 - 1)}
			if _, _, depth, _ := got.Project(corner, 800, 500); depth <= 0 || depth >= 1 {
				t.Errorf("distance %g: the corner %v is outside the depth range (%g)", distance, corner, depth)
			}
		}
		r := c.RayFromCell(20, 10, 40, 20, 8, 16)
		for i := range 8 {
			corner := nt3dmath.Vec3{X: float32(i&1*2 - 1), Y: float32(i>>1&1*2 - 1), Z: float32(i>>2&1*2 - 1)}
			if corner.Sub(r.Origin).Dot(r.Direction) <= 0 {
				t.Errorf("distance %g: the ray starts beyond the corner %v", distance, corner)
			}
		}
	}
}
