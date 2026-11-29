package rail

import (
	"strings"
	"testing"

	"github.com/YoanWai/agent-manager/internal/keybind"
	"github.com/YoanWai/agent-manager/internal/ui/presentation"
	"github.com/YoanWai/agent-manager/internal/ui/theme"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

func computerRail(width int, mode presentation.GlyphMode) (Model, Frame) {
	m := New(nil)
	m.Reconcile(Snapshot{Computer: true, Sessions: []Session{{ID: "a", Name: "alpha", Status: "idle"}}})
	return m, renderComputer(m, width, mode)
}

func renderComputer(m Model, width int, mode presentation.GlyphMode) Frame {
	foot := []Line{{Text: "  cpu   42%"}, {Text: "  mem   63%"}, {}}
	return m.Render(RenderContext{
		GlyphMode: mode, Width: width, Height: 14, Theme: theme.Palettes[0],
		ListKeys: keybind.DefaultList(), Foot: foot, FootRollup: "cpu 24% · mem 87%",
	}, Frame{})
}

func plain(f Frame) string {
	var out []string
	for _, line := range f.Lines {
		out = append(out, ansi.Strip(line.Text))
	}
	return strings.Join(out, "\n")
}

func TestComputerHeaderOpenAndFolded(t *testing.T) {
	g := presentation.GlyphsFor(presentation.GlyphModeAdvanced)
	m, frame := computerRail(40, presentation.GlyphModeAdvanced)
	open := plain(frame)
	if !strings.Contains(open, g.GroupOpenGlyph+" Computer usage") || !strings.Contains(open, "cpu   42%") {
		t.Fatalf("open section lost its header or meters:\n%s", open)
	}
	if strings.Contains(open, "cpu 24%") {
		t.Fatalf("open header carries the rollup:\n%s", open)
	}
	m.SetCollapsed("", false)
	m.cursor = len(m.rows) - 1
	if d := m.toggleCollapse(); !d.Consumed {
		t.Fatal("toggle refused")
	}
	folded := plain(renderComputer(m, 40, presentation.GlyphModeAdvanced))
	if !strings.Contains(folded, g.GroupClosedGlyph+" Computer usage  cpu 24% · mem 87%") || strings.Contains(folded, "cpu   42%") {
		t.Fatalf("folded section:\n%s", folded)
	}
	if len(strings.Split(folded, "\n")) != 14 {
		t.Fatal("folded frame changed height")
	}
}

func TestComputerHeaderPlainGlyphsAndNarrow(t *testing.T) {
	for _, mode := range []presentation.GlyphMode{presentation.GlyphModeBasic, presentation.GlyphModeAdvanced} {
		for _, width := range []int{12, 20, 30, 80} {
			m, _ := computerRail(width, mode)
			m.cursor = len(m.rows) - 1
			m.toggleCollapse()
			frame := renderComputer(m, width, mode)
			for _, line := range frame.Lines {
				if w := ansi.StringWidth(line.Text); w > width {
					t.Fatalf("%s width %d: line is %d wide: %q", mode, width, w, ansi.Strip(line.Text))
				}
			}
			if !strings.Contains(plain(frame), "Computer usage") && width >= 20 {
				t.Fatalf("%s width %d: header lost:\n%s", mode, width, plain(frame))
			}
		}
	}
}

func TestComputerHeaderFoldsByKeyAndMouse(t *testing.T) {
	m, frame := computerRail(40, presentation.GlyphModeAdvanced)
	m.cursor = len(m.rows) - 1
	if _, ok := m.Update(tea.KeyMsg{Type: tea.KeyEnter}, frame, keyCtx()); !ok || !m.ComputerFolded() {
		t.Fatal("enter did not fold the section")
	}
	frame = renderComputer(m, 40, presentation.GlyphModeAdvanced)
	header := frame.FootStart
	m.cursor = 0
	press := tea.MouseMsg{X: 20, Y: header, Action: tea.MouseActionPress, Button: tea.MouseButtonLeft}
	d := m.Mouse(press, frame, MouseContext{DividerX: 60})
	if !d.Consumed || m.ComputerFolded() {
		t.Fatalf("click on the header did not unfold it (folded=%v)", m.ComputerFolded())
	}
}

func TestComputerFoldSurvivesRestart(t *testing.T) {
	m, _ := computerRail(40, presentation.GlyphModeAdvanced)
	m.cursor = len(m.rows) - 1
	m.toggleCollapse()
	next := New(nil)
	next.RestoreHostFolds(m.HostCollapsed())
	if !next.ComputerFolded() {
		t.Fatal("fold did not restore")
	}
}

func TestComputerRowAbsentWithoutSection(t *testing.T) {
	m := New(nil)
	m.Reconcile(Snapshot{Sessions: []Session{{ID: "a", Name: "alpha", Status: "idle"}}})
	for _, row := range m.rows {
		if row.kind == ComputerRow {
			t.Fatal("hidden section still has a row")
		}
	}
}
