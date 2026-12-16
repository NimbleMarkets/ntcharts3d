// ntcharts3d - Copyright (c) 2026 Neomantra Corp.

package ntcharts3d

import (
	"slices"
	"strings"
)

// KeyMap binds actions to names returned by tea.KeyPressMsg.String.
// An empty slice disables the action. KeyMap{} disables all keyboard input.
type KeyMap struct {
	OrbitLeft, OrbitRight, OrbitUp, OrbitDown []string
	ZoomIn, ZoomOut                           []string
	CycleRenderer                             []string // Optional. The default key map leaves this unbound.
	ToggleRotate, ToggleProjection            []string
	TogglePicture, ToggleLegend, Quit         []string
}

// DefaultKeyMap returns a fresh copy of the chart's standard bindings.
func DefaultKeyMap() KeyMap {
	return KeyMap{
		OrbitLeft: []string{"left", "h"}, OrbitRight: []string{"right", "l"},
		OrbitUp: []string{"up", "k"}, OrbitDown: []string{"down", "j"},
		ZoomIn: []string{"+", "="}, ZoomOut: []string{"-", "_"},
		ToggleRotate: []string{"r"}, ToggleProjection: []string{"o"},
		TogglePicture: []string{"g"}, ToggleLegend: []string{"v"},
		Quit: []string{"q", "ctrl+c"},
	}
}

type keyAction string

const (
	orbitLeft        keyAction = "orbit left"
	orbitRight       keyAction = "orbit right"
	orbitUp          keyAction = "orbit up"
	orbitDown        keyAction = "orbit down"
	zoomIn           keyAction = "zoom in"
	zoomOut          keyAction = "zoom out"
	toggleRotate     keyAction = "rotate"
	toggleProjection keyAction = "projection"
	cycleRenderer    keyAction = "renderer"
	togglePicture    keyAction = "glyph"
	toggleLegend     keyAction = "legend"
	quitChart        keyAction = "quit"
)

// WithKeyMap selects the initial keyboard bindings.
func WithKeyMap(keys KeyMap) Option { return func(m *Model) { m.SetKeyMap(keys) } }

// SetKeyMap replaces the keyboard bindings and updates the footer hints.
// If a key appears in multiple actions, the first action in KeyMap takes it.
func (m *Model) SetKeyMap(k KeyMap) {
	m.keys = make(map[string]keyAction)
	hints := []string{"  drag orbit", "shift pan", "wheel zoom"}
	defaults := DefaultKeyMap()
	// The compact default footer shows mouse gestures and the four toggles.
	// Include keyboard navigation and quit hints when those keys are remapped.
	for _, binding := range []struct {
		action            keyAction
		keys, omitIfEqual []string
	}{
		{orbitLeft, k.OrbitLeft, defaults.OrbitLeft}, {orbitRight, k.OrbitRight, defaults.OrbitRight},
		{orbitUp, k.OrbitUp, defaults.OrbitUp}, {orbitDown, k.OrbitDown, defaults.OrbitDown},
		{zoomIn, k.ZoomIn, defaults.ZoomIn}, {zoomOut, k.ZoomOut, defaults.ZoomOut},
		{cycleRenderer, k.CycleRenderer, nil},
		{toggleRotate, k.ToggleRotate, nil}, {toggleProjection, k.ToggleProjection, nil},
		{togglePicture, k.TogglePicture, nil}, {toggleLegend, k.ToggleLegend, nil}, {quitChart, k.Quit, defaults.Quit},
	} {
		var active []string
		for _, key := range binding.keys {
			if _, used := m.keys[key]; !used {
				m.keys[key] = binding.action
				active = append(active, key)
			}
		}
		if len(active) > 0 && !slices.Equal(active, binding.omitIfEqual) {
			hints = append(hints, strings.Join(active, "/")+" "+string(binding.action))
		}
	}
	m.keyHints = strings.Join(hints, " · ")
}
