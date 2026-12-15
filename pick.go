// ntcharts3d - Copyright (c) 2026 Neomantra Corp.

package ntcharts3d

import (
	"fmt"
	"math"

	tea "charm.land/bubbletea/v2"

	nt3dmath "nimbleterminal.dev/nt3d/math"
)

// VoxelHit records a volume pick. Value is the stored sample at Index;
// Sample is interpolated at the precise hit. Valid is false for other series.
type VoxelHit struct {
	Valid         bool
	Offset        int64 // X-fastest linear index, even on 32-bit platforms.
	Index         [3]int
	Value, Sample float32
	Label         uint8
}

// PickMsg identifies a clicked datum. SeriesIndex is the zero-based series
// position at the time of the pick. SeriesName comes from the setter or Series.Name.
type PickMsg struct {
	ModelID     uint64
	SeriesIndex int
	SeriesName  string
	Voxel       VoxelHit
	Datum       int
	Position    nt3dmath.Vec3
	Label       string
}

// HoverMsg reports a change of hovered datum. When Active is false, only ModelID is set.
type HoverMsg struct {
	ModelID     uint64
	SeriesIndex int
	SeriesName  string
	Voxel       VoxelHit
	Datum       int
	Position    nt3dmath.Vec3
	Label       string
	Active      bool
}

// Hover returns a copy of the current hover, or nil when no datum is hovered.
func (m *Model) Hover() *PickMsg {
	if m.hover == nil {
		return nil
	}
	hit := *m.hover
	return &hit
}

func (m *Model) hoverChange(previous *PickMsg) tea.Cmd {
	hit := m.hover
	if hit == previous || (hit != nil && previous != nil && hit.SeriesIndex == previous.SeriesIndex && hit.Datum == previous.Datum && hit.Voxel.Index == previous.Voxel.Index) {
		return nil
	}
	msg := HoverMsg{ModelID: m.id}
	if hit != nil {
		msg = HoverMsg{ModelID: m.id, Active: true, SeriesIndex: hit.SeriesIndex, SeriesName: hit.SeriesName,
			Datum: hit.Datum, Position: hit.Position, Label: hit.Label, Voxel: hit.Voxel}
	}
	return func() tea.Msg { return msg }
}

func (m *Model) clearHover() tea.Cmd {
	previous := m.hover
	m.hover = nil
	return m.hoverChange(previous)
}

