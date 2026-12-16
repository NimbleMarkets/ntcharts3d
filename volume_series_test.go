// ntcharts3d - Copyright (c) 2026 Neomantra Corp.

package ntcharts3d

import (
	"context"
	"fmt"
	"image"
	"image/color"
	"testing"

	"nimbleterminal.dev/nt3d"
	nt3dmath "nimbleterminal.dev/nt3d/math"
)

func ExampleNewVolumeSeries() {
	m := New(80, 30, WithRenderMode(Software))
	defer m.Close()
	s, err := NewVolumeSeries("density", nt3d.VolumeGrid{
		Size: [3]int{2, 2, 2}, Spacing: nt3dmath.Vec3{X: 1, Y: 1, Z: 3},
		Int16: []int16{-1024, 1, 2, 3, 4, 5, 6, 4095},
	})
	if err != nil {
		panic(err)
	}
	m.SetSeries(s)
	fmt.Println(m.Bounds().Max.Z)
	// Change the window, keeping the same samples.
	s.Style.Range = [2]float32{-100, 500}
	m.SetSeries(s)
	img, _, err := m.Snapshot(200, 150)
	if err != nil {
		panic(err)
	}
	fmt.Println(img.Bounds())
	// Output:
	// 4.5
	// (0,0)-(200,150)
}

func TestVolumeChart(t *testing.T) {
	m := New(81, 41, WithRenderMode(Software))
	defer m.Close()
	grid := nt3d.VolumeGrid{Size: [3]int{5, 5, 5}, Int16: make([]int16, 125)}
	grid.Int16[62] = 4095
	grid.Int16[0] = -1024
	m.SetVolume("field", grid)
	if m.Err() != nil {
		t.Fatal(m.Err())
	}
	grid.Int16[62] = 0
	f := m.frame()
	vol := engineFrame(f).Draws[0].Geometry.Volume
	if vol == nil || m.Bounds() != vol.Bounds() {
		t.Fatal("volume bounds")
	}
	if len(f.ColorLegends) != 1 || f.ColorLegends[0].Min != -1024 || f.ColorLegends[0].Max != 4095 {
		t.Fatal(f.ColorLegends)
	}
	hit := m.Pick(m.plotWidth()/2, m.plotHeight()/2)
	if hit == nil || hit.Datum != 62 || hit.SeriesName != "field" || !hit.Voxel.Valid || hit.Voxel.Index != ([3]int{2, 2, 2}) || hit.Voxel.Value != 4095 {
		t.Fatal("maximum", hit)
	}
	m.setHover(hit)
	if msg := m.hoverChange(nil)().(HoverMsg); msg.Voxel != hit.Voxel {
		t.Fatal(msg)
	}
	m.SetColorDomain(&Range{Min: 0, Max: 4095})
	m.SetPalette([]color.Color{color.Black, color.White})
	before := engineFrame(m.frame()).Draws[0].Geometry
	if before.Volume != vol || before.VolumeStyle.Range != ([2]float32{0, 4095}) || len(before.VolumeStyle.Transfer) != 2 {
		t.Fatal("lost volume or palette")
	}
	snapshot := func() image.Image {
		img, _, err := m.Snapshot(121, 121)
		if err != nil {
			t.Fatal(err)
		}
		return img
	}
	bright := snapshot()
	m.SetVolume("field", grid)
	dark := snapshot()
	r, _, _, _ := bright.At(60, 60).RGBA()
	x, _, _, _ := dark.At(60, 60).RGBA()
	if r < 30000 || x != 0 {
		t.Fatalf("centre pixel failed to track 16-bit sample: %d -> %d", r, x)
	}
	m.SetColorDomain(nil)
	m.SetScatter("points", Scatter{X: []float32{0}, Y: []float32{0}, Z: []float32{123}})
	m.SetSharedColorDomain(true)
	f = m.frame()
	if m.Err() != nil || len(f.ColorLegends) != 1 || f.ColorLegends[0].Max != 123 || engineFrame(f).Draws[0].Geometry.VolumeStyle.Range != ([2]float32{-1024, 123}) {
		t.Fatal(m.Err(), f.ColorLegends)
	}
}

