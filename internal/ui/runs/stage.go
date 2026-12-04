package runs

import (
	"fmt"
	"strings"
	"time"

	"github.com/YoanWai/agent-manager/internal/ui/tickets"
)

// Stage is where a Ticket stands for the owner: what needs them, what failed,
// what is going on, what waits and what is over.
type Stage string

// The stages, in the order the Runs section draws them. StageNone is a Ticket
// the section does not list: its question has been answered.
const (
	StageNone     Stage = ""
	StageNeedsYou Stage = "needs-you"
	StageFailed   Stage = "failed"
	StageRunning  Stage = "running"
	StageQueued   Stage = "queued"
	StageFinished Stage = "finished"
)

// Stages is every stage the section can draw, in order.
var Stages = []Stage{StageNeedsYou, StageFailed, StageRunning, StageQueued, StageFinished}

// Label is the stage's heading.
func (s Stage) Label() string {
	switch s {
	case StageNeedsYou:
		return "Needs you"
	case StageFailed:
		return "Failed"
	case StageRunning:
		return "Running"
	case StageQueued:
		return "Queued"
	case StageFinished:
		return "Finished"
	}
	return ""
}

// FoldedByDefault is true for the stages that start folded.
func (s Stage) FoldedByDefault() bool { return s == StageQueued || s == StageFinished }

// Stage is a pure function of the Ticket's latest Run, whether an answer
// waits for it, its solved mark and whether the Ticket Snapshot has the
// Ticket done.
func (t Ticket) Stage(answered, ticketDone bool) Stage {
	latest := t.Latest()
	switch {
	case t.Solved, t.Settled():
		return StageFinished
	case latest.Status == StatusNeedsHuman && answered:
		return StageNone
	case latest.CanRerun() && ticketDone:
		return StageFinished
	}
	if latest.Recovering() {
		return StageRunning
	}
	switch latest.Status {
	case StatusNeedsHuman:
		return StageNeedsYou
	case StatusFailed:
		return StageFailed
	case StatusRunning:
		return StageRunning
	case StatusQueued:
		return StageQueued
	}
	return StageFinished
}

// Since is when the Run last changed: the question asked or the failure.
func (r Record) Since() time.Time {
	if !r.FinishedAt.IsZero() {
		return r.FinishedAt
	}
	return r.UpdatedAt
}

// Done reports whether the snapshots hold the Run's Ticket as done. A snapshot
// names its Project by the checkout's directory, the way a Run does, and its
// ref is the Run's ticketRef with or without the tracker prefix.
func Done(snapshots []tickets.Snapshot, run Record) bool {
	for _, snapshot := range snapshots {
		if snapshot.Name() != run.Project() {
			continue
		}
		for _, t := range snapshot.Tickets {
			if t.Status == "done" && (t.Ref == run.TicketRef || strings.HasSuffix(run.TicketRef, ":"+t.Ref)) {
				return true
			}
		}
	}
	return false
}

// Ago words how long ago at was: 40s, 12m, 3h, 2d.
func Ago(at, now time.Time) string {
	if at.IsZero() {
		return ""
	}
	d := max(now.Sub(at), 0)
	switch {
	case d < time.Minute:
		return fmt.Sprintf("%ds", int(d.Seconds()))
	case d < time.Hour:
		return fmt.Sprintf("%dm", int(d.Minutes()))
	case d < 24*time.Hour:
		return fmt.Sprintf("%dh", int(d.Hours()))
	}
	return fmt.Sprintf("%dd", int(d.Hours()/24))
}

// RecoveryLabel words a Recovering Ticket's progress: "recovering 1 of 2", or
// "recovering 1" while no Run of the Ticket says how many recoveries it gets.
// It is empty when the Ticket's latest Run is not being recovered.
func (t Ticket) RecoveryLabel() string {
	latest := t.Latest()
	if !latest.Recovering() {
		return ""
	}
	attempt, of := latest.Trigger.Attempt, 0
	for _, run := range t.Runs {
		if run.Failure != nil && run.Failure.Recovery != nil {
			of = max(of, run.Failure.Recovery.Of)
			if latest.Status == StatusFailed && run.ID == latest.ID {
				attempt = run.Failure.Recovery.Attempt
			}
		}
	}
	label := fmt.Sprintf("recovering %d", attempt)
	if of > 0 {
		label += fmt.Sprintf(" of %d", of)
	}
	return label
}
