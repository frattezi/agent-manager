package rail_test

import (
	"strings"
	"testing"
	"time"

	"github.com/YoanWai/agent-manager/internal/ui/rail"
	"github.com/YoanWai/agent-manager/internal/ui/runs"
	"github.com/charmbracelet/x/ansi"
)

func narrowRunRow(t *testing.T, run rail.Run, terminal, railWidth int) string {
	t.Helper()
	model := rail.New(nil)
	model.Reconcile(rail.Snapshot{Runs: []rail.Run{run, {ID: "o", Ticket: "jira:O-1", Status: "queued", Stage: runs.StageRunning, Project: "other"}}})
	ctx := renderContext(railWidth, 8)
	ctx.TerminalWidth = terminal
	for _, line := range model.Render(ctx, rail.Frame{}).Lines {
		if text := ansi.Strip(line.Text); strings.Contains(text, string([]rune(run.Title)[0])) {
			return strings.TrimRight(text, " ")
		}
	}
	t.Fatalf("no run row at %d columns", terminal)
	return ""
}

func TestRunRowKeepsItsTitleUnder120Columns(t *testing.T) {
	titles := map[string]string{
		"latin": "Wire the favicon into the footer",
		"cjk":   "ログイン画面のファビコンをフッターに追加する",
		"emoji": "🚀🚀🚀🚀🚀🚀🚀🚀🚀🚀🚀🚀 launch the footer",
	}
	for name, title := range titles {
		run := rail.Run{ID: "r", Ticket: "github:o/r#270", Status: "done", Stage: runs.StageRunning, Project: "esquerda", Title: title, Number: "PR 293"}
		narrow := narrowRunRow(t, run, 100, 34)
		if strings.Contains(narrow, "esquerda") || strings.Contains(narrow, " done") {
			t.Errorf("%s: 100 columns keeps what the heading says: %q", name, narrow)
		}
		lead := strings.Index(narrow, string([]rune(title)[0]))
		if lead < 0 {
			t.Fatalf("%s: no title in %q", name, narrow)
		}
		if shown := ansi.StringWidth(strings.TrimRight(narrow[lead:], " 0123456789PR#")); shown < 20 {
			t.Errorf("%s: title shows %d cells: %q", name, shown, narrow)
		}
		if got := ansi.StringWidth(narrow); got > 34 {
			t.Errorf("%s: row is %d columns: %q", name, got, narrow)
		}
		at120, at150 := narrowRunRow(t, run, 120, 34), narrowRunRow(t, run, 150, 34)
		if at120 != at150 {
			t.Errorf("%s: 120 and 150 columns differ:\n%q\n%q", name, at120, at150)
		}
		if strings.Contains(at120, "done") {
			t.Errorf("%s: 120 columns repeats the state word: %q", name, at120)
		}
	}
}

func TestRunRowKeepsItsFactAt100And120And150Columns(t *testing.T) {
	titles := map[string]string{"latin": "Show the upload progress in the footer", "cjk": "ログイン画面のファビコンをフッターに追加する"}
	for name, title := range titles {
		running := rail.Run{ID: "r", Ticket: "x", Status: "running", Stage: runs.StageRunning, Project: "esquerda", Title: title, Activity: "implement", Step: 1, Steps: []string{"a", "b", "c"}}
		for terminal, want := range map[int]string{100: "▰▰▱", 120: "implement ▰▰▱", 150: "implement ▰▰▱"} {
			row := narrowRunRow(t, running, terminal, 45)
			if !strings.Contains(row, want) || strings.Contains(row, " P ") || strings.Contains(row, "running") {
				t.Errorf("%s at %d: %q lacks %q", name, terminal, row, want)
			}
			if got := ansi.StringWidth(row); got > 45 {
				t.Errorf("%s at %d: row is %d columns: %q", name, terminal, got, row)
			}
		}
		failed := rail.Run{ID: "f", Ticket: "x", Status: "failed", Stage: runs.StageFailed, Project: "esquerda", Title: title, Failure: "agent", Since: time.Now().Add(-4 * time.Hour)}
		for _, terminal := range []int{100, 120, 150} {
			row := narrowRunRow(t, failed, terminal, 45)
			if !strings.Contains(row, "4h") || strings.Contains(row, "failed") {
				t.Errorf("%s failed at %d: %q", name, terminal, row)
			}
		}
	}
}
