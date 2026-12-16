//go:build nt3dvolumes

// ntcharts3d - Copyright (c) 2026 Neomantra Corp.

package ntcharts3d

import (
	"fmt"
	"image/color"
	"slices"

	tea "charm.land/bubbletea/v2"
	"nimbleterminal.dev/nt3d"
	nt3dmath "nimbleterminal.dev/nt3d/math"
)

// VolumeSeries draws one scalar grid in chart coordinates. The zero style
// maps maximum intensity through the chart palette. Style.Transfer opts
// out of the chart palette, shared color domain and legend. Supply Pick to
// override the default maximum (MIP) or opacity (composite) hit.
// Keep the volume, labels, pick settings and style slices immutable after SetSeries.
type VolumeSeries struct {
	SeriesName string
	Volume     *nt3d.Volume
	Style      nt3d.VolumeStyle
	Labels     *nt3d.VolumeLabels
	Pick       *nt3d.VolumePick
}

// NewVolumeSeries validates and copies a dense grid. A brick source is
// shared and must stay available while the series or its frames are used.
func NewVolumeSeries(name string, grid nt3d.VolumeGrid) (VolumeSeries, error) {
	grid.Uint8 = slices.Clone(grid.Uint8)
	grid.Int16 = slices.Clone(grid.Int16)
	grid.Uint16 = slices.Clone(grid.Uint16)
	grid.Float32 = slices.Clone(grid.Float32)
	vol, err := nt3d.NewVolume(grid)
	if err != nil {
		return VolumeSeries{}, err
	}
	return VolumeSeries{SeriesName: name, Volume: vol}, nil
}

// SetVolume installs a palette-mapped maximum intensity projection.
// For style edits reuse a VolumeSeries with SetSeries.
func (m *Model) SetVolume(name string, grid nt3d.VolumeGrid) tea.Cmd {
	s, err := NewVolumeSeries(name, grid)
	if err != nil {
		m.err = err
		return nil
	}
	return m.SetSeries(s)
}

func (s VolumeSeries) Name() string { return s.SeriesName }
func (s VolumeSeries) Geometry(cs Palette) (Geometry, error) {
	if s.Volume == nil {
		return Geometry{}, fmt.Errorf("ntcharts3d: nil volume")
	}
	lo, hi := s.Volume.Range()
	if s.Style.Range != ([2]float32{}) {
		lo, hi = s.Style.Range[0], s.Style.Range[1]
	}
	return s.GeometryWithColorDomain(cs, lo, hi)
}

func (s VolumeSeries) GeometryWithColorDomain(cs Palette, lo, hi float32) (Geometry, error) {
	if s.Volume == nil {
		return Geometry{}, fmt.Errorf("ntcharts3d: nil volume")
	}
	g := Geometry{Bounds: s.Volume.Bounds()}
	style := s.Style
	if len(style.Transfer) == 0 {
		if len(cs) == 0 || !validFloat(lo, hi) || lo > hi || (style.Range[0] == style.Range[1] && style.Range[0] != 0) {
			return Geometry{}, fmt.Errorf("ntcharts3d: invalid volume palette or range")
		}
		g.ColorMin, g.ColorMax, g.HasColorRange = lo, hi, true
		// A constant series uses the palette midpoint like the other series.
		if lo == hi {
			style.Range = [2]float32{}
			cs = Palette{cs.At(.5)}
		} else {
			style.Range = [2]float32{lo, hi}
		}
		// Composite opaque palettes would hide everything behind the first
		// sample. Use scalar opacity unless the caller supplies an opacity curve.
		if style.Mode == nt3d.VolumeComposite && len(style.Opacity) == 0 {
			style.Opacity = []nt3d.VolumeOpacityStop{{Value: 0}, {Value: 1, Opacity: 1}}
		}
		n := min(len(cs), nt3d.MaxVolumeStops)
		style.Transfer = make([]nt3d.VolumeStop, 0, n)
		for i := range n {
			v := float64(i) / float64(max(n-1, 1))
			c := color.NRGBAModel.Convert(cs.At(v)).(color.NRGBA)
			style.Transfer = append(style.Transfer, nt3d.VolumeStop{Value: float32(v), Color: color.RGBA(c)})
		}
	}
	pick := nt3d.VolumePick{Find: nt3d.VolumeFindMaximum}
	if style.Mode == nt3d.VolumeComposite {
		pick.Find = nt3d.VolumeFindOpacity
	}
	if s.Pick != nil {
		pick = *s.Pick
		if pick.Node != 0 || pick.Depth != 0 || pick.Find > nt3d.VolumeFindLabel || !(pick.Threshold >= 0 && pick.Threshold <= 1) {
			return Geometry{}, fmt.Errorf("ntcharts3d: invalid volume pick")
		}
	}
	layer := &chartVolume{geometry: nt3d.Geometry{Volume: s.Volume, VolumeLabels: s.Labels, VolumeStyle: style, Bounds: g.Bounds}, query: pick}
	if err := layer.geometry.Validate(); err != nil {
		return Geometry{}, err
	}
	g.volume = layer
	return g, nil
}