// Pick finds a datum at cell coordinates relative to the plot, or returns nil.
// Points use projected radii with a minimum tolerance based on cell size.
// Above MaxPickPoints total points, line segments, and arrows, only bars and
// surface vertices are tested. Lines and arrows use their projected strokes.
// Volume hits use the chart ray and plot bounds. Datum is -1 if the linear
// offset cannot fit in an int. Voxel.Offset always retains the full index.
// Bars use ray/box intersections; surfaces use nearby grid vertices.
func (m *Model) Pick(x, y int) *PickMsg {
	plotCols := m.plotWidth()
	if x < 0 || y < 0 || x >= plotCols || y >= m.plotHeight() {
		return nil
	}
	f := m.frame()
	px, py := (float32(x)+.5)*float32(f.Width)/float32(plotCols), (float32(y)+.5)*float32(f.Height)/float32(m.plotHeight())
	count := 0
	for _, s := range m.series {
		count += len(s.geometry.Points) + len(s.geometry.Arrows) + len(s.geometry.Lines)/2
	}
	best := float32(math.Inf(1))
	var hit *PickMsg
	set := func(si, idx int, p nt3dmath.Vec3, d float32) {
		if d >= best {
			return
		}
		best = d
		label := m.datumLabel(si, idx)
		hit = &PickMsg{ModelID: m.id, SeriesIndex: si, SeriesName: m.series[si].name, Datum: idx, Position: p, Label: label}
	}
	test := func(si, idx int, p nt3dmath.Vec3, radius float32) {
		if m.clipsPlot() && !contains(f.Bounds, p) {
			return
		}
		sx, sy, depth, ok := f.Matrix.Project(p, f.Width, f.Height)
		if !ok {
			return
		}
		tolerance := max(radius, float32(f.Width)/float32(plotCols)*.6)
		dx, dy := sx-px, sy-py
		if dx*dx+dy*dy <= tolerance*tolerance {
			set(si, idx, p, depth)
		}
	}
	testStroke := func(si, datum int, a, b nt3dmath.Vec3, width, head float32) {
		projected, ok := projectStroke(f, a, b)
		if !ok {
			return
		}
		rx, ry := px-projected.a.x, py-projected.a.y
		along := rx*projected.dx + ry*projected.dy
		side := abs(-rx*projected.dy + ry*projected.dx)
		tolerance := max(lineWidth(width)*.5, float32(f.Width)/float32(plotCols)*.6)
		hl, hw := projected.head(head, lineWidth(width))
		if hl > 0 && along > projected.length-hl && along <= projected.length {
			tolerance = max(tolerance, hw*(projected.length-along)/hl)
		}
		if along < -tolerance || along > projected.length+tolerance || side > tolerance {
			return
		}
		t := float32(0)
		if projected.length > 1e-5 {
			t = max(0, min(1, along/projected.length))
		}
		param := projected.worldT(t)
		p := a.Scale(1 - param).Add(b.Scale(param))
		set(si, datum, p, projected.a.z*(1-t)+projected.b.z*t)
	}
	cw, ch := m.pic.CellPixelSize()
	r := m.camera.RayFromCell(x, y, plotCols, m.plotHeight(), cw, ch)
	r = m.plotTransform().inverseRay(r)
	for si, entry := range m.series {
		g := entry.geometry
		if g.volume != nil {
			if voxel, p, depth, ok := g.volume.pick(f, px, py); ok && depth < best {
				datum := int(voxel.Offset)
				if int64(datum) != voxel.Offset {
					datum = -1
				}
				set(si, datum, p, depth)
				hit.Voxel = voxel
				hit.Label = fmt.Sprintf("%v = %g", voxel.Index, voxel.Value)
			}
			continue
		}
		if count <= MaxPickPoints {
			for _, p := range g.Points {
				test(si, p.Datum, p.Position, p.Radius)
			}
		}
		if count <= MaxPickPoints {
			for i := 0; i+1 < len(g.Lines); i += 2 {
				a, b := g.Lines[i], g.Lines[i+1]
				if m.clipsPlot() {
					var ok bool
					a, b, ok = clipLine(a, b, f.Bounds)
					if !ok {
						continue
					}
				}
				testStroke(si, i/2, a.Position, b.Position, g.LineWidth, 0)
			}
			for _, a := range g.Arrows {
				if m.clipsPlot() {
					var ok bool
					a, ok = clipArrow(a, f.Bounds)
					if !ok {
						continue
					}
				}
				testStroke(si, a.Datum, a.Start, a.End, a.Width, a.HeadSize)
			}
		}
		for i, v := range g.Vertices {
			test(si, i, v.Position, 2)
		}
		for _, b := range g.Boxes {
			visibleBox := b
			if m.clipsPlot() {
				var ok bool
				visibleBox, ok = clipBox(b, f.Bounds)
				if !ok {
					continue
				}
			}
			if t, ok := rayBox(r, visibleBox); ok {
				p := r.Origin.Add(r.Direction.Scale(t))
				_, _, depth, visible := f.Matrix.Project(p, f.Width, f.Height)
				if visible {
					value := b.Min.Z + b.Size.Z
					if b.Min.Z < 0 {
						value = b.Min.Z
					}
					set(si, b.Datum, nt3dmath.Vec3{X: b.Min.X + .4, Y: b.Min.Y + .4, Z: value}, depth)
				}
			}
		}
	}
	return hit
}

func rayBox(r nt3dmath.Ray, b Box) (float32, bool) {
	lo, hi := float32(0), float32(math.Inf(1))
	o := []float32{r.Origin.X, r.Origin.Y, r.Origin.Z}
	d := []float32{r.Direction.X, r.Direction.Y, r.Direction.Z}
	a := []float32{b.Min.X, b.Min.Y, b.Min.Z}
	s := []float32{b.Size.X, b.Size.Y, b.Size.Z}
	for i := range 3 {
		if d[i] == 0 {
			if o[i] < a[i] || o[i] > a[i]+s[i] {
				return 0, false
			}
			continue
		}
		x, y := (a[i]-o[i])/d[i], (a[i]+s[i]-o[i])/d[i]
		if x > y {
			x, y = y, x
		}
		lo = max(lo, x)
		hi = min(hi, y)
		if hi < lo {
			return 0, false
		}
	}
	return lo, true
}
