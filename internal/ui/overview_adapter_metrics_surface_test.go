package ui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	uiframe "github.com/YoanWai/agent-manager/internal/ui/frame"
)

func pressKey(m *Model, s string) {
	switch s {
	case "esc":
		m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	case "down":
		m.Update(tea.KeyMsg{Type: tea.KeyDown})
	default:
		m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)})
	}
}

func TestMetricsCardOpensStepsAndCloses(t *testing.T) {
	t.Parallel()
	m := buildModel(t)
	loadRuns(t, m, overviewRuns(2))
	selectRunsHeader(t, m)
	before := len(m.surfaces)
	pressKey(m, "m")
	if len(m.surfaces) != before+1 {
		t.Fatalf("m did not open the card")
	}
	view := ansi.Strip(m.View())
	for _, want := range []string{"Metrics", "1/2", "Run history: finished per", "Pull requests", "Run history: time", "Rules", "Ticket Gate", "previous Project"} {
		if !strings.Contains(view, want) {
			t.Errorf("card lacks %q:\n%s", want, view)
		}
	}
	pressKey(m, "j")
	if !strings.Contains(ansi.Strip(m.View()), "2/2") {
		t.Errorf("j did not step to the second Project")
	}
	pressKey(m, "esc")
	if len(m.surfaces) != before {
		t.Errorf("esc did not close the card")
	}
	pressKey(m, "m")
	pressKey(m, "m")
	if len(m.surfaces) != before {
		t.Errorf("m did not close the card")
	}
}

func TestMetricsCardHintsAreClickable(t *testing.T) {
	t.Parallel()
	s := &metricsSurface{m: buildModel(t)}
	for _, hint := range s.hints()[2:] {
		if _, ok := uiframe.LegendKey(hint[0]); !ok {
			t.Errorf("hint key %q is not clickable", hint[0])
		}
	}
}
