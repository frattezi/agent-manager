package ui

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/YoanWai/agent-manager/internal/store"
	uirail "github.com/YoanWai/agent-manager/internal/ui/rail"
	"github.com/YoanWai/agent-manager/internal/usage"
	tea "github.com/charmbracelet/bubbletea"
)

func opencodeModel(t *testing.T, stats func(map[string]string, int) (usage.Totals, error)) (*Model, time.Time) {
	m := footModel(t)
	m.rail = uirail.New(nil)
	m.layout.width, m.layout.height = 120, 34
	now := time.Date(2026, 11, 29, 12, 0, 0, 0, time.Local)
	m.services.now = func() time.Time { return now }
	m.services.opencodeStats = stats
	m.workspace.sessions = []store.Session{{ID: "o", Name: "oc", Tool: "opencode", Status: "working"}}
	return m, now
}

func TestAIUsageShowsOpencodeDayTotalAndLimitsNotSupported(t *testing.T) {
	var asked int
	m, _ := opencodeModel(t, func(map[string]string, int) (usage.Totals, error) {
		asked++
		return usage.Totals{CostUSD: 3.456, Tokens: 100}, nil
	})
	cmd := m.opencodeUsageCmd(time.Now())
	if cmd == nil || m.opencodeUsageCmd(time.Now()) != nil {
		t.Fatal("a Login is asked once while its answer is pending")
	}
	m.handleMsg(opencodeStatsMsgFrom(t, cmd))
	frame := usageFrame(m)
	for _, want := range []string{"AI usage", "opencode", "limits not supported", "today ≈$3.46"} {
		if !strings.Contains(frame, want) {
			t.Fatalf("missing %q:\n%s", want, frame)
		}
	}
	if m.opencodeUsageCmd(time.Now().Add(time.Minute)) != nil || asked != 1 {
		t.Fatal("a kept total is not asked again within the recheck")
	}
}

func TestAIUsageOpencodeFailureKeepsTheLastTotalAged(t *testing.T) {
	fail := false
	m, now := opencodeModel(t, func(map[string]string, int) (usage.Totals, error) {
		if fail {
			return usage.Totals{}, errors.New("opencode not found")
		}
		return usage.Totals{CostUSD: 1.5}, nil
	})
	m.handleMsg(opencodeStatsMsgFrom(t, m.opencodeUsageCmd(time.Now())))
	fail = true
	m.workspace.opencodeUsage["opencode"].checkedAt = time.Time{}
	m.workspace.opencodeUsage["opencode"].read = now.Add(-40 * time.Minute)
	m.handleMsg(opencodeStatsMsgFrom(t, m.opencodeUsageCmd(time.Now())))
	m.workspace.opencodeUsage["opencode"].read = now.Add(-40 * time.Minute)
	frame := usageFrame(m)
	for _, want := range []string{"today ≈$1.50 · 40m ago", "unavailable (opencode not found)", "limits not supported"} {
		if !strings.Contains(frame, want) {
			t.Fatalf("missing %q:\n%s", want, frame)
		}
	}
}

func TestAIUsageOpencodeNeverAnsweredShowsUnavailableOnly(t *testing.T) {
	m, _ := opencodeModel(t, func(map[string]string, int) (usage.Totals, error) { return usage.Totals{}, errors.New("timed out") })
	m.handleMsg(opencodeStatsMsgFrom(t, m.opencodeUsageCmd(time.Now())))
	frame := usageFrame(m)
	if !strings.Contains(frame, "unavailable (timed out)") || strings.Contains(frame, "today") {
		t.Fatalf("frame:\n%s", frame)
	}
}

func opencodeStatsMsgFrom(t *testing.T, cmd tea.Cmd) opencodeStatsMsg {
	t.Helper()
	if cmd == nil {
		t.Fatal("no ask was made")
	}
	return cmd().(opencodeStatsMsg)
}
