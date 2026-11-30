package ui

import (
	"strings"
	"testing"
	"time"

	"github.com/YoanWai/agent-manager/internal/store"
	uirail "github.com/YoanWai/agent-manager/internal/ui/rail"
	"github.com/YoanWai/agent-manager/internal/usage"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

func usageCardModel(t *testing.T, stats func(map[string]string, int) (usage.Totals, error)) *Model {
	m, now := opencodeModel(t, stats)
	m.workspace.sessions = append(m.workspace.sessions, store.Session{ID: "w", Name: "work", Tool: "claude", Environment: "work", Status: "working"})
	m.workspace.usageReadings = []store.UsageReading{
		{Login: "claude@work", Window: "five_hour", UsedPercent: 64, ResetsAt: now.Add(2*time.Hour + 20*time.Minute), ReadAt: now},
	}
	m.workspace.sessionUsage = map[string]store.SessionUsage{
		"a": {SessionID: "a", Login: "claude@work", Tokens: 182000, CostUSD: 1.5, ReadAt: now.Add(-2 * time.Hour)},
		"b": {SessionID: "b", Login: "claude@work", Tokens: 100000, CostUSD: 2.5, ReadAt: now.Add(-3 * 24 * time.Hour)},
		"c": {SessionID: "c", Login: "claude@work", Tokens: 1000000, CostUSD: 10, ReadAt: now.Add(-20 * 24 * time.Hour)},
		"d": {SessionID: "d", Login: "claude@work", Tokens: 2000000, CostUSD: 20, ReadAt: now.Add(-90 * 24 * time.Hour)},
	}
	m.rebuildRows()
	return m
}

func cardFrame(m *Model) string {
	m.prepareFrame()
	return ansi.Strip(m.View())
}

func TestUsageCardStepsTotalsPerWindowByKey(t *testing.T) {
	asked := map[int]int{}
	m := usageCardModel(t, func(_ map[string]string, days int) (usage.Totals, error) {
		asked[days]++
		return usage.Totals{CostUSD: float64(days) + 0.25, Tokens: int64(days) * 1000}, nil
	})
	m.rail.Move(1000, false)
	m.rail.Move(-1, false)
	if sel, _ := m.rail.Selected(); sel.Kind != uirail.UsageRow {
		t.Fatalf("cursor on %v, want the AI usage header", sel.Kind)
	}
	if _, cmd := m.handleKey(key("u")); cmd != nil {
		m.handleMsg(opencodeStatsMsgFrom(t, cmd))
	}
	if len(m.surfaces) != 1 {
		t.Fatalf("u on the AI usage header did not open the card")
	}
	for _, step := range []struct {
		key  string
		want []string
	}{
		{"", []string{"AI usage · 24h", "claude@work", "64%", "↻14:20", "182k tokens · ≈$1.50", "opencode", "1.0k tokens · ≈$1.25", "limits not supported", "this manager ran", "the CLI's estimate"}},
		{"l", []string{"AI usage · 7d", "282k tokens · ≈$4.00", "7.0k tokens · ≈$7.25"}},
		{"l", []string{"AI usage · 30d", "1.3M tokens · ≈$14.00", "30.0k tokens · ≈$30.25"}},
		{"l", []string{"AI usage · all", "3.3M tokens · ≈$34.00"}},
		{"l", []string{"AI usage · 24h"}},
		{"h", []string{"AI usage · all"}},
	} {
		if step.key != "" {
			_, cmd := m.handleKey(key(step.key))
			if cmd != nil {
				if msg, ok := cmd().(opencodeStatsMsg); ok {
					m.handleMsg(msg)
				}
			}
		}
		frame := cardFrame(m)
		for _, want := range step.want {
			if !strings.Contains(frame, want) {
				t.Fatalf("after %q missing %q:\n%s", step.key, want, frame)
			}
		}
	}
	if asked[-1] != 1 || asked[1] != 1 {
		t.Fatalf("OpenCode asked %v, want each window once and kept", asked)
	}
	m.handleKey(key("esc"))
	if len(m.surfaces) != 0 {
		t.Fatal("esc did not close the card")
	}
}

func TestUsageCardAnswersTheMouse(t *testing.T) {
	m := usageCardModel(t, func(map[string]string, int) (usage.Totals, error) { return usage.Totals{}, nil })
	m.openUsage()
	lines := strings.Split(cardFrame(m), "\n")
	find := func(text string) (x, y int) {
		for y, l := range lines {
			if i := strings.Index(l, text); i >= 0 {
				return len([]rune(l[:i])), y
			}
		}
		t.Fatalf("no %q in the frame", text)
		return 0, 0
	}
	click := func(x, y int) {
		m.Update(tea.MouseMsg{X: x, Y: y, Action: tea.MouseActionPress, Button: tea.MouseButtonLeft})
		m.Update(tea.MouseMsg{X: x, Y: y, Action: tea.MouseActionRelease, Button: tea.MouseButtonLeft})
	}
	x, y := find("30d")
	click(x+1, y)
	if !strings.Contains(cardFrame(m), "AI usage · 30d") {
		t.Fatalf("a click on 30d did not select it:\n%s", cardFrame(m))
	}
	x, y = find("▸")
	click(x, y)
	if !strings.Contains(cardFrame(m), "AI usage · all") {
		t.Fatal("a click on ▸ did not step on")
	}
	x, y = find("◂")
	click(x, y)
	if !strings.Contains(cardFrame(m), "AI usage · 30d") {
		t.Fatal("a click on ◂ did not step back")
	}
	x, y = find("longer window")
	click(x, y)
	if !strings.Contains(cardFrame(m), "AI usage · all") {
		t.Fatal("the foot's l did not answer the mouse")
	}
	x, y = find("close")
	click(x, y)
	if len(m.surfaces) != 0 {
		t.Fatal("the foot's close did not answer the mouse")
	}
}

func TestUsageCardIsOffWithUsageMeters(t *testing.T) {
	m := usageCardModel(t, nil)
	m.prefs.hideUsage = true
	m.openUsage()
	if len(m.surfaces) != 0 {
		t.Fatal("usage meters off still opens the card")
	}
}

func TestUsageCardSaysWhyOpencodeIsUnavailable(t *testing.T) {
	m := usageCardModel(t, func(map[string]string, int) (usage.Totals, error) {
		return usage.Totals{}, errString("opencode not found")
	})
	cmd := m.openUsage()
	m.handleMsg(opencodeStatsMsgFrom(t, cmd))
	if frame := cardFrame(m); !strings.Contains(frame, "unavailable (opencode not found)") {
		t.Fatalf("missing the reason:\n%s", frame)
	}
}

type errString string

func (e errString) Error() string { return string(e) }
