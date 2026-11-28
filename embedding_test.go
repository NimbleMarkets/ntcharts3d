// ntcharts3d - Copyright (c) 2026 Neomantra Corp.

package ntcharts3d

import (
	"image"
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	nt3dmath "nimbleterminal.dev/nt3d/math"
)

func TestEmphasisFormat(t *testing.T) {
	m := New(41, 23, WithEmphasis(Emphasis{ShowLabel: true}))
	defer m.Close()
	m.SetScatter("stars", Scatter{X: []float32{1}, Y: []float32{2}, Z: []float32{3}, Labels: []string{"Vega"}})
	m.setHover(m.Pick(20, 10))
	if e := m.frame().Emphasis; e == nil || e.Label != "stars: Vega (1, 2, 3)" {
		t.Fatalf("default emphasis = %+v", e)
	}
	for _, want := range []string{"Vega is overhead", ""} {
		m.SetEmphasis(Emphasis{ShowLabel: true, MaxWidth: 12, MaxLines: 2, Format: func(p PickMsg) string {
			if p != *m.Hover() {
				t.Fatalf("formatter received %+v", p)
			}
			return want
		}})
		f := m.frame()
		if e := f.Emphasis; e == nil || e.Label != want || e.MaxWidth != 12 || e.MaxLines != 2 {
			t.Fatalf("formatted emphasis = %+v", e)
		}
		layout := emphasisLayout(f, f.Width, f.Height, textWidth, textHeight)
		if len(layout.lines) == 0 || (want == "" && len(layout.labels) != 0) {
			t.Fatalf("label %q produced %d strokes and %d lines", want, len(layout.lines), len(layout.labels))
		}
	}
}

func TestWrappedEmphasisLayout(t *testing.T) {
	first, second, third := strings.Repeat("a", 20), strings.Repeat("β", 20), strings.Repeat("c", 18)
	e := EmphasisFrame{Label: first + " " + second + " " + third, MaxWidth: 20, MaxLines: 3}
	f := Frame{Width: 240, Height: 140, Matrix: nt3dmath.Identity(), Emphasis: &e}
	for _, x := range []float32{-1, 1} {
		for _, y := range []float32{-1, 1} {
			e.Position = nt3dmath.Vec3{X: x, Y: y}
			labels := emphasisLayout(f, f.Width, f.Height, textWidth, textHeight).labels
			if len(labels) != 3 {
				t.Fatalf("corner (%g, %g) has %d lines", x, y, len(labels))
			}
			for i, want := range []string{first, second, third} {
				r := labels[i].rect
				if labels[i].text != want || !r.In(image.Rect(0, 0, f.Width, f.Height)) ||
					r.Min != labels[0].rect.Min.Add(image.Pt(0, i*textHeight)) {
					t.Fatalf("corner (%g, %g), line %d = %+v", x, y, i, labels[i])
				}
			}
		}
	}
	e.MaxLines = 2
	if got := e.labelLines(40); !slices.Equal(got, []string{first, strings.Repeat("β", 19) + "…"}) {
		t.Fatalf("truncation = %q", got)
	}
	e.Label = "one two three four five"
	if got := e.labelLines(9); !slices.Equal(got, []string{"one two", "three fo…"}) {
		t.Fatalf("word wrap = %q", got)
	}
	e.Label = " \u2003abcdefgh"
	if got := e.labelLines(5); !slices.Equal(got, []string{"abcde", "fgh"}) {
		t.Fatalf("leading whitespace = %q", got)
	}
	e.Label = strings.Repeat("a", 29) + "🐋"
	if got := e.labelLines(40); !slices.Equal(got, []string{first, strings.Repeat("a", 9) + "?"}) {
		t.Fatalf("long word = %q", got)
	}
	e.MaxLines = 0
	if got := e.labelLines(40); !slices.Equal(got, []string{first[:19] + "…"}) {
		t.Fatalf("default line count = %q", got)
	}
	e.MaxLines, e.MaxWidth = 100, 5
	if got := e.labelLines(40); len(got) != 4 || got[3] != "aaaa…" {
		t.Fatalf("line cap = %q", got)
	}
	f.Height = 3 * textHeight
	if got := emphasisLayout(f, f.Width, f.Height, textWidth, textHeight); len(got.labels) != 0 || len(got.lines) == 0 {
		t.Fatal("oversize block should leave just the ring")
	}
}

