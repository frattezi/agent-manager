package overview

import (
	"cmp"
	"path/filepath"
	"slices"
	"time"

	"github.com/YoanWai/agent-manager/internal/ui/runs"
	"github.com/YoanWai/agent-manager/internal/ui/worktrees"
)

// Worktree is one open worktree of a Project.
type Worktree struct {
	Repo   string
	Path   string
	Branch string
	// Ticket is the Ticket Ref of the Run that made it.
	Ticket string
	RunID  string
	Age    time.Duration
	// Session is the name of the session attached to it, empty with none.
	Session string
	Dirty   bool
}

// Worktrees is a Project's Worktrees lane.
type Worktrees struct {
	// Key identifies the lane across redraws, for its open state.
	Key  string
	Rows []Worktree
	// Old says a repository could not be read, so its rows are from an earlier
	// reading; ReadAge is how long ago that was.
	Old     bool
	ReadAge time.Duration
}

// Dirty is how many of the open worktrees hold uncommitted work.
func (w Worktrees) Dirty() int {
	n := 0
	for _, row := range w.Rows {
		if row.Dirty {
			n++
		}
	}
	return n
}

// Shown is whether the Project draws the lane at all.
func (w Worktrees) Shown() bool { return len(w.Rows) > 0 || w.Old }

// WithWorktrees gives each Project the worktrees its Runs name that the
// repository still lists. A Run counts when it carries a worktree path and no
// cleanup; the reading then confirms the path, so a worktree Fractory removed
// is never listed. sessions maps a worktree path to the session attached to it.
func WithWorktrees(o Runs, list []runs.Record, readings worktrees.Readings, sessions map[string]string, now time.Time) Runs {
	o.Projects = slices.Clone(o.Projects)
	for i := range o.Projects {
		name := o.Projects[i].Name
		lane := Worktrees{Key: name + "\x00worktrees"}
		byPath := map[string]*Worktree{}
		newest := map[string]time.Time{}
		oldest := map[string]time.Time{}
		for _, run := range list {
			if cmp.Or(run.Project(), NoProject) != name || run.WorktreePath == "" || !run.CleanedAt.IsZero() {
				continue
			}
			reading, read := readings[run.RepoPath]
			if !read {
				continue
			}
			if reading.Old {
				lane.Old = true
				if age := now.Sub(reading.At); age > lane.ReadAge || reading.At.IsZero() {
					lane.ReadAge = age
				}
			}
			entry, listed := reading.Has(run.WorktreePath)
			if !listed {
				continue
			}
			path := filepath.Clean(run.WorktreePath)
			wt, seen := byPath[path]
			if !seen {
				wt = &Worktree{Repo: run.RepoPath, Path: path, Branch: cmp.Or(entry.Branch, run.Branch), Dirty: entry.Dirty, Session: sessions[path]}
				byPath[path] = wt
			}
			// The latest Run on a worktree names its Ticket; the first made it.
			if at := created(run); !seen || at.After(newest[path]) {
				newest[path], wt.Ticket, wt.RunID = at, run.TicketRef, run.ID
			}
			if at := created(run); !seen || at.Before(oldest[path]) {
				oldest[path] = at
			}
		}
		for path, wt := range byPath {
			wt.Age = max(now.Sub(oldest[path]), 0)
			lane.Rows = append(lane.Rows, *wt)
		}
		slices.SortStableFunc(lane.Rows, func(a, b Worktree) int { return cmp.Or(cmp.Compare(a.Branch, b.Branch), cmp.Compare(a.Path, b.Path)) })
		o.Projects[i].Worktrees = lane
	}
	return o
}