func TestVolumeSpatial(t *testing.T) {
	m := New(81, 41, WithRenderMode(Software))
	defer m.Close()
	grid := nt3d.VolumeGrid{Size: [3]int{3, 3, 3}, Origin: nt3dmath.Vec3{X: 10, Y: 20, Z: 30}, Spacing: nt3dmath.Vec3{X: 1, Y: 2, Z: 3}, Axes: [3]nt3dmath.Vec3{{Y: 1}, {X: -1}, {Z: 1}}, Uint16: make([]uint16, 27)}
	grid.Uint16[13] = 60000
	s, err := NewVolumeSeries("rotated", grid)
	if err != nil {
		t.Fatal(err)
	}
	m.SetSeries(s)
	b := m.Bounds()
	if b.Min != (nt3dmath.Vec3{X: 5, Y: 19.5, Z: 28.5}) || b.Max != (nt3dmath.Vec3{X: 11, Y: 22.5, Z: 37.5}) {
		t.Fatal(b)
	}
	m.SetPlotAspect(nt3dmath.Vec3{X: 1, Y: 1, Z: 1})
	hit := func() *PickMsg { return m.Pick(m.plotWidth()/2, m.plotHeight()/2) }
	if h := hit(); h == nil || h.Voxel.Value != 60000 {
		t.Fatal(h)
	}
	m.SetAxes(Axes{X: Axis{Range: &Range{Min: 50, Max: 60}}})
	if h := hit(); h != nil {
		t.Fatal("outside plot", h)
	}
	m.SetAxes(Axes{X: Axis{Range: &Range{Min: 5, Max: 6.5}}})
	if h := hit(); h == nil || h.Position.X > 6.501 || h.Voxel.Value != 0 {
		t.Fatal("partial clip", h)
	}
	if len(engineFrame(m.frame()).Draws[0].Clip) != 6 {
		t.Fatal("missing plot clip")
	}
}

type chartSource struct{}

func (chartSource) ReadVolume(ctx context.Context, start, size [3]int, dst nt3d.VolumeSamples) error {
	for i := range dst.Float32 {
		dst.Float32[i] = 2.75
	}
	return ctx.Err()
}
func TestVolumeSourceAndLabels(t *testing.T) {
	m := New(61, 31, WithRenderMode(Software))
	defer m.Close()
	size := [3]int{3, 3, 3}
	s, err := NewVolumeSeries("field", nt3d.VolumeGrid{Size: size, Format: nt3d.VolumeFloat32, Range: [2]float32{0, 3}, Source: chartSource{}})
	if err != nil {
		t.Fatal(err)
	}
	labels := make([]byte, 27)
	labels[13] = 7
	s.Labels, err = nt3d.NewVolumeLabels(size, labels)
	if err != nil {
		t.Fatal(err)
	}
	s.Pick = &nt3d.VolumePick{Find: nt3d.VolumeFindLabel, Label: 7}
	m.SetSeries(s)
	if m.Err() != nil {
		t.Fatal(m.Err())
	}
	hit := m.Pick(m.plotWidth()/2, m.plotHeight()/2)
	if hit == nil || hit.Voxel.Label != 7 || hit.Voxel.Value != 2.75 {
		t.Fatal(hit)
	}
	rev := m.revision
	s.Style.Step = -1
	m.SetSeries(s)
	if m.Err() == nil || m.revision != rev {
		t.Fatal("invalid style committed")
	}
	m.SetVolume("field", nt3d.VolumeGrid{})
	if m.Err() == nil || m.revision != rev {
		t.Fatal("invalid grid committed")
	}
}

