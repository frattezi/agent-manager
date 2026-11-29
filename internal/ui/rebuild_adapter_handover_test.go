package ui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestRebuildHandoverToastShowsOnceAfterTheRestart(t *testing.T) {
	m, _, _ := rebuildModel(t, t.TempDir())
	m.handleKey(key("b"))
	m.drainEffects(t)
	m.handleKey(tea.KeyMsg{Type: tea.KeyEnter})
	m.drainEffects(t)
	if m.errBar.text != "" && strings.Contains(m.errBar.text, "now running") {
		t.Fatalf("the outgoing launch announced itself: %q", m.errBar.text)
	}

	m.release.Version = "0.40.0-3-gdef5678"
	m.errBar = errBar{}
	m.announceRebuildHandover()
	for _, want := range []string{"0.40.0-3-gdef5678", "origin/main", "archived 0.39.0", "rollback 0.39.0"} {
		if !strings.Contains(m.errBar.text, want) {
			t.Fatalf("toast %q lacks %q", m.errBar.text, want)
		}
	}
	m.errBar = errBar{}
	m.announceRebuildHandover()
	if m.errBar.text != "" {
		t.Fatalf("second launch repeated the toast: %q", m.errBar.text)
	}
}

func TestRebuildHandoverStaysSilentWhenTheExecDidNotHappen(t *testing.T) {
	m, _, _ := rebuildModel(t, t.TempDir())
	m.handleKey(key("b"))
	m.drainEffects(t)
	m.handleKey(tea.KeyMsg{Type: tea.KeyEnter})
	m.drainEffects(t)
	m.errBar = errBar{}
	m.announceRebuildHandover() // still the outgoing version
	if m.errBar.text != "" {
		t.Fatalf("toast for a rebuild that did not take effect: %q", m.errBar.text)
	}
}

func TestNoToastWithoutARebuild(t *testing.T) {
	m, _, _ := rebuildModel(t, "")
	m.errBar = errBar{}
	m.announceRebuildHandover()
	if m.errBar.text != "" {
		t.Fatalf("toast %q", m.errBar.text)
	}
}
