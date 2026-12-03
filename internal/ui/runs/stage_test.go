package runs

import (
	"testing"
	"time"

	"github.com/YoanWai/agent-manager/internal/ui/tickets"
)

func TestStageOfEachLatestRun(t *testing.T) {
	t0 := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	cases := []struct {
		name       string
		status     string
		answered   bool
		solved     bool
		ticketDone bool
		want       Stage
	}{
		{"needs-human asks", StatusNeedsHuman, false, false, false, StageNeedsYou},
		{"answered leaves", StatusNeedsHuman, true, false, false, StageNone},
		{"failed", StatusFailed, false, false, false, StageFailed},
		{"running", StatusRunning, false, false, false, StageRunning},
		{"queued", StatusQueued, false, false, false, StageQueued},
		{"done", StatusDone, false, false, false, StageFinished},
		{"solved failed", StatusFailed, false, true, false, StageFinished},
		{"failed on a done Ticket", StatusFailed, false, false, true, StageFinished},
		{"needs-human on a done Ticket", StatusNeedsHuman, false, false, true, StageFinished},
		{"running on a done Ticket", StatusRunning, false, false, true, StageRunning},
	}
	for _, c := range cases {
		ticket := Tickets([]Record{run("a", "jira:A", "jira:A", c.status, t0)}, nil, map[string]bool{"a": c.solved})[0]
		if got := ticket.Stage(c.answered, c.ticketDone); got != c.want {
			t.Errorf("%s: stage %q, want %q", c.name, got, c.want)
		}
	}
}

func TestDoneMatchesTheTicketByProjectAndRef(t *testing.T) {
	snapshots := []tickets.Snapshot{{RepoPath: "/r", Tickets: []tickets.Ticket{{Ref: "o/r#1", Status: "done"}, {Ref: "o/r#2", Status: "ready"}}}}
	record := func(ref string) Record { return Record{RepoPath: "/r", TicketRef: ref} }
	for ref, want := range map[string]bool{"o/r#1": true, "github:o/r#1": true, "github:o/r#2": false, "github:o/r#10": false} {
		if got := Done(snapshots, record(ref)); got != want {
			t.Errorf("Done(%q) = %v, want %v", ref, got, want)
		}
	}
	if Done(snapshots, Record{RepoPath: "/other", TicketRef: "o/r#1"}) {
		t.Error("another Project's Ticket matched")
	}
}

func TestAgo(t *testing.T) {
	now := time.Date(2026, 1, 3, 0, 0, 0, 0, time.UTC)
	for d, want := range map[time.Duration]string{30 * time.Second: "30s", 12 * time.Minute: "12m", 3 * time.Hour: "3h", 50 * time.Hour: "2d"} {
		if got := Ago(now.Add(-d), now); got != want {
			t.Errorf("Ago(%v) = %q, want %q", d, got, want)
		}
	}
}
