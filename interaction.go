// ntcharts3d - Copyright (c) 2026 Neomantra Corp.

package ntcharts3d

import (
	"fmt"
	"math"
	"time"

	tea "charm.land/bubbletea/v2"
	nt3dmath "nimbleterminal.dev/nt3d/math"
	picture "nimbleterminal.dev/ntpicture"
)

func (m *Model) mouse(msg tea.MouseMsg) tea.Cmd {
	z := m.zones.Get(m.zoneID)
	event := msg.Mouse()
	inside := z.InBounds(msg)
	x, y := z.Pos(msg)
	inside = inside && x < m.plotWidth()
	switch msg.(type) {
	case tea.MouseReleaseMsg:
		wasClick := m.drag && !m.moved
		m.drag = false
		if wasClick && inside {
			cmd := m.setHover(m.Pick(x, y))
			if m.hover != nil {
				pick := *m.hover
				return tea.Batch(cmd, func() tea.Msg { return pick })
			}
			return cmd
		}
		return nil
	case tea.MouseClickMsg:
		if inside && event.Button == tea.MouseLeft {
			m.drag = true
			m.moved = false
			m.lastX, m.lastY = event.X, event.Y
		}
		return nil
	case tea.MouseWheelMsg:
		if !inside {
			return nil
		}
		if step := m.interaction.wheelStep(); event.Button == tea.MouseWheelUp {
			m.camera.Distance *= step
		} else {
			m.camera.Distance /= step
		}
	case tea.MouseMotionMsg:
		if m.drag {
			dx, dy := event.X-m.lastX, event.Y-m.lastY
			m.lastX, m.lastY = event.X, event.Y
			if dx == 0 && dy == 0 {
				return nil
			}
			m.moved = true
			if event.Mod&tea.ModShift != 0 {
				_, r, u, _ := m.camera.basis()
				cw, ch := m.pic.CellPixelSize()
				h := float32(m.camera.Distance)
				if m.camera.Projection == Perspective {
					h *= float32(2 * math.Tan(math.Pi/8))
				}
				next := m.camera
				next.Target = next.Target.Add(r.Scale(-float32(dx) * float32(cw) * h / float32(m.plotHeight()*ch)).Add(u.Scale(float32(dy) * h / float32(m.plotHeight()))))
				if next.engineCamera(1).Validate() == nil {
					m.camera.Target = next.Target
				}
			} else {
				// The scene follows the pointer on both axes: the camera
				// moves against a horizontal drag and with a vertical one.
				m.camera.Beta -= float64(dx) * 2
				m.camera.Alpha += float64(dy) * 2
			}
		} else {
			if inside {
				return m.setHover(m.Pick(x, y))
			}
			return m.setHover(nil)
		}
	default:
		return nil
	}
	m.hover = nil
	return m.cameraInput()
}

// Orbit changes camera elevation and azimuth by the given degrees.
func (m *Model) Orbit(dAlpha, dBeta float64) tea.Cmd {
	m.camera.Alpha += dAlpha
	m.camera.Beta += dBeta
	return tea.Batch(m.clearHover(), m.cameraInput())
}

// Zoom multiplies the camera distance by a finite positive factor. Values
// below one zoom in. Invalid factors leave the chart untouched.
func (m *Model) Zoom(factor float64) tea.Cmd {
	if factor <= 0 || !nt3dmath.IsFinite(factor) {
		return nil
	}
	if factor == 1/.9 {
		// Preserve the original zoom-out step's rounding.
		m.camera.Distance /= .9
	} else {
		lo, hi := m.interaction.distances()
		m.camera.Distance = max(lo, min(hi, m.camera.Distance*factor))
	}
	return tea.Batch(m.clearHover(), m.cameraInput())
}

func (m *Model) cameraInput() tea.Cmd {
	m.camera = m.camera.valid()
	m.limitDistance()
	m.lastInput = time.Now()
	return m.cameraChanged()
}

func (m *Model) togglePicture() tea.Cmd {
	if m.forceGlyph {
		return m.pic.SetMode(picture.PictureGlyph)
	}
	return m.pic.SetMode(picture.PictureAuto)
}

// Interaction tunes how input moves the camera. The zero value keeps the
// defaults: a wheel step of 0.9 and distances from 0.15 to 100.
type Interaction struct {
	// WheelStep multiplies the camera distance for one wheel event toward the
	// scene, and divides it for one away. It must be above 0 and below 1; zero
	// means 0.9. The zoom keys keep their own step of 0.9.
	WheelStep float64
	// MinDistance and MaxDistance limit the camera distance wherever the chart
	// changes or accepts one: the wheel, the zoom keys, Zoom, and SetCamera.
	// Each must lie within 0.15 to 100; zero means that end of the range.
	MinDistance, MaxDistance float64
}

func (i Interaction) validate() error {
	if i.WheelStep != 0 && !(i.WheelStep > 0 && i.WheelStep < 1) {
		return fmt.Errorf("ntcharts3d: wheel step %g is not above 0 and below 1", i.WheelStep)
	}
	for _, d := range []float64{i.MinDistance, i.MaxDistance} {
		if d != 0 && !(d >= minCameraDistance && d <= maxCameraDistance) {
			return fmt.Errorf("ntcharts3d: distance limit %g is outside %g to %g", d, minCameraDistance, float64(maxCameraDistance))
		}
	}
	if lo, hi := i.distances(); lo > hi {
		return fmt.Errorf("ntcharts3d: minimum distance %g is above the maximum %g", lo, hi)
	}
	return nil
}

func (i Interaction) distances() (lo, hi float64) {
	lo, hi = minCameraDistance, maxCameraDistance
	if i.MinDistance != 0 {
		lo = i.MinDistance
	}
	if i.MaxDistance != 0 {
		hi = i.MaxDistance
	}
	return lo, hi
}

func (i Interaction) wheelStep() float64 {
	if i.WheelStep != 0 {
		return i.WheelStep
	}
	return .9
}

type interactionError struct{ error }

func (e interactionError) Unwrap() error { return e.error }

// WithInteraction sets the wheel step and camera distance limits. Invalid
// settings are reported by Err and leave the defaults in place.
func WithInteraction(i Interaction) Option {
	return func(m *Model) {
		if err := i.validate(); err != nil {
			m.err = interactionError{err}
			return
		}
		m.interaction = i
	}
}

// Interaction returns the settings last accepted.
func (m *Model) Interaction() Interaction { return m.interaction }

// SetInteraction changes the wheel step and camera distance limits. A camera
// outside new limits moves to the nearer one. Invalid settings are reported
// by Err and change nothing.
func (m *Model) SetInteraction(i Interaction) tea.Cmd {
	if err := i.validate(); err != nil {
		m.err = interactionError{err}
		return nil
	}
	if _, ok := m.err.(interactionError); ok {
		m.err = nil
	}
	m.interaction = i
	if !m.limitDistance() {
		return nil
	}
	return tea.Batch(m.clearHover(), m.cameraChanged())
}

// limitDistance holds the camera within the chart's distance limits and
// reports whether that moved it.
func (m *Model) limitDistance() bool {
	lo, hi := m.interaction.distances()
	d := max(lo, min(hi, m.camera.Distance))
	moved := d != m.camera.Distance
	m.camera.Distance = d
	return moved
}