func TestHoverNotifications(t *testing.T) {
	m := New(41, 23, WithChrome(Chrome{HideTitle: true, HideFooter: true}))
	defer m.Close()
	m.SetScatter("stars", Scatter{X: []float32{0}, Y: []float32{0}, Z: []float32{0}, Size: []float32{12}, Labels: []string{"Vega"}})
	m.View()
	center := tea.MouseMotionMsg{X: 20, Y: 11}
	for deadline := time.Now().Add(time.Second); !m.zones.Get(m.zoneID).InBounds(center); {
		if time.Now().After(deadline) {
			t.Fatal("plot zone was not published")
		}
		time.Sleep(time.Millisecond)
	}
	active := HoverMsg{ModelID: m.ID(), SeriesName: "stars", Label: "Vega", Active: true}
	inactive := HoverMsg{ModelID: m.ID()}
	for _, step := range []struct {
		event tea.MouseMotionMsg
		want  *HoverMsg
		on    bool
	}{
		{center, &active, true},
		{tea.MouseMotionMsg{X: 21, Y: 11}, nil, true},
		{tea.MouseMotionMsg{X: 0, Y: 0}, &inactive, false},
		{tea.MouseMotionMsg{X: -1, Y: -1}, nil, false},
	} {
		_, cmd := m.Update(step.event)
		var events []HoverMsg
		for _, msg := range drain(t, m, cmd) {
			switch v := msg.(type) {
			case HoverMsg:
				events = append(events, v)
			case PickMsg:
				t.Fatal("motion emitted a click")
			}
		}
		if step.want == nil && len(events) != 0 || step.want != nil && !slices.Equal(events, []HoverMsg{*step.want}) {
			t.Fatalf("motion (%d,%d) emitted %+v, want %+v, hover %+v, zone %+v, direct pick %+v", step.event.X, step.event.Y, events, step.want, m.Hover(), m.zones.Get(m.zoneID), m.Pick(step.event.X, step.event.Y))
		}
		hit := m.Hover()
		if (hit != nil) != step.on {
			t.Fatalf("motion %+v left hover %+v", step.event, hit)
		}
		if hit != nil {
			if hit.Label != active.Label || hit.ModelID != active.ModelID || hit.SeriesName != active.SeriesName {
				t.Fatalf("Hover() = %+v", hit)
			}
			hit.Label = "changed copy"
			if m.Hover().Label != active.Label {
				t.Fatal("Hover returned internal state")
			}
		}
	}
}

func TestChromeLayout(t *testing.T) {
	const width, height = 100, 8
	m := New(width, height)
	defer m.Close()
	title := "ntcharts3d · ortho · 0 data · WebGPU · glyph · image legend"
	footer := "  drag orbit · shift pan · wheel zoom · r rotate · o projection · g glyph · v legend"
	for _, chrome := range []Chrome{{}, {HideTitle: true}, {HideFooter: true}, {HideTitle: true, HideFooter: true}} {
		m.SetChrome(chrome)
		rows := height
		var lines []string
		if !chrome.HideTitle {
			lines = append(lines, title)
			rows--
		}
		if !chrome.HideFooter {
			rows--
		}
		for range rows {
			lines = append(lines, strings.Repeat(" ", width))
		}
		if !chrome.HideFooter {
			lines = append(lines, footer)
		}
		if got := m.View().Content; got != strings.Join(lines, "\n") {
			t.Fatalf("chrome %+v view = %q", chrome, got)
		}
		if size := m.pic.RasterGeometry().Cells; size != image.Pt(width, rows) || m.plotHeight() != rows {
			t.Fatalf("chrome %+v picture = %v, plot height = %d", chrome, size, m.plotHeight())
		}
	}
	m.SetSize(41, height)
	m.SetCamera(Camera{Distance: 2, Target: nt3dmath.Vec3{Z: 1 - 1.0/height}})
	m.SetScatter("edge", Scatter{X: []float32{0}, Y: []float32{0}, Z: []float32{0}})
	if hit := m.Pick(20, height-1); hit == nil || hit.SeriesName != "edge" || m.Pick(20, height) != nil {
		t.Fatalf("last row pick = %+v", hit)
	}
	m.SetSize(1, 1)
	if got := m.View().Content; got != " " || m.Title() != strings.Replace(title, "0 data", "1 data", 1) || m.Footer() != footer {
		t.Fatalf("one-cell chart = %q, title = %q, footer = %q", got, m.Title(), m.Footer())
	}
}

func TestCameraSyncPreservesOtherErrors(t *testing.T) {
	m := New(40, 20)
	defer m.Close()
	c := m.Camera()
	bad := c
	bad.Target = nt3dmath.Vec3{X: 1e20, Y: 1e20, Z: 1e20}
	m.SetCamera(bad)
	m.SetSeries(nil)
	want := m.Err()
	if want == nil {
		t.Fatal("expected rejected series")
	}
	m.SetCamera(c)
	if m.Err() != want || !strings.Contains(m.Title(), want.Error()) {
		t.Fatal("camera sync lost the current series error")
	}
}

