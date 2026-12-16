// ntcharts3d - Copyright (c) 2026 Neomantra Corp.

package ntcharts3d

import (
	tea "charm.land/bubbletea/v2"
	"errors"
	"strings"
	"testing"
)

func TestCycleRendererKey(t *testing.T) {
	m := New(80, 24)
	defer m.Close()
	key := tea.KeyPressMsg{Code: 'm', Text: "m"}
	m.Update(key)
	if m.RenderMode() != WebGPU {
		t.Fatal("unexpected default renderer binding")
	}
	keys := DefaultKeyMap()
	keys.CycleRenderer = []string{"m"}
	m.SetKeyMap(keys)
	if !strings.Contains(m.Footer(), "m renderer") {
		t.Fatal(m.Footer())
	}
	camera := m.Camera()
	for _, want := range []RenderMode{Software, Wireframe, WebGPU} {
		m.Update(key)
		if m.RenderMode() != want || m.RequestedRenderMode() != want || m.Camera() != camera {
			t.Fatalf("wanted %v, got %s", want, m.Title())
		}
	}
	m.renderMode = Software // automatic fallback with WebGPU still requested
	m.Update(key)
	m.Update(rendered{id: m.id, renderMode: Software, err: errors.New("late GPU failure")})
	if m.RenderMode() != Wireframe {
		t.Fatal(m.Title())
	}
}
