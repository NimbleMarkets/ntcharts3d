package dashboard

import (
	"fmt"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/NimbleMarkets/ntcharts3d"
	uv "github.com/charmbracelet/ultraviolet"
	picture "nimbleterminal.dev/ntpicture"
)

func TestSharedDiscoveryAndIndependentControls(t *testing.T) {
	t.Setenv("TERM", "xterm-kitty")
	t.Setenv("NTPICTURE_KITTY", "")
	t.Setenv("TMUX", "")
	d := newDashboard(ntcharts3d.Wireframe)
	defer d.close()
	queries, notifications := 0, 0
	var visit func(tea.Cmd)
	visit = func(cmd tea.Cmd) {
		if cmd == nil {
			return
		}
		switch msg := cmd().(type) {
		case tea.BatchMsg:
			for _, child := range msg {
				visit(child)
			}
		case tea.RawMsg:
			// Count direct Kitty support queries, excluding the shared-memory probe.
			queries += strings.Count(fmt.Sprint(msg.Msg), "a=q,t=d")
		case picture.TerminalSessionMsg:
			if msg.Session != d.session {
				t.Fatal("chart initialized a different session")
			}
			notifications++
		}
	}
	visit(d.Init())
	if queries != 1 || notifications != 1 {
		t.Fatalf("want one shared discovery, got %d Kitty queries and %d session notifications", queries, notifications)
	}
	before := d.charts[0].Camera()
	d.Update(tea.KeyPressMsg{Code: '2', Text: "2"})
	d.Update(tea.KeyPressMsg{Code: tea.KeyRight})
	if d.charts[0].Camera() != before || d.charts[1].Camera().Beta == before.Beta {
		t.Fatal("keyboard input did not stay with the focused chart")
	}
	d.Update(uv.CellSizeEvent{Width: 10, Height: 20})
	if state := d.session.Snapshot(); state.CellPixelWidth != 10 || state.CellPixelHeight != 20 {
		t.Fatal("terminal geometry was not forwarded to the shared session")
	}
	// Disposing one chart must leave the host-owned session usable by the other.
	d.charts[0].Dispose()
	d.Update(uv.CellSizeEvent{Width: 12, Height: 24})
	if d.session.Snapshot().CellPixelWidth != 12 {
		t.Fatal("chart disposal closed the shared session")
	}
}

func TestFocusedHoverInHeader(t *testing.T) {
	d := newDashboard(ntcharts3d.Wireframe)
	defer d.close()
	d.Update(tea.WindowSizeMsg{Width: 48, Height: 25})
	d.charts[0].SetScatter("helix", ntcharts3d.Scatter{
		X: []float32{0}, Y: []float32{0}, Z: []float32{0}, Size: []float32{12}, Labels: []string{"Vega"},
	})
	d.View()
	for deadline := time.Now().Add(time.Second); d.charts[0].Hover() == nil; {
		d.Update(tea.MouseMotionMsg{X: 24, Y: 8})
		if time.Now().After(deadline) {
			t.Fatal("no hover in first chart")
		}
		time.Sleep(time.Millisecond)
	}
	check := func(want bool) {
		t.Helper()
		view := d.View().Content
		header, plots, _ := strings.Cut(view, "\n")
		if strings.Contains(header, "Vega") != want || strings.Contains(plots, "Vega") ||
			strings.Contains(plots, "drag orbit") || strings.Count(view, "\n")+1 != 25 {
			t.Fatalf("unexpected dashboard with focus %d:\n%s", d.focus+1, view)
		}
	}
	check(true)
	d.Update(tea.KeyPressMsg{Code: tea.KeyTab})
	check(false)
	d.Update(tea.KeyPressMsg{Code: tea.KeyTab})
	check(true)
}
