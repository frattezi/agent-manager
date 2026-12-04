package pullrequests

import (
	"fmt"
	"time"
)

// Mark is the most urgent state of a pull request. The values run most urgent
// first, so a lower Mark wins.
type Mark int

const (
	Failing Mark = iota
	Conflict
	NeedsYou
	Running
	Ready
	Quiet
)

// Marks lists every Mark, most urgent first.
var Marks = []Mark{Failing, Conflict, NeedsYou, Running, Ready, Quiet}

var markInfo = [...]struct{ label, advanced, basic, meaning string }{
	Failing:  {"failing", "✗", "X", "a check failed"},
	Conflict: {"conflict", "≠", "~", "the branch conflicts with its base"},
	NeedsYou: {"needs you", "◆", "*", "a review waits on you, changes were requested, or a draft waits"},
	Running:  {"running", "◐", "o", "checks are still running"},
	Ready:    {"ready", "✓", "+", "checks pass and nothing waits"},
	Quiet:    {"quiet", "○", "-", "nothing to do yet: a draft, or no checks"},
}

func (m Mark) Label() string   { return markInfo[m].label }
func (m Mark) Meaning() string { return markInfo[m].meaning }

// Glyph is the mark's glyph in the advanced or the basic set.
func (m Mark) Glyph(advanced bool) string {
	if advanced {
		return markInfo[m].advanced
	}
	return markInfo[m].basic
}

// State is the session status whose colour the mark reuses.
func (m Mark) State() string {
	switch m {
	case Failing, Conflict:
		return "errored"
	case NeedsYou:
		return "waiting"
	case Running:
		return "working"
	case Ready:
		return "finished"
	}
	return "idle"
}

// MarkOf is the most urgent state of pr: failing checks, merge conflict, needs
// you, checks running, ready, quiet.
func MarkOf(pr PullRequest) Mark {
	switch {
	case pr.Checks == "failing":
		return Failing
	case pr.Mergeable == "conflicting":
		return Conflict
	case pr.ReviewRequested, pr.PendingDraftReview, pr.OwnerIsAuthor && pr.ReviewDecision == "changes-requested":
		return NeedsYou
	case pr.Checks == "pending":
		return Running
	case pr.Checks == "passing" && !pr.Draft:
		return Ready
	}
	return Quiet
}

// StaleTicks is how many of Fractory's ticks old a snapshot may be.
const StaleTicks = 3

// Stale reports whether s is older than StaleTicks of its own tick interval.
func Stale(s Snapshot, now time.Time) bool {
	return now.Sub(s.TakenAt) > StaleTicks*time.Duration(s.TickIntervalSeconds)*time.Second
}

// Age words how long ago the snapshot was taken: 40s, 12m, 3h, 2d.
func Age(s Snapshot, now time.Time) string { return Since(s.TakenAt, now) }

// Since words how long before now an instant was, in the units of Age.
func Since(t, now time.Time) string {
	d := max(now.Sub(t), 0)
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
