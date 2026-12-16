// ntcharts3d - Copyright (c) 2026 Neomantra Corp.

package main

import (
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/NimbleMarkets/ntcharts3d"
)

func TestVolumeTab(t *testing.T) {
	scene := ntcharts3d.New(80, 30, ntcharts3d.WithRenderMode(ntcharts3d.Software))
	defer scene.Close()
	g := &gallery{scene: scene, points: 10}
	key := tea.KeyPressMsg{Code: '6', Text: "6"}
	g.Update(key)
	if scene.Err() != nil || g.volume.Volume == nil || scene.Bounds() != g.volume.Volume.Bounds() {
		t.Fatalf("loading helix: %v, bounds %v", scene.Err(), scene.Bounds())
	}
	if d := scene.ColorDomain(); d == nil || d.Min != 0 || d.Max != 1 {
		t.Fatal("density domain", d)
	}
	first := g.volume.Volume
	g.Update(tea.KeyPressMsg{Code: tea.KeyTab})
	if g.tab != 0 || scene.ColorDomain().Min != -1 || scene.Err() != nil {
		t.Fatal("return to scatter", g.tab, scene.Err())
	}
	g.Update(key)
	if g.volume.Volume != first || scene.Bounds() != first.Bounds() || scene.Err() != nil {
		t.Fatal("reload helix", scene.Err())
	}
}
