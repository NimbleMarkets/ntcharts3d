//go:build webgpu

// ntcharts3d - Copyright (c) 2026 Neomantra Corp.

package ntcharts3d

import (
	"image/color"
	"testing"

	"nimbleterminal.dev/nt3d"
)

func TestGPUVolumeSeries(t *testing.T) {
	checkVolumeProjection(t, WebGPU)
	m := New(81, 41, WithRenderMode(WebGPU))
	defer m.Close()
	m.SetPalette([]color.Color{color.Black, color.White})
	s, err := NewVolumeSeries("density", nt3d.VolumeGrid{Size: [3]int{3, 3, 3}, Float32: []float32{13: 2.75, 26: 0}})
	if err != nil {
		t.Fatal(err)
	}
	centre := func() uint32 {
		m.SetSeries(s)
		img, mode, err := m.Snapshot(161, 161)
		if err != nil || mode != WebGPU {
			t.Fatalf("GPU snapshot: %v %v", mode, err)
		}
		r, _, _, _ := img.At(80, 80).RGBA()
		return r
	}
	s.Style.Range = [2]float32{0, 2.75}
	bright := centre()
	original := s.Volume
	empty, err := NewVolumeSeries("density", nt3d.VolumeGrid{Size: [3]int{3, 3, 3}, Float32: make([]float32, 27)})
	if err != nil {
		t.Fatal(err)
	}
	s.Volume = empty.Volume
	if dark := centre(); bright < 30000 || dark != 0 {
		t.Fatalf("voxel edit: %d -> %d", bright, dark)
	}
	s.Volume = original
	s.Style.Range = [2]float32{3, 4}
	if dark := centre(); bright < 30000 || dark != 0 {
		t.Fatalf("window edit: %d -> %d", bright, dark)
	}
}
