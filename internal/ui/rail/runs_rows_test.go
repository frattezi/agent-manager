package rail_test

import (
	"github.com/YoanWai/agent-manager/internal/keybind"
	"github.com/YoanWai/agent-manager/internal/ui/presentation"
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
	first := string([]rune(run.Title + run.Ticket)[:4])
	for _, line := range model.Render(renderContext(width, 8), rail.Frame{}).Lines {
		if text := ansi.Strip(line.Text); strings.Contains(text, first) {
			return strings.TrimRight(text, " ")
		}
	}
	t.Fatalf("no run row at width %d", width)
	return ""
}

func TestRunRowReadsAsWork(t *testing.T) {
	run := rail.Run{ID: "r", Ticket: "github:o/r#270", Status: "done", Stage: runs.StageRunning, Mode: "work", Project: "esquerda", Title: "Wire the favicon into the footer", Number: "PR 293"}
	wide := runRowAt(t, run, 80)
	for _, want := range []string{"esquerda", "Wire the favicon into the footer", "PR 293"} {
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
	if !strings.Contains(narrow, "Wire") || strings.Contains(narrow, "done") || strings.HasSuffix(narrow, " W") {
		t.Errorf("narrow row lost its Title or repeats the state: %q", narrow)
	}
	if got := ansi.StringWidth(narrow); got > 30 {
		t.Errorf("narrow row is %d columns: %q", got, narrow)
	}
}

func TestRunRowDropsNumberBeforeTruncatingTitle(t *testing.T) {
	run := rail.Run{ID: "r", Ticket: "github:o/r#270", Status: "done", Stage: runs.StageRunning, Mode: "work", Title: "A very long title that cannot fit", Number: "#270"}
	row := runRowAt(t, run, 30)
	if strings.Contains(row, "#270") || !strings.Contains(row, "…") {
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

func TestRunRowsSayActivityFailureKindAndRecovering(t *testing.T) {
	row := func(run rail.Run, mode presentation.GlyphMode) string {
		model := rail.New(nil)
		model.Reconcile(rail.Snapshot{Runs: []rail.Run{run}})
		ctx := renderContext(80, 8)
		ctx.GlyphMode = mode
		for _, line := range model.Render(ctx, rail.Frame{}).Lines {
			if text := ansi.Strip(line.Text); strings.Contains(text, "Ticket") {
				return text
			}
		}
		t.Fatal("no run row")
		return ""
	}
	running := rail.Run{ID: "r", Ticket: "x", Title: "Ticket", Status: "running", Stage: runs.StageRunning, Activity: "review", Step: 1, Steps: []string{"a", "b", "c", "d"}}
	if got := row(running, presentation.GlyphModeAdvanced); !strings.Contains(got, "review ▰▰▱▱") {
		t.Errorf("running row = %q", got)
	}
	if got := row(running, presentation.GlyphModeBasic); !strings.Contains(got, "review ##--") {
		t.Errorf("basic running row = %q", got)
	}
	running.Steps = nil
	if got := row(running, presentation.GlyphModeAdvanced); !strings.Contains(got, "review") || strings.Contains(got, "▰") {
		t.Errorf("row without steps = %q", got)
	}
	failed := rail.Run{ID: "f", Ticket: "x", Title: "Ticket", Status: "failed", Stage: runs.StageFailed, Failure: "infra"}
	if got := row(failed, presentation.GlyphModeAdvanced); !strings.Contains(got, "infra") || strings.Contains(got, "failed") {
		t.Errorf("failed row = %q", got)
	}
	failed.Failure = ""
	if got := row(failed, presentation.GlyphModeAdvanced); strings.Contains(got, "failed") {
		t.Errorf("failed row without a kind repeats its heading = %q", got)
	}
	recovering := rail.Run{ID: "c", Ticket: "x", Title: "Ticket", Status: "failed", Stage: runs.StageRunning, Recovering: "recovering 1 of 2"}
	if got := row(recovering, presentation.GlyphModeAdvanced); !strings.Contains(got, "↻") || !strings.Contains(got, "recovering 1 of 2") {
		t.Errorf("recovering row = %q", got)
	}
	if got := row(recovering, presentation.GlyphModeBasic); !strings.Contains(got, "r Ticket") {
		t.Errorf("basic recovering row = %q", got)
	}
}

func TestRecoveringRunsAreOutOfTheAttentionFilter(t *testing.T) {
	model := rail.New(nil)
	model.Reconcile(rail.Snapshot{Runs: []rail.Run{{ID: "c", Ticket: "x", Title: "Recovering one", Status: "failed", Stage: runs.StageRunning, Recovering: "recovering 1 of 2"}}})
	model.SetFilteringAttention(true)
	for _, line := range model.Render(renderContext(80, 8), rail.Frame{}).Lines {
		if strings.Contains(ansi.Strip(line.Text), "Recovering one") {
			t.Fatal("attention filter keeps a recovering Run")
		}
	}
}
