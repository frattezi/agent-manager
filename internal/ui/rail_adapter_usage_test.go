package ui

import (
	"strings"
	"testing"
	"time"

	"github.com/YoanWai/agent-manager/internal/store"
	uirail "github.com/YoanWai/agent-manager/internal/ui/rail"
	"github.com/charmbracelet/x/ansi"
)

func usageFrame(m *Model) string {
	return ansi.Strip(strings.Join(frameLines(m.railLines(48, m.listBodyHeight())), "\n"))
}

func TestAIUsageShowsEachLoginAndAgesOneWithNoRunningSession(t *testing.T) {
	m := footModel(t)
	m.rail = uirail.New(nil)
	m.layout.width, m.layout.height = 120, 34
	now := time.Date(2026, 11, 29, 12, 0, 0, 0, time.Local)
	m.services.now = func() time.Time { return now }
	m.workspace.sessions = []store.Session{{ID: "w", Name: "work", Tool: "claude", Environment: "work", Status: "working"}}
	m.workspace.usageReadings = []store.UsageReading{
		{Login: "claude", Window: "five_hour", UsedPercent: 20, ResetsAt: now.Add(time.Hour), ReadAt: now.Add(-40 * time.Minute)},
		{Login: "claude@work", Window: "five_hour", UsedPercent: 64, ResetsAt: now.Add(2*time.Hour + 20*time.Minute), ReadAt: now},
		{Login: "claude@work", Window: "seven_day", UsedPercent: 100, ResetsAt: now.Add(72 * time.Hour), ReadAt: now},
	}
	m.rebuildRows()
	frame := usageFrame(m)
	for _, want := range []string{"AI usage", "claude@work", " 64% ↻14:20", "7d", "100% ↻Wed", "20% · 40m ago"} {
		if !strings.Contains(frame, want) {
			t.Fatalf("missing %q:\n%s", want, frame)
		}
	}
	if strings.Index(frame, "AI usage") > strings.Index(frame, "Computer usage") {
		t.Fatalf("AI usage sits below Computer usage:\n%s", frame)
	}

	m.prefs.hideUsage = true
	m.rebuildRows()
	if strings.Contains(usageFrame(m), "AI usage") {
		t.Fatal("usage meters off still shows the section")
	}
}

func TestAIUsageHasNoSectionWithoutReadings(t *testing.T) {
	m := footModel(t)
	m.rail = uirail.New(nil)
	m.layout.width, m.layout.height = 120, 34
	m.rebuildRows()
	if strings.Contains(usageFrame(m), "AI usage") {
		t.Fatal("section shown with no Readings")
	}
}

func TestOnlyClaudeRowsOfALoginNearItsLimitCarryTheMark(t *testing.T) {
	m := footModel(t)
	m.rail = uirail.New(nil)
	m.layout.width, m.layout.height = 120, 34
	now := time.Date(2026, 11, 29, 12, 0, 0, 0, time.Local)
	m.services.now = func() time.Time { return now }
	m.workspace.sessions = []store.Session{
		{ID: "w", Name: "work", Tool: "claude", Environment: "work", Status: "idle"},
		{ID: "p", Name: "personal", Tool: "claude", Status: "idle"},
		{ID: "o", Name: "other", Tool: "codex", Environment: "work", Status: "idle"},
	}
	m.workspace.usageReadings = []store.UsageReading{
		{Login: "claude@work", Window: "five_hour", UsedPercent: 64, ReadAt: now},
		{Login: "claude@work", Window: "seven_day", UsedPercent: 92, ReadAt: now},
		{Login: "claude", Window: "five_hour", UsedPercent: 20, ReadAt: now},
	}
	m.rebuildRows()
	frame := usageFrame(m)
	if strings.Count(frame, "⚑ 92%") != 1 {
		t.Fatalf("want one mark on the work Claude row:\n%s", frame)
	}
	m.prefs.hideUsage = true
	m.rebuildRows()
	if strings.Contains(usageFrame(m), "⚑") {
		t.Fatal("usage meters off still marks the row")
	}
}