func TestVolumeStyle(t *testing.T) {
	m := New(81, 41, WithRenderMode(Software))
	defer m.Close()
	s, err := NewVolumeSeries("constant", nt3d.VolumeGrid{Size: [3]int{2, 2, 2}, Uint8: []byte{5, 5, 5, 5, 5, 5, 5, 5}})
	if err != nil {
		t.Fatal(err)
	}
	s.Style.Mode = nt3d.VolumeComposite
	s.Style.Sections = []nt3d.VolumeSection{
		{Plane: nt3d.ClipPlane{Facing: true}, Hollow: true},
		{Plane: nt3d.ClipPlane{Facing: true}, Opacity: 1},
	}
	s.Pick = &nt3d.VolumePick{Find: nt3d.VolumeFindSection, Section: 1}
	m.SetSeries(s)
	if m.Err() != nil {
		t.Fatal(m.Err())
	}
	frame := m.frame()
	d, ok := frame.Geometry[0].VolumeDraw(frame.Bounds)
	style := d.Geometry.VolumeStyle
	if !ok || len(style.Opacity) != 2 || len(style.Transfer) != 1 || style.Transfer[0].Color != m.colors.At(.5) {
		t.Fatal(style)
	}
	if h := m.Pick(m.plotWidth()/2, m.plotHeight()/2); h == nil || h.Voxel.Value != 5 {
		t.Fatal(h)
	}
	s.Style.Transfer = []nt3d.VolumeStop{{Color: color.RGBA{R: 200, A: 255}}}
	m.SetSeries(s)
	m.SetColorDomain(&Range{Min: -10, Max: 10})
	if m.Err() != nil || len(m.frame().ColorLegends) != 0 || engineFrame(m.frame()).Draws[0].Geometry.VolumeStyle.Transfer[0] != s.Style.Transfer[0] {
		t.Fatal("custom transfer lost or mislabelled", m.Err())
	}
}

func TestPerspectiveVolumeScale(t *testing.T) {
	checkVolumeProjection(t, Software)
}

func checkVolumeProjection(t *testing.T, mode RenderMode) {
	m := New(81, 41, WithRenderMode(mode), WithBackground(color.Black))
	defer m.Close()
	m.SetPalette([]color.Color{color.Black, color.White})
	// A bright column away from the optical axis must land on its axis tick.
	const n = 65
	data := make([]float32, n*n*n)
	for z := range n {
		for y := 28; y <= 36; y++ {
			for x := 44; x <= 52; x++ {
				data[x+n*(y+n*z)] = 1
			}
		}
	}
	m.SetVolume("column", nt3d.VolumeGrid{Size: [3]int{n, n, n}, Float32: data})
	c := DefaultCamera()
	c.Alpha, c.Beta = 89, 0
	for _, aspect := range []nt3dmath.Vec3{{}, {X: 2, Y: 1, Z: 1}} {
		m.SetPlotAspect(aspect)
		for _, p := range []Projection{Orthographic, Perspective, Orthographic} {
			c.Projection = p
			m.SetCamera(c)
			f := m.frameSized(241, 241, 1, mode)
			x, y, _, ok := f.Matrix.Project(nt3dmath.Vec3{X: 48, Y: 32, Z: 32}, 241, 241)
			if !ok {
				t.Fatal("column outside plot")
			}
			img, actual, err := m.Snapshot(241, 241)
			if err != nil || actual != mode {
				t.Fatalf("snapshot %v: %v", actual, err)
			}
			r, _, _, _ := img.At(int(x), int(y)).RGBA()
			if r < 30000 {
				t.Fatalf("%v aspect %v: dark column at %v %v", p, aspect, x, y)
			}
			h, pos, _, ok := f.Geometry[0].volume.pick(f, x, y)
			if !ok || h.Value != 1 || pos.X < 43 || pos.X > 53 {
				t.Fatalf("%v aspect %v: picked %v at %v", p, aspect, h, pos)
			}
		}
	}
}
