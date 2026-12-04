package ui

import (
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"

	"github.com/YoanWai/agent-manager/internal/notify"
	"github.com/YoanWai/agent-manager/internal/store"
	uirail "github.com/YoanWai/agent-manager/internal/ui/rail"
)

func TestUsageAlertsFireOnCrossingsOnly(t *testing.T) {
	m := footModel(t)
	now := time.Date(2026, 11, 29, 12, 0, 0, 0, time.Local)
	m.workspace.sessions = []store.Session{{ID: "w", Name: "work", Tool: "claude", Environment: "work", Status: "working"}}
	step := func(percent float64) []notify.Event {
		m.workspace.usageReadings = []store.UsageReading{{Login: "claude@work", Window: "five_hour", UsedPercent: percent, ResetsAt: now.Add(time.Hour), ReadAt: now}}
		return m.usageAlertEvents(now)
	}
	if got := step(90); len(got) != 0 {
		t.Fatalf("first poll raised %v", got)
	}
	if got := step(95); len(got) != 0 {
		t.Fatalf("unchanged level raised %v", got)
	}
	if got := step(100); len(got) != 1 || got[0].Kind != notify.Errored {
		t.Fatalf("100%% crossing = %v", got)
	}
	if got := step(70); len(got) != 0 {
		t.Fatalf("falling raised %v", got)
	}
	if got := step(81); len(got) != 1 || got[0].Kind != notify.Waiting {
		t.Fatalf("80%% crossing = %v", got)
	}
}

func TestUsageAlertsIgnoreLoginsWithNoReadings(t *testing.T) {
	m := footModel(t)
	now := time.Now()
	if got := m.usageAlertEvents(now); len(got) != 0 {
		t.Fatalf("no readings raised %v", got)
	}
}

func TestHeaderChipNamesTheFullestLoginAndTheJumpOpensTheCard(t *testing.T) {
	m := footModel(t)
	m.rail = uirail.New(nil)
	m.layout.width, m.layout.height = 140, 34
	now := time.Date(2026, 11, 29, 12, 0, 0, 0, time.Local)
	m.services.now = func() time.Time { return now }
	m.workspace.sessions = []store.Session{{ID: "w", Name: "work", Tool: "claude", Environment: "work", Status: "working"}}
	m.workspace.usageReadings = []store.UsageReading{
		{Login: "claude@work", Window: "five_hour", UsedPercent: 64, ResetsAt: now.Add(time.Hour), ReadAt: now},
		{Login: "claude@work", Window: "seven_day", UsedPercent: 84, ResetsAt: now.Add(72 * time.Hour), ReadAt: now},
	}
	m.rebuildRows()
	chip, _ := m.attentionChip()
	if !strings.Contains(ansi.Strip(chip), "claude@work 84%") {
		t.Fatalf("chip = %q", ansi.Strip(chip))
	}
	m.rail.Focus(uirail.Selection{Kind: uirail.GroupRow})
	decision := m.rail.JumpAttention()
	if decision.Intent.Kind != uirail.OpenUsage {
		t.Fatalf("jump intent = %v", decision.Intent)
	}

	m.workspace.usageReadings = m.workspace.usageReadings[:1]
	m.rebuildRows()
	if chip, _ := m.attentionChip(); strings.Contains(ansi.Strip(chip), "claude@work") {
		t.Fatalf("chip below 80%% = %q", ansi.Strip(chip))
	}
}
