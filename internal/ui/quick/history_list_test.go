package quick

import (
	"strings"
	"testing"
	"time"

	"github.com/YoanWai/agent-manager/internal/ui/presentation"
	"github.com/YoanWai/agent-manager/internal/ui/spawn"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

func historyBar(t *testing.T) (*Bar, *fakeHost, spawn.Styles) {
	h := &fakeHost{prompt: &fakePrompt{text: "draft"}, settings: map[string]string{}, selected: true}
	q := NewBar(h, []string{"claude"}, 0, false)
	st := spawn.Styles{Input: func(in textinput.Model) string { return in.View() }}
	return &q, h, st
}

func TestHistoryListRecallsAndFilters(t *testing.T) {
	q, h, st := historyBar(t)
	if _, request := q.HandleKey(h, tea.KeyMsg{Type: tea.KeyCtrlP}); !request.LoadHistory {
		t.Fatalf("ctrl+p asked for %+v", request)
	}
	if view := q.View(h, Facts{Styles: st}, 100, 6); !strings.Contains(view, "loading prompt history") {
		t.Fatalf("a read in flight says nothing:\n%s", view)
	}
	rows := []HistoryRow{
		{Text: "first line\n\n  second   line about zebras", Sent: true, At: time.Now().Add(-5 * time.Minute)},
		{Text: "other", At: time.Now().Add(-2 * time.Hour)},
	}
	q.LoadHistory(h, rows, nil)
	if h.prompt.text != "draft" {
		t.Fatalf("the read that opened the list stepped the walk: %q", h.prompt.text)
	}
	view := q.View(h, Facts{Styles: st}, 100, 6)
	for _, want := range []string{"5m ago", "sent", "closed", "first line second line about zebras"} {
		if !strings.Contains(view, want) {
			t.Fatalf("missing %q:\n%s", want, view)
		}
	}
	q.HandleKey(h, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("zebras")})
	if view = q.View(h, Facts{Styles: st}, 100, 6); strings.Contains(view, "other") {
		t.Fatalf("the filter kept a non-match:\n%s", view)
	}
	q.HandleKey(h, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("!")})
	if view = q.View(h, Facts{Styles: st}, 100, 6); !strings.Contains(view, "no prompt matches") {
		t.Fatalf("no-match line missing:\n%s", view)
	}
	q.HandleKey(h, tea.KeyMsg{Type: tea.KeyBackspace})
	q.HandleKey(h, tea.KeyMsg{Type: tea.KeyEnter})
	if h.prompt.text != rows[0].Text || q.historyList.Open() {
		t.Fatalf("enter recalled %q", h.prompt.text)
	}
}

func TestHistoryListEscAndClickAndBasicGlyphs(t *testing.T) {
	q, h, st := historyBar(t)
	q.LoadHistory(h, []HistoryRow{{Text: "one", Sent: true, At: time.Now()}, {Text: "two", At: time.Now()}}, nil)
	q.HandleKey(h, tea.KeyMsg{Type: tea.KeyCtrlP})
	st.GlyphMode = presentation.GlyphModeBasic
	view := q.View(h, Facts{Styles: st}, 100, 6)
	if !strings.Contains(view, "> sent") || !strings.Contains(view, "x closed") {
		t.Fatalf("basic glyphs:\n%s", view)
	}
	if legend := q.Legend(h, presentation.DefaultGlyphMode); legend[2] != [2]string{"↵", "recall"} {
		t.Fatalf("legend = %v", legend)
	}
	q.HandleKey(h, tea.KeyMsg{Type: tea.KeyEsc})
	if q.historyList.Open() || h.prompt.text != "draft" {
		t.Fatal("esc must close the list and leave the draft")
	}
	q.HandleKey(h, tea.KeyMsg{Type: tea.KeyCtrlP})
	q.View(h, Facts{Styles: st}, 100, 6)
	hit, ok := q.HitAt(5, 2)
	if !ok || hit.Action != ClickHistory {
		t.Fatalf("no click on the second row: %+v", hit)
	}
	q.Click(h, hit)
	if h.prompt.text != "two" {
		t.Fatalf("click recalled %q", h.prompt.text)
	}
}

func TestHistoryListEmpty(t *testing.T) {
	q, h, st := historyBar(t)
	q.LoadHistory(h, nil, nil)
	q.HandleKey(h, tea.KeyMsg{Type: tea.KeyCtrlP})
	if view := q.View(h, Facts{Styles: st}, 100, 6); !strings.Contains(view, "no prompts recorded yet") {
		t.Fatalf("empty history says nothing:\n%s", view)
	}
}