type chartVolume struct {
	geometry nt3d.Geometry
	query    nt3d.VolumePick
}

// VolumeDraw gives a custom renderer the volume and axis clipping of this
// geometry. Pass the frame's Bounds. The returned draw is read-only.
func (g Geometry) VolumeDraw(bounds nt3dmath.AABB) (nt3d.Draw, bool) {
	if g.volume == nil {
		return nt3d.Draw{}, false
	}
	return g.volume.draw(bounds), true
}

func (v *chartVolume) count() int64 {
	n := v.geometry.Volume.Size()
	return int64(n[0]) * int64(n[1]) * int64(n[2])
}

// Fixed axis ranges cut the draw in data coordinates, independently of
// the style's own section planes. Render and hit testing use the same cut.
func (v *chartVolume) draw(b nt3dmath.AABB) nt3d.Draw {
	d := nt3d.Draw{Geometry: v.geometry}
	if b.IsValid() && (!contains(b, v.geometry.Bounds.Min) || !contains(b, v.geometry.Bounds.Max)) {
		d.Clip = []nt3d.ClipPlane{
			{Normal: nt3dmath.Vec3{X: 1}, Offset: b.Min.X}, {Normal: nt3dmath.Vec3{X: -1}, Offset: -b.Max.X},
			{Normal: nt3dmath.Vec3{Y: 1}, Offset: b.Min.Y}, {Normal: nt3dmath.Vec3{Y: -1}, Offset: -b.Max.Y},
			{Normal: nt3dmath.Vec3{Z: 1}, Offset: b.Min.Z}, {Normal: nt3dmath.Vec3{Z: -1}, Offset: -b.Max.Z},
		}
	}
	return d
}

// Clip planes are in frame space. The plot transform scales and translates
// each axis independently, so the six normals stay unchanged.
func (v *chartVolume) frameDraw(f Frame) nt3d.Draw {
	d := v.draw(f.Bounds)
	d.World = f.plot
	if len(d.Clip) != 0 && f.plot != (nt3dmath.Mat4{}) {
		for i, p := range d.Clip {
			d.Clip[i].Offset = p.Normal.Dot(f.plot.Point(p.Normal.Scale(p.Offset)))
		}
	}
	return d
}

func (v *chartVolume) pick(f Frame, x, y float32) (VoxelHit, nt3dmath.Vec3, float32, bool) {
	frame := engineView(f)
	frame.Draws = []nt3d.Draw{v.frameDraw(f)}
	hit, ok := frame.PickVolume(x, y, v.query)
	if !ok {
		return VoxelHit{}, nt3dmath.Vec3{}, 0, false
	}
	i, n := hit.Index, hit.Volume.Size()
	offset := int64(i[0]) + int64(n[0])*(int64(i[1])+int64(n[1])*int64(i[2]))
	return VoxelHit{Valid: true, Offset: offset, Index: i, Value: hit.Value, Sample: hit.Sample, Label: hit.Label}, hit.Local, hit.Depth, true
}
