package ui

import (
	"strings"
	"testing"

	"github.com/YoanWai/agent-manager/internal/keybind"
	uirail "github.com/YoanWai/agent-manager/internal/ui/rail"
	"github.com/charmbracelet/x/ansi"
)

func foldComputer(t *testing.T, m *Model) {
	t.Helper()
	m.rail.Move(1000, false)
	if sel, _ := m.rail.Selected(); sel.Kind != uirail.ComputerRow {
		t.Fatalf("cursor rests on %v, want the Computer usage header", sel.Kind)
	}
	m.handleKey(key("enter"))
}

func TestComputerUsageFoldsAtTheFoot(t *testing.T) {
	m := footModel(t)
	m.rail = uirail.New(nil)
	m.layout.width, m.layout.height = 120, 34
	m.rebuildRows()
	open := ansi.Strip(strings.Join(frameLines(m.railLines(48, m.listBodyHeight())), "\n"))
	if !strings.Contains(open, "Computer usage") || !strings.Contains(open, "cpu") || strings.Contains(open, "cpu 42% ·") {
		t.Fatalf("open foot:\n%s", open)
	}
	foldComputer(t, m)
	folded := ansi.Strip(strings.Join(frameLines(m.railLines(48, m.listBodyHeight())), "\n"))
	if !strings.Contains(folded, "Computer usage  cpu 42% · mem 63%") || strings.Contains(folded, "disk") {
		t.Fatalf("folded foot:\n%s", folded)
	}
	section, ok := m.computerLegend()
	if !ok || section.Pairs[0][0] != m.listGlyph(keybind.Open) || section.Pairs[0][1] != "unfold" {
		t.Fatalf("legend = %+v", section)
	}
}

func frameLines(lines []contentLine) []string {
	out := make([]string, len(lines))
	for i, l := range lines {
		out[i] = l.Text
	}
	return out
}
