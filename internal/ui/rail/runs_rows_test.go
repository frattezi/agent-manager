package rail_test

import (
	"github.com/YoanWai/agent-manager/internal/keybind"
	"github.com/YoanWai/agent-manager/internal/ui/runs"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/YoanWai/agent-manager/internal/ui/rail"
	"github.com/charmbracelet/x/ansi"
)

func runRowAt(t *testing.T, run rail.Run, width int) string {
	t.Helper()
	model := rail.New(nil)
	model.Reconcile(rail.Snapshot{Runs: []rail.Run{run, {ID: "o", Ticket: "jira:O-1", Status: "queued", Stage: runs.StageRunning, Project: "other"}}})
	for _, line := range model.Render(renderContext(width, 8), rail.Frame{}).Lines {
		if text := ansi.Strip(line.Text); strings.Contains(text, "done") {
			return strings.TrimRight(text, " ")
		}
	}
	t.Fatalf("no run row at width %d", width)
	return ""
}

func TestRunRowReadsAsWork(t *testing.T) {
	run := rail.Run{ID: "r", Ticket: "github:o/r#270", Status: "done", Stage: runs.StageRunning, Mode: "work", Project: "esquerda", Title: "Wire the favicon into the footer", Number: "PR 293"}
	wide := runRowAt(t, run, 80)
	for _, want := range []string{"esquerda", "Wire the favicon into the footer", "PR 293", "W done"} {
		if !strings.Contains(wide, want) {
			t.Errorf("wide row lacks %q: %q", want, wide)
		}
	}
	if strings.Contains(wide, "github:") {
		t.Errorf("wide row shows the forge: %q", wide)
	}
	narrow := runRowAt(t, run, 30)
	if strings.Contains(narrow, "esquerda") {
		t.Errorf("narrow row keeps the Project: %q", narrow)
	}
	if !strings.Contains(narrow, "W done") || !strings.Contains(narrow, "Wire") {
		t.Errorf("narrow row lost badge, status or Title: %q", narrow)
	}
	if got := ansi.StringWidth(narrow); got > 30 {
		t.Errorf("narrow row is %d columns: %q", got, narrow)
	}
}

func TestRunRowDropsNumberBeforeTruncatingTitle(t *testing.T) {
	run := rail.Run{ID: "r", Ticket: "github:o/r#270", Status: "done", Stage: runs.StageRunning, Mode: "work", Title: "A very long title that cannot fit", Number: "#270"}
	row := runRowAt(t, run, 30)
	if strings.Contains(row, "#270") || !strings.Contains(row, "…") || !strings.Contains(row, "W done") {
		t.Errorf("row = %q", row)
	}
}

func TestRunRowFallsBackToTicketRef(t *testing.T) {
	if row := runRowAt(t, rail.Run{ID: "r", Ticket: "jira:ABC-1", Status: "done", Stage: runs.StageRunning}, 60); !strings.Contains(row, "jira:ABC-1") {
		t.Errorf("row = %q", row)
	}
}

func TestRunSearchMatchesProjectAndTitle(t *testing.T) {
	model := rail.New(nil)
	model.Reconcile(rail.Snapshot{Runs: []rail.Run{
		{ID: "a", Ticket: "jira:A-1", Status: "done", Stage: runs.StageRunning, Project: "esquerda", Title: "Fix footer"},
		{ID: "b", Ticket: "jira:B-1", Status: "done", Stage: runs.StageRunning, Project: "other", Title: "Other"},
	}})
	for _, q := range []string{"esquerda", "footer", "a-1"} {
		model.SetSearch(q, false)
		n := 0
		for _, row := range model.Rows() {
			if row.Kind == rail.RunRow {
				n++
			}
		}
		if n != 1 {
			t.Errorf("search %q listed %d Runs", q, n)
		}
	}
}

