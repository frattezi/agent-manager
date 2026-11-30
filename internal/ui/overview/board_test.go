package overview

import (
	"strings"
	"testing"
	"time"

	"github.com/YoanWai/agent-manager/internal/ui/presentation"
	"github.com/YoanWai/agent-manager/internal/ui/runs"
	"github.com/YoanWai/agent-manager/internal/ui/tickets"
	"github.com/charmbracelet/x/ansi"
)

func TestProjectHeaderShowsStageCountsOrSaysTheBoardIsUnknown(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)
	list := []runs.Record{
		run("1", "o/api#1", "api", runs.StatusRunning, time.Minute, nil),
		run("2", "o/web#1", "web", runs.StatusRunning, time.Minute, nil),
	}
	snap := tickets.Snapshot{RepoPath: "/code/api", UpdatedAt: now.Add(-time.Hour), Tickets: []tickets.Ticket{
		{Ref: "o/api#1", Status: "ready"}, {Ref: "o/api#2", Status: "ready"}, {Ref: "o/api#3", Status: "done"},
	}}
	o := WithBoards(Compute(list, WindowAll, now, nil, nil), []tickets.Snapshot{snap}, now)
	text := ansi.Strip(strings.Join(Draw(o, 120, "W", presentation.GlyphModeAdvanced, testPalette).Lines, "\n"))
	for _, want := range []string{"0 backlog · 2 ready · 0 in progress · 0 in review · 1 done", "old: read 1h ago", "board unknown"} {
		if !strings.Contains(text, want) {
			t.Errorf("missing %q in:\n%s", want, text)
		}
	}
	if strings.Count(text, "board unknown") != 1 {
		t.Errorf("only the Project with no snapshot is unknown:\n%s", text)
	}
}
