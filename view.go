// ntcharts3d - Copyright (c) 2026 Neomantra Corp.

package ntcharts3d

import (
	"charm.land/lipgloss/v2"
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	picture "nimbleterminal.dev/ntpicture"
)

// Chrome controls the rows surrounding the plot.
type Chrome struct{ HideTitle, HideFooter bool }

// WithChrome selects which title and footer rows to show.
func WithChrome(c Chrome) Option { return func(m *Model) { m.chrome = c } }

// SetChrome changes the visible rows and resizes the plot within the chart.
func (m *Model) SetChrome(c Chrome) tea.Cmd {
	if m.chrome == c {
		return nil
	}
	m.chrome = c
	m.wire = ""
	return tea.Batch(m.resizePicture(), m.changed(false))
}

func (m *Model) plotHeight() int {
	rows := m.height
	if !m.chrome.HideTitle {
		rows--
	}
	if !m.chrome.HideFooter {
		rows--
	}
	return max(1, rows)
}

// Title returns the full title, including when the title row is hidden.
func (m *Model) Title() string {
	mode := "glyph"
	if m.pic.Mode() == picture.PictureKitty {
		mode = "Kitty"
		if m.transport != "" {
			mode += "/" + m.transport
		}
	}
	var count int64
	for _, s := range m.series {
		if s.geometry.volume != nil {
			count += s.geometry.volume.count()
		}
		count += int64(len(s.geometry.Points) + len(s.geometry.Boxes) + len(s.geometry.Vertices) + len(s.geometry.Lines)/2 + len(s.geometry.Arrows))
	}
	legendMode := "image"
	if m.colorLegendMode == ColorLegendText || m.renderMode == Wireframe {
		legendMode = "text"
	}
	title := fmt.Sprintf("ntcharts3d · %s · %d data · %s · %s · %s legend", m.camera.Projection, count, m.renderMode, mode, legendMode)
	if m.err != nil {
		title += " · " + m.err.Error()
	}
	return title
}

// Footer returns the full hover details or input hints, even when hidden.
func (m *Model) Footer() string {
	if p := m.hover; p != nil {
		return fmt.Sprintf(" %s #%d x=%.3g y=%.3g z=%.3g %s", p.SeriesName, p.Datum, p.Position.X, p.Position.Y, p.Position.Z, p.Label)
	}
	return m.keyHints
}

func (m *Model) View() tea.View {
	body := m.pic.View()
	if m.renderMode == Wireframe {
		body = m.wire
	}
	if body == "" {
		plotRows := m.plotHeight()
		body = strings.Repeat(strings.Repeat(" ", m.plotWidth())+"\n", max(0, plotRows-1)) + strings.Repeat(" ", m.plotWidth())
	}
	clip := func(s string) string { return ansi.Truncate(s, m.width, "") }
	if m.plotWidth() < m.width {
		body = lipgloss.JoinHorizontal(lipgloss.Top, body, " ", m.colorLegendView(m.plotHeight()))
	}
	content := m.zones.Mark(m.zoneID, body)
	if !m.chrome.HideTitle {
		content = clip(m.Title()) + "\n" + content
	}
	if !m.chrome.HideFooter {
		content += "\n" + clip(m.Footer())
	}
	if m.ownZones {
		content = m.zones.Scan(content)
	}
	v := tea.NewView(content)
	v.MouseMode = tea.MouseModeAllMotion
	return v
}
