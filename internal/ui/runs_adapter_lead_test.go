package ui

import (
	"strings"
	"testing"
	"time"

	"github.com/YoanWai/agent-manager/internal/ui/runs"
	"github.com/charmbracelet/x/ansi"
)

func runDetailText(t *testing.T, m *Model, width int) []string {
	t.Helper()
	lines, ok := m.runContentLines(width)
	if !ok {
		t.Fatal("no detail for a selected run")
	}
	var text []string
	for _, line := range lines {
		plain := ansi.Strip(line.Text)
		if w := ansi.StringWidth(plain); w > width {
			t.Fatalf("line %q is %d cells wide at width %d", plain, w, width)
		}
		text = append(text, plain)
	}
	return text
}

func lineIndex(t *testing.T, text []string, prefix string) int {
	t.Helper()
	for i, line := range text {
		if strings.HasPrefix(strings.TrimSpace(line), prefix) {
			return i
		}
	}
	t.Fatalf("no line starting %q in:\n%s", prefix, strings.Join(text, "\n"))
	return -1
}

func TestNeedsHumanRunLeadsWithTheQuestionBeforeTheFacts(t *testing.T) {
	t.Parallel()
	for _, width := range []int{100, 60} {
		m := buildModel(t)
		list := testRuns()
		list[0].WorktreePath = "/Users/someone/Work/Pixulecos/cortadas/.sandcastle/worktrees/fractory-423-keep-the-export-state-on-the-server-mark"
		loadRuns(t, m, list)
		selectRun(t, m, "r1")
		text := runDetailText(t, m, width)
		heading := lineIndex(t, text, "Needs a human")
		question := lineIndex(t, text, "Which table")
		if heading != 1 || question != 2 {
			t.Fatalf("width %d: question at %d/%d, want the title, then the lead:\n%s", width, heading, question, strings.Join(text, "\n"))
		}
		if facts := lineIndex(t, text, "Ticket"); facts <= question {
			t.Fatalf("width %d: facts at %d come before the question at %d", width, facts, question)
		}
	}
}

func TestFailedRunLeadsWithFailureKindSummaryAndKeys(t *testing.T) {
	t.Parallel()
	for _, width := range []int{100, 60} {
		m := buildModel(t)
		failed := runs.Record{Version: 1, ID: "f1", TicketRef: "jira:ABC-3", Status: runs.StatusFailed, Branch: "fractory/abc-3",
			LogPath: "/tmp/f1.log", UpdatedAt: time.Now(),
			Failure: &runs.Failure{Kind: "infra"},
			Result:  &runs.Result{Outcome: "failed", Summary: "The container ran out of disk space while installing dependencies"}}
		failed.Failure.Recovery = &struct {
			Attempt int  `json:"attempt"`
			Of      int  `json:"of"`
			Spent   bool `json:"spent"`
		}{Attempt: 2, Of: 2, Spent: true}
		loadRuns(t, m, []runs.Record{failed})
		selectRun(t, m, "f1")
		text := runDetailText(t, m, width)
		if kind := lineIndex(t, text, "Failed: infra"); kind != 1 {
			t.Fatalf("width %d: failure heading at %d, want second, under the title:\n%s", width, kind, strings.Join(text, "\n"))
		}
		summary := lineIndex(t, text, "The container")
		recovery := lineIndex(t, text, "Recovery attempt 2 of 2, spent")
		keys := lineIndex(t, text, "R re-runs it")
		facts := lineIndex(t, text, "Ticket")
		if !(summary < recovery && recovery < keys && keys < facts) {
			t.Fatalf("width %d: order summary %d, recovery %d, keys %d, facts %d:\n%s", width, summary, recovery, keys, facts, strings.Join(text, "\n"))
		}
	}
}

func TestDoneRunKeepsFactsFirst(t *testing.T) {
	t.Parallel()
	m := buildModel(t)
	loadRuns(t, m, testRuns())
	selectRun(t, m, "r2")
	text := runDetailText(t, m, 100)
	if !strings.HasPrefix(strings.TrimSpace(text[0]), "Ticket") {
		t.Fatalf("a done Run leads with %q, want the Ticket fact", text[0])
	}
}
