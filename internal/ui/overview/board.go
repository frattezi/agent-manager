package overview

import (
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/YoanWai/agent-manager/internal/ui/runs"
	"github.com/YoanWai/agent-manager/internal/ui/tickets"
)

// Board is a Project's five Ticket stage counts as its Ticket Snapshot last
// said them.
type Board struct {
	// Counts follow tickets.Statuses.
	Counts [5]int
	// Age is how long ago the snapshot was taken; Stale says it is old enough
	// that acting on the counts would be a mistake.
	Age   string
	Stale bool
}

// stageLabels are Fractory's Ticket statuses as the line words them.
var stageLabels = [5]string{"backlog", "ready", "in progress", "in review", "done"}

// WithBoards gives each Project the Board of the snapshot taken of its
// checkout. A Project with none keeps a nil Board: its board is unknown.
func WithBoards(o Runs, snapshots []tickets.Snapshot, now time.Time) Runs {
	byName := map[string]tickets.Snapshot{}
	for _, s := range snapshots {
		byName[s.Name()] = s
	}
	o.Projects = slices.Clone(o.Projects)
	for i := range o.Projects {
		if s, ok := byName[o.Projects[i].Name]; ok {
			o.Projects[i].Board = &Board{Counts: s.Counts(), Age: tickets.Age(s, now), Stale: tickets.Stale(s, now)}
			o.Projects[i].Topics = topics(o.Projects[i], &s)
		}
	}
	return o
}

// WithStages replaces each Project's Stage counts with counts keyed by
// Project name, which the caller computed with what Compute cannot see: the
// answers and the Ticket Snapshot.
func WithStages(o Runs, counts map[string]map[runs.Stage]int) Runs {
	o.Projects = slices.Clone(o.Projects)
	for i := range o.Projects {
		o.Projects[i].Stages = counts[o.Projects[i].Name]
	}
	return o
}

// stages is the Project's line of stage counts, or the words that its board is
// unknown.
func (p painter) stages(project Project) string {
	b := project.Board
	if b == nil {
		return p.label("board unknown")
	}
	parts := make([]string, len(stageLabels))
	for i, label := range stageLabels {
		parts[i] = strconv.Itoa(b.Counts[i]) + " " + label
	}
	line := p.label(strings.Join(parts, p.sep()))
	if b.Stale {
		line += " " + p.fg(p.palette.Waiting).Render("old: read "+b.Age+" ago")
	}
	return line
}
