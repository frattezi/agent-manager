package rail_test

import (
	"testing"

	"github.com/YoanWai/agent-manager/internal/keybind"
	"github.com/YoanWai/agent-manager/internal/ui/pullrequests"
	"github.com/YoanWai/agent-manager/internal/ui/rail"
	"github.com/YoanWai/agent-manager/internal/ui/runs"
)

func attentionSnapshot() rail.Snapshot {
	return rail.Snapshot{
		Groups: []string{"work"},
		Sessions: []rail.Session{
			{ID: "s1", Name: "s1", Group: "work", Status: "waiting"},
			{ID: "s2", Name: "s2", Status: "working"},
			{ID: "s3", Name: "s3", Status: "errored"},
		},
		Runs: []rail.Run{
			{ID: "r1", Ticket: "github:o/r#1", Status: "needs-human", Stage: runs.StageNeedsYou},
			{ID: "r2", Ticket: "github:o/r#2", Status: "failed", Stage: runs.StageFailed},
			{ID: "r3", Ticket: "github:o/r#3", Status: "running", Stage: runs.StageRunning},
		},
		PullRequests: []rail.PRProject{{Name: "o/r", PullRequests: []rail.PullRequest{
			{URL: "u1", Number: 1, Mark: pullrequests.Failing},
			{URL: "u2", Number: 2, Mark: pullrequests.Ready},
		}}},
		Automations: []rail.Automation{{ID: "a1", Name: "nightly", LastStatus: "needs-human"}, {ID: "a2", Name: "ok", LastStatus: "done"}},
	}
}

func jump(model *rail.Model) rail.Selection {
	model.Key(keyFor("]"), rail.Frame{}, rail.KeyContext{ListKeys: keybind.DefaultList()})
	selected, _ := model.Selected()
	return selected
}

func TestAttentionCountsEverySection(t *testing.T) {
	model := rail.New(nil)
	model.Reconcile(attentionSnapshot())
	waiting, failed := model.Attention().Counts()
	if waiting != 3 || failed != 3 {
		t.Fatalf("counts = %d waiting, %d failed", waiting, failed)
	}
	model.Reconcile(rail.Snapshot{Sessions: []rail.Session{{ID: "x", Status: "working"}}})
	if got := model.Attention().Reading(); got != "nothing needs you" {
		t.Fatalf("reading = %q", got)
	}
}

func TestJumpVisitsEveryRowInOrderThroughFoldsAndWraps(t *testing.T) {
	model := rail.New([]string{"work"})
	model.Reconcile(attentionSnapshot())
	model.SetCollapsed("work", true)
	model.Focus(rail.Selection{Kind: rail.GroupRow})
	want := []rail.Selection{
		{Kind: rail.SessionRow, SessionID: "s3"},
		{Kind: rail.SessionRow, SessionID: "s1", Group: "work"},
		{Kind: rail.RunRow, Run: "r1"},
		{Kind: rail.RunRow, Run: "r2"},
		{Kind: rail.PullRequestRow, Project: "o/r", PullRequest: "u1"},
		{Kind: rail.AutomationRow, Automation: "a1"},
		{Kind: rail.SessionRow, SessionID: "s3"},
	}
	for i, selection := range want {
		if got := jump(&model); got != selection {
			t.Fatalf("jump %d = %+v, want %+v", i, got, selection)
		}
	}
	if model.IsCollapsed("work") {
		t.Fatal("the jump left the group folded")
	}
}

func TestJumpUnfoldsSectionsAndStageHeadings(t *testing.T) {
	model := rail.New(nil)
	model.Reconcile(attentionSnapshot())
	for _, selection := range []rail.Selection{{Kind: rail.RunStageRow, Stage: runs.StageFailed}, {Kind: rail.RunsRow}} {
		model.Focus(selection)
		model.Key(keyFor("enter"), rail.Frame{}, rail.KeyContext{ListKeys: keybind.DefaultList()})
	}
	model.Focus(rail.Selection{Kind: rail.SessionRow, SessionID: "s1", Group: "work"})
	if got := jump(&model); got.Run != "r1" {
		t.Fatalf("jump over a folded Runs section = %+v", got)
	}
	if got := jump(&model); got.Run != "r2" {
		t.Fatalf("jump = %+v", got)
	}
}

func TestAttentionFilterReadsTheSharedList(t *testing.T) {
	model := rail.New(nil)
	model.Reconcile(attentionSnapshot())
	model.Focus(rail.Selection{Kind: rail.GroupRow})
	model.SetFilteringAttention(true)
	var got []string
	for _, row := range model.Rows() {
		switch row.Kind {
		case rail.SessionRow:
			got = append(got, row.SessionID)
		case rail.RunRow:
			got = append(got, row.Run)
		case rail.PullRequestRow:
			got = append(got, row.PullRequest)
		case rail.AutomationRow:
			got = append(got, row.Automation)
		}
	}
	want := []string{"s3", "s1", "r1", "r2", "u1", "a1"}
	if len(got) != len(want) {
		t.Fatalf("rows = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("rows = %v, want %v", got, want)
		}
	}
}