func TestZoomFactors(t *testing.T) {
	m := New(40, 20)
	defer m.Close()
	c := m.Camera()
	c.Distance = 20
	m.SetCamera(c)
	hit := &PickMsg{ModelID: m.ID(), Label: "hover"}
	m.setHover(hit)
	for _, factor := range []float64{0, -1, math.NaN(), math.Inf(1), math.Inf(-1)} {
		if cmd := m.Zoom(factor); cmd != nil || m.Camera() != c || m.hover != hit || !m.lastInput.IsZero() {
			t.Errorf("invalid zoom factor %g changed the chart", factor)
		}
	}
	m.Zoom(math.MaxFloat64)
	if got := m.Camera().Distance; got != 100 {
		t.Fatalf("largest finite factor gave distance %g", got)
	}
	m.Zoom(math.SmallestNonzeroFloat64)
	m.Zoom(math.SmallestNonzeroFloat64)
	if got := m.Camera().Distance; got != .15 {
		t.Fatalf("smallest finite factor gave distance %g", got)
	}
}

func TestCameraInputClearsHover(t *testing.T) {
	m := New(40, 20)
	defer m.Close()
	for _, act := range []func() tea.Cmd{
		func() tea.Cmd { return m.Orbit(0, 45) },
		func() tea.Cmd { return m.Zoom(.5) },
	} {
		m.setHover(&PickMsg{ModelID: m.ID(), Label: "old hover"})
		messages := drain(t, m, act())
		if m.Hover() != nil || strings.Contains(m.Footer(), "old hover") ||
			len(messages) != 1 || messages[0] != (HoverMsg{ModelID: m.ID()}) {
			t.Fatalf("after moving camera: hover %+v, messages %+v", m.Hover(), messages)
		}
		if messages := drain(t, m, act()); len(messages) != 0 {
			t.Fatalf("duplicate hover notification: %+v", messages)
		}
	}
}

func TestResizeDropsOldWireframe(t *testing.T) {
	m := New(40, 20, WithRenderMode(Wireframe))
	defer m.Close()
	m.started = true
	drain(t, m, m.schedule())
	if m.wire == "" {
		t.Fatal("expected a rendered wireframe")
	}
	cmd := m.SetSize(30, 10)
	check := func() {
		t.Helper()
		lines := strings.Split(m.View().Content, "\n")
		if len(lines) != 10 {
			t.Fatalf("resized chart occupies %d rows, want 10", len(lines))
		}
	}
	check()
	drain(t, m, cmd)
	check()
}

func TestCameraKeys(t *testing.T) {
	m, direct := New(41, 23), New(41, 23)
	defer m.Close()
	defer direct.Close()
	for _, step := range []struct {
		key rune
		act func() tea.Cmd
	}{
		{'h', func() tea.Cmd { return direct.Orbit(0, -5) }},
		{'l', func() tea.Cmd { return direct.Orbit(0, 5) }},
		{'k', func() tea.Cmd { return direct.Orbit(5, 0) }},
		{'j', func() tea.Cmd { return direct.Orbit(-5, 0) }},
		{'+', func() tea.Cmd { return direct.Zoom(.9) }},
		{'-', func() tea.Cmd { return direct.Zoom(1 / .9) }},
	} {
		before := m.Camera()
		m.Update(tea.KeyPressMsg{Code: step.key, Text: string(step.key)})
		step.act()
		if got := m.Camera(); got != direct.Camera() || got == before {
			t.Fatalf("key %c camera = %+v, method = %+v", step.key, got, direct.Camera())
		}
	}
	m.SetKeyMap(KeyMap{})
	before := m.Camera()
	for _, key := range []rune("hlkj+-=_rogvq") {
		_, cmd := m.Update(tea.KeyPressMsg{Code: key, Text: string(key)})
		if m.Camera() != before || cmd != nil || m.closed || m.forceGlyph || m.ColorLegendMode() != ColorLegendImage {
			t.Fatalf("disabled %c performed an action", key)
		}
	}
	keys := KeyMap{OrbitUp: []string{"u"}, ToggleLegend: []string{"z"}}
	m.SetKeyMap(keys)
	keys.OrbitUp[0] = "x"
	if got := m.Footer(); got != "  drag orbit · shift pan · wheel zoom · u orbit up · z legend" {
		t.Fatalf("remapped footer = %q", got)
	}
	m.Update(tea.KeyPressMsg{Code: 'k', Text: "k"})
	if m.Camera() != before {
		t.Fatal("old orbit key is still active")
	}
	m.Update(tea.KeyPressMsg{Code: 'u', Text: "u"})
	if m.Camera().Alpha != before.Alpha+5 {
		t.Fatal("remapped orbit key did not move camera")
	}
}
