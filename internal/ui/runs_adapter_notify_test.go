package ui

import (
	"testing"
	"time"

	"github.com/YoanWai/agent-manager/internal/notify"
	"github.com/YoanWai/agent-manager/internal/ui/runs"
)

func TestRunAlertsFireOnTransitionsOnly(t *testing.T) {
	t.Parallel()
	now := time.Now()
	rec := func(id, ticket, status string) runs.Record {
		return runs.Record{
			Version: 1, ID: id, TicketRef: ticket, Status: status, RepoPath: "/src/web", Branch: "fractory/" + id,
			LogPath: "/tmp/o.log", CreatedAt: now, UpdatedAt: now, FinishedAt: now, Mode: runs.ModeWork,
		}
	}
	m := buildModel(t)
	step := func(list ...runs.Record) []notify.Event {
		m.workspace.runs.list = list
		return m.runAlertEvents()
	}

	// The first poll sets the baseline even when Runs already need the owner.
	if got := step(rec("a1", "o/web#1", runs.StatusNeedsHuman), rec("b1", "o/web#2", runs.StatusRunning)); len(got) != 0 {
		t.Fatalf("first poll raised %v", got)
	}
	// Nothing changed.
	if got := step(rec("a1", "o/web#1", runs.StatusNeedsHuman), rec("b1", "o/web#2", runs.StatusRunning)); len(got) != 0 {
		t.Fatalf("unchanged poll raised %v", got)
	}
	// A running Run that asks, then one that fails.
	got := step(rec("a1", "o/web#1", runs.StatusNeedsHuman), rec("b1", "o/web#2", runs.StatusNeedsHuman))
	if len(got) != 1 || got[0].Kind != notify.Waiting || got[0].ID != "b1" {
		t.Fatalf("needs-human transition = %v", got)
	}
	got = step(rec("a1", "o/web#1", runs.StatusNeedsHuman), rec("b1", "o/web#2", runs.StatusFailed))
	if len(got) != 1 || got[0].Kind != notify.Errored || got[0].ID != "b1" {
		t.Fatalf("failed transition = %v", got)
	}
	// A Ticket that recovers leaves the lists and raises nothing.
	if got := step(rec("a1", "o/web#1", runs.StatusRunning), rec("b1", "o/web#2", runs.StatusRunning)); len(got) != 0 {
		t.Fatalf("recovery raised %v", got)
	}
}
