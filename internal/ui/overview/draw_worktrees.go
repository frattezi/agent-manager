package overview

import (
	"fmt"

	"github.com/charmbracelet/x/ansi"
)

// Cells of a worktree row's right-hand block: Ticket, age and cleanliness.
const (
	worktreeTicketCells = 6
	worktreeAgeCells    = 7
	worktreeStateCells  = 5
	// worktreeSessionCells is the least room that still names a session.
	worktreeSessionCells = 34
)

// worktreeLane draws a Project's Worktrees lane: one line saying how many are
// open and how many are dirty, and under it, opened, one row each. at is the
// row of the lane's line in d.
func (p painter) worktreeLane(lane Worktrees, open bool, width, at int, d *Drawing) []string {
	if !lane.Shown() {
		return nil
	}
	mark := p.glyphs.GroupClosedGlyph
	if open {
		mark = p.glyphs.GroupOpenGlyph
	}
	counts := fmt.Sprintf("%d open"+p.sep()+"%d dirty", len(lane.Rows), lane.Dirty())
	line := "  " + mark + " " + p.fg(p.palette.Bright).Render("Worktrees") + "  " + p.label(counts)
	if lane.Old {
		line += " " + p.fg(p.palette.Waiting).Render("old: read "+span(lane.ReadAge)+" ago")
	}
	d.Lanes = append(d.Lanes, LaneLine{Row: at, Key: lane.Key})
	rows := []string{fit(line, width)}
	if !open {
		return rows
	}
	for _, wt := range lane.Rows {
		d.Worktrees = append(d.Worktrees, WorktreeRow{Row: at + len(rows), Key: lane.Key + "\x00" + wt.Path, Lane: lane.Key, Repo: wt.Repo, Path: wt.Path, Branch: wt.Branch, Ticket: number(wt.Ticket), Ref: wt.Ticket, RunID: wt.RunID, Session: wt.Session})
		rows = append(rows, p.worktreeRow(wt, width))
	}
	return rows
}

// worktreeRow is one worktree: its branch and session take the slack, and the
// Ticket, the age and whether it is clean are fixed columns. The session goes
// first at a narrow width and the state never does; dirty is said in words, so
// colour never carries it alone.
func (p painter) worktreeRow(wt Worktree, width int) string {
	state := "clean"
	color := p.palette.Finished
	if wt.Dirty {
		state, color = "dirty", p.palette.Waiting
	}
	right := fmt.Sprintf("%-*s %*s ", worktreeTicketCells, ansi.Truncate(number(wt.Ticket), worktreeTicketCells, ""), worktreeAgeCells, span(wt.Age))
	room := max(width-4-ansi.StringWidth(right)-worktreeStateCells-1, 4)
	left := wt.Branch
	if room >= worktreeSessionCells {
		session := "no session"
		if wt.Session != "" {
			session = "in " + wt.Session
		}
		left += "  " + p.label(session)
	}
	left = ansi.Truncate(left, room, "…")
	pad := room - ansi.StringWidth(left)
	return "    " + left + fmt.Sprintf("%*s", pad, "") + " " + p.label(right) + p.fg(color).Render(fmt.Sprintf("%-*s", worktreeStateCells, state))
}
