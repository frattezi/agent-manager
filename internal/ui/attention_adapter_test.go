package ui

import (
	"strings"
	"testing"

	uirail "github.com/YoanWai/agent-manager/internal/ui/rail"
)

func TestHeaderChipCountsWhatNeedsYouAndClickJumps(t *testing.T) {
	m := buildModel(t)
	m.layout.width, m.layout.height = 140, 40
	header := strings.SplitN(frameText(m), "\n", 2)[0]
	if !strings.Contains(header, "nothing needs you") {
		t.Fatalf("the quiet chip is missing: %q", header)
	}
	m.rail.Reconcile(uirail.Snapshot{Sessions: []uirail.Session{
		{ID: "a", Name: "a", Status: "waiting"},
		{ID: "b", Name: "b", Status: "errored"},
		{ID: "c", Name: "c", Status: "working"},
	}})
	frame := frameText(m)
	header = strings.SplitN(frame, "\n", 2)[0]
	at := strings.Index(header, "1 waiting · 1 failed")
	if at < 0 {
		t.Fatalf("the chip does not count: %q", header)
	}
	hit, ok := m.layout.keyHits.At(at, 0)
	if !ok || hit.Key.String() != "]" {
		t.Fatalf("a click on the chip does not press the jump key: %+v %v", hit, ok)
	}
	m.rail.Focus(uirail.Selection{Kind: uirail.GroupRow})
	m.handleKey(key("]"))
	if selected, _ := m.rail.Selected(); selected.SessionID != "a" {
		t.Fatalf("the key moved to %+v", selected)
	}
}