func TestRunRowNamesItsProjectOnlyWhenTheSectionHoldsMore(t *testing.T) {
	render := func(runs ...rail.Run) string {
		model := rail.New(nil)
		model.Reconcile(rail.Snapshot{Runs: runs})
		var text string
		for _, line := range model.Render(renderContext(100, 12), rail.Frame{}).Lines {
			text += ansi.Strip(line.Text) + "\n"
		}
		return text
	}
	one := render(rail.Run{ID: "a", Ticket: "jira:A-1", Status: "running", Stage: runs.StageRunning, Project: "esquerda", Title: "Fix footer"})
	if strings.Contains(one, "esquerda") {
		t.Errorf("a one-Project section names it on the row:\n%s", one)
	}
	two := render(
		rail.Run{ID: "a", Ticket: "jira:A-1", Status: "running", Stage: runs.StageRunning, Project: "esquerda", Title: "Fix footer"},
		rail.Run{ID: "b", Ticket: "jira:B-1", Status: "running", Stage: runs.StageRunning, Project: "other", Title: "Other"})
	if !strings.Contains(two, "esquerda") || !strings.Contains(two, "other") {
		t.Errorf("a two-Project section leaves a row unnamed:\n%s", two)
	}
}

func TestRunsGroupByStageWithAgeAndFoldedQueue(t *testing.T) {
	now := time.Now()
	model := rail.New(nil)
	model.Reconcile(rail.Snapshot{Runs: []rail.Run{
		{ID: "q1", Ticket: "jira:Q-1", Status: "queued", Stage: runs.StageQueued, Project: "api", Title: "Later", Created: now.Add(-time.Hour)},
		{ID: "q2", Ticket: "jira:Q-2", Status: "queued", Stage: runs.StageQueued, Project: "web", Title: "First up", Created: now.Add(-2 * time.Hour)},
		{ID: "f", Ticket: "jira:F-1", Status: "failed", Stage: runs.StageFailed, Project: "api", Title: "Broke", Since: now.Add(-3 * time.Hour)},
		{ID: "n", Ticket: "jira:N-1", Status: "needs-human", Stage: runs.StageNeedsYou, Project: "web", Title: "Asks", Since: now.Add(-5 * time.Minute)},
		{ID: "d", Ticket: "jira:D-1", Status: "done", Stage: runs.StageFinished, Project: "web", Title: "Over"},
	}})
	var text string
	for _, line := range model.Render(renderContext(100, 14), rail.Frame{}).Lines {
		text += ansi.Strip(line.Text) + "\n"
	}
	var order []int
	for _, want := range []string{"Needs you (1)", "Failed (1)", "Queued (2)", "Finished (1)"} {
		i := strings.Index(text, want)
		if i < 0 {
			t.Fatalf("no %q heading:\n%s", want, text)
		}
		order = append(order, i)
	}
	if !slices.IsSorted(order) {
		t.Fatalf("headings out of order:\n%s", text)
	}
	if strings.Contains(text, "Running") {
		t.Errorf("an empty stage is drawn:\n%s", text)
	}
	for _, want := range []string{"5m", "3h", "api 1, web 1", "next First up"} {
		if !strings.Contains(text, want) {
			t.Errorf("frame lacks %q:\n%s", want, text)
		}
	}
	for _, hidden := range []string{"Later", "Over"} {
		if strings.Contains(text, hidden) {
			t.Errorf("folded stage shows %q:\n%s", hidden, text)
		}
	}
	model.Focus(rail.Selection{Kind: rail.RunStageRow, Stage: runs.StageQueued})
	model.Key(keyFor("enter"), rail.Frame{}, rail.KeyContext{ListKeys: keybind.DefaultList()})
	if model.SelectionCollapsed(rail.Selection{Kind: rail.RunStageRow, Stage: runs.StageQueued}) {
		t.Fatal("enter did not unfold Queued")
	}
	if folds := model.HostCollapsed(); !slices.Contains(folds, rail.HostFold{Path: "runs-open:queued"}) {
		t.Fatalf("an unfolded Queued is not kept: %v", folds)
	}
}
