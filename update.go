// ntcharts3d - Copyright (c) 2026 Neomantra Corp.

package ntcharts3d

import (
	"time"

	tea "charm.land/bubbletea/v2"
	picture "nimbleterminal.dev/ntpicture"
)

func (m *Model) Update(msg tea.Msg) (model tea.Model, cmd tea.Cmd) {
	before := m.pic.RasterGeometry()
	pictureCmd := m.pic.Update(msg)
	defer func() { cmd = tea.Batch(pictureCmd, cmd) }()

	if m.closed {
		return m, nil
	}
	if before != m.pic.RasterGeometry() {
		m.frameEpoch++
		m.seq++
		m.dirty = true
		m.wake++
	}
	switch v := msg.(type) {
	case tea.WindowSizeMsg:
		return m, m.SetSize(v.Width, v.Height)
	case rendered:
		if v.id != m.id {
			return m, nil
		}
		m.busy = false
		// A late GPU failure must not undo a switch to wireframe.
		if v.err != nil && (m.renderMode == WebGPU || v.renderMode == m.renderMode) {
			m.err = v.err
			if m.renderer != nil {
				_ = m.renderer.Close()
				m.renderer = nil
			}
			m.renderMode = v.renderMode
		}
		// Camera-only changes may present the completed pose, then render the
		// newest one. Scene, raster and mode changes still reject old work.
		if v.epoch != m.frameEpoch || v.raster != m.pic.RasterGeometry() || v.renderMode != m.renderMode || (v.seq != m.seq && v.err != nil) {
			m.dirty = true
			return m, m.schedule()
		}
		m.renderMode = v.renderMode
		m.wire = v.wire
		if v.renderMode == Software && m.paced(v.elapsed) {
			m.slow++
		} else {
			m.slow = 0
		}
		if m.slow >= 3 {
			m.renderMode = Wireframe
			pictureCmd = tea.Batch(pictureCmd, m.pic.SetVisible(false), m.resizePicture())
			m.dirty = true
		}
		if v.renderMode == Wireframe {
			return m, m.finish()
		}
		if m.renderMode == Wireframe {
			return m, m.schedule()
		}
		if v.frame == nil {
			return m, m.finish()
		}
		return m, m.present(v.frame)
	case picture.PresentedMsg:
		if v.Owner != m.pic || v.Generation != m.pic.Status().Generation {
			return m, nil
		}
		status := m.pic.Status()
		m.transport = status.Format.String()
		if status.Medium == picture.KittyMediumSharedMemory {
			m.transport = "shm"
		}
		return m, m.finish()
	case picture.ErrorMsg:
		if v.Owner != m.pic || v.Generation != m.pic.Status().Generation {
			return m, nil
		}
		m.err = v.Err
		if m.pic.Mode() == picture.PictureKitty {
			m.forceGlyph = true
			return m, tea.Batch(m.togglePicture(), m.changed(false))
		}
		return m, m.SetRenderMode(Wireframe)
	case tick:
		if v.id != m.id || v.generation != m.wake || !m.camera.AutoRotate {
			return m, nil
		}
		if time.Since(m.lastInput).Seconds() >= m.camera.ResumeAfter {
			m.camera.Beta += 1
			return m, m.cameraChanged()
		}
		return m, m.timer()
	case tea.KeyPressMsg:
		switch m.keys[v.String()] {
		case quitChart:
			return m, tea.Sequence(m.Dispose(), tea.Quit)
		case orbitLeft:
			return m, m.Orbit(0, -5)
		case orbitRight:
			return m, m.Orbit(0, 5)
		case orbitUp:
			return m, m.Orbit(5, 0)
		case orbitDown:
			return m, m.Orbit(-5, 0)
		case zoomIn:
			return m, m.Zoom(.9)
		case zoomOut:
			return m, m.Zoom(1 / .9)
		case cycleRenderer:
			// Start from what the user sees, including automatic fallback.
			switch m.renderMode {
			case WebGPU:
				return m, m.SetRenderMode(Software)
			case Software:
				return m, m.SetRenderMode(Wireframe)
			default:
				return m, m.SetRenderMode(WebGPU)
			}
		case toggleRotate:
			m.camera.AutoRotate = !m.camera.AutoRotate
			m.wake++
		case toggleProjection:
			if m.camera.Projection == Orthographic {
				m.camera.Projection = Perspective
			} else {
				m.camera.Projection = Orthographic
			}
		case togglePicture:
			m.forceGlyph = !m.forceGlyph
			cleanup := m.togglePicture()
			render := m.changed(false)
			return m, tea.Batch(cleanup, render)
		case toggleLegend:
			mode := ColorLegendText
			if m.colorLegendMode == ColorLegendText {
				mode = ColorLegendImage
			}
			return m, m.SetColorLegendMode(mode)
		default:
			return m, nil
		}
		return m, m.cameraInput()
	case tea.MouseMsg:
		previous := m.hover
		cmd := m.mouse(v)
		return m, tea.Batch(cmd, m.hoverChange(previous))
	}
	return m, m.schedule()
}
