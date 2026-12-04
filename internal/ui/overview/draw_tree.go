package overview

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/charmbracelet/x/ansi"

	"github.com/YoanWai/agent-manager/internal/ui/presentation"
	"github.com/YoanWai/agent-manager/internal/ui/runs"
)

// The three right-hand columns of a work row, in display cells. They are the
// same on every row of every Project, so values line up down the screen.
const (
	stageCells  = 5
	detailCells = 22
	numberCells = 6
	// minTreeCells is the least the tree keeps before a column goes: the
	// detail first, then the stage track. The state glyph and the Ticket
	// number never go.
	minTreeCells = 18
)

// columns is which of the optional right-hand columns fit at width, and what
// the tree keeps.
func columns(width int) (tree int, stage, detail bool) {
	stage, detail = true, true
	for {
		tree = width - numberCells - 1
		if stage {
			tree -= stageCells + 1
		}
		if detail {
			tree -= detailCells + 1
		}
		switch {
		case tree >= minTreeCells || (!stage && !detail):
			return tree, stage, detail
		case detail:
			detail = false
		default:
			stage = false
		}
	}
}

// project draws one Project: its header, its stage counts and its topics. d
// collects the topic lines, at their row in d.
func (p painter) project(project Project, folded map[string]bool, open map[string]bool, showFinished bool, width int, d *Drawing) []string {
	header := p.fg(p.palette.Bright).Bold(true).Render(project.Name) + "  " + p.badge(project.Mode)
	var facts []string
	if project.Base != "" {
		facts = append(facts, "base "+project.Base)
	}
	if n := project.Stages[runs.StageRunning]; n > 0 {
		facts = append(facts, fmt.Sprintf("%d running", n))
	}
	if n := project.Stages[runs.StageNeedsYou]; n > 0 {
		facts = append(facts, fmt.Sprintf("%d needs you", n))
	}
	if len(facts) > 0 {
		header += "  " + p.label(strings.Join(facts, p.sep()))
	}
	rows := []string{fit(header, width), fit(p.stages(project), width)}
	if len(project.Topics) == 0 {
		rows = append(rows, p.label("  no unfinished work"))
	}
	for _, topic := range project.Topics {
		d.Topics = append(d.Topics, TopicLine{Row: len(d.Lines) + len(rows), Key: topic.Key})
		rows = append(rows, p.topicLine(topic, folded[topic.Key], width))
		easing := p.easing[topic.Key]
		if folded[topic.Key] && !easing {
			continue
		}
		topicRow := len(rows)
		var shown []*Node
		for _, root := range topic.Roots {
			if !root.Finished || showFinished {
				shown = append(shown, root)
			}
		}
		shown, queued := splitQueued(shown)
		marks := &marker{project: project.Name, topic: topic.Key}
		at := len(d.Lines) + len(rows)
		base := len(rows)
		for _, root := range shown {
			start := len(rows) - base
			before, beforeLanes := len(marks.rows), len(marks.lanes)
			rows = append(rows, p.node(root, "    ", "    ", "", project.Usual, showFinished, width, marks)...)
			shift(marks, before, beforeLanes, start)
		}
		rows = append(rows, p.queuedFold(queued, "    ", "    ", marks.project+"\x00"+marks.topic, len(rows)-base, width, marks)...)
		for _, row := range marks.rows {
			row.Row += at
			d.Rows = append(d.Rows, row)
		}
		for _, lane := range marks.lanes {
			lane.Row += at
			d.Lanes = append(d.Lanes, lane)
		}
		if easing && len(rows) > topicRow+1 {
			rows = rows[:topicRow+1]
			d.Rows = slices.DeleteFunc(d.Rows, func(row WorkRow) bool { return row.Row >= len(d.Lines)+len(rows) })
		}
	}
	return append(rows, p.worktreeLane(project.Worktrees, open[project.Worktrees.Key], width, len(d.Lines)+len(rows), d)...)
}

func (p painter) topicLine(topic Topic, folded bool, width int) string {
	mark := p.glyphs.GroupOpenGlyph
	if folded {
		mark = p.glyphs.GroupClosedGlyph
	}
	title := "Ungrouped"
	note := "topic not recorded"
	if topic.Ref != "" {
		title = number(topic.Ref)
		if topic.Title != "" {
			title += " " + topic.Title
		}
		note = ""
	}
	var counts []string
	if topic.Critical {
		counts = append(counts, "critical path")
	}
	for i, n := range topic.Counts {
		if n > 0 {
			counts = append(counts, fmt.Sprintf("%d %s", n, stageLabels[i]))
		}
	}
	line := "  " + mark + " " + p.fg(p.palette.Bright).Render(title)
	if note != "" {
		line += "  " + p.label(note)
	}
	return fit(line+"  "+p.label(strings.Join(counts, p.sep())), width)
}

// edges are the branch, last branch, pass-through and blank pieces.
func (p painter) edges() (branch, last, pass, blank string) {
	if p.basic {
		return "|- ", "`- ", "|  ", "   "
	}
	return "├─ ", "└─ ", "│  ", "   "
}

// heavyEdges are the critical path's pieces, in the accent: the plain set has
// no heavy glyph, so there the path's pieces are written with =.
func (p painter) heavyEdges() (branch, last string) {
	if p.basic {
		branch, last = "|= ", "`= "
	} else {
		branch, last = "┣━ ", "┗━ "
	}
	return p.fg(p.palette.Accent).Render(branch), p.fg(p.palette.Accent).Render(last)
}

// marker collects the work rows of one topic's trees, each at its row in the
// lines node returns.
type marker struct {
	project, topic string
	rows           []WorkRow
	// lanes are the queued folds drawn, at their row relative to the rows
	// the node returns.
	lanes []LaneLine
}

// node draws n as one work row led by lead, then the lines of what it is
// doing, indented by rest. parent is the Ticket the tree draws it under.
func (p painter) node(n *Node, lead, rest, parent string, usual time.Duration, showFinished bool, width int, marks *marker) []string {
	branch, last, pass, blank := p.edges()
	heavyBranch, heavyLast := p.heavyEdges()
	treeW, withStage, withDetail := columns(width)
	var color, title string
	dim := n.Run == nil || n.Join
	if n.Run == nil {
		color = p.palette.Dim
		title = n.Title
		if title == "" {
			title = number(n.Ref)
		}
	} else {
		color = p.status(n.Run.Status)
		title = n.Run.RunTitle()
		if title == "" {
			title = n.Run.TicketRef
		}
	}
	textStyle := p.fg(p.palette.Bright)
	if dim {
		textStyle = p.fg(p.palette.Dim)
	}
	left := lead + p.fg(color).Render(p.stateCell(n)) + " " + textStyle.Render(title)
	if n.Blocks > 0 {
		left += p.label(fmt.Sprintf(" blocks %d", n.Blocks))
	}
	if n.Join {
		left += p.label(" (join)")
	}
	if n.Cycle {
		left += p.fg(p.palette.Errored).Render(" (cycle)")
	}
	line := pad(left, treeW)
	if withStage {
		line += " " + p.track(n.Stage)
	}
	if withDetail {
		line += " " + pad(p.detail(n, parent, usual), detailCells)
	}
	line += " " + strings.Repeat(" ", max(numberCells-ansi.StringWidth(number(n.Ref)), 0)) + p.label(ansi.Truncate(number(n.Ref), numberCells, ""))
	rows := []string{line}
	// A Join is the same Ticket drawn again; the cursor stops on its first
	// appearance only.
	if !n.Join {
		row := WorkRow{Key: marks.project + "\x00" + n.Ref, Topic: marks.topic, Ref: n.Ref, Number: number(n.Ref), Stage: stageLabels[n.Stage]}
		if n.Run != nil {
			row.RunID = n.Run.ID
		}
		marks.rows = append(marks.rows, row)
	}
	more := pass
	if len(n.Children) == 0 {
		more = blank
	}
	for _, text := range p.lines(n, marks.project+"\x00"+n.Ref == p.selected) {
		rows = append(rows, fit(rest+more+text, width))
	}
	var shown []*Node
	for _, child := range n.Children {
		if !child.Finished || showFinished {
			shown = append(shown, child)
		}
	}
	shown, queued := splitQueued(shown)
	for i, child := range shown {
		piece, heavy, next := branch, heavyBranch, pass
		if i == len(shown)-1 && len(queued) == 0 {
			piece, heavy, next = last, heavyLast, blank
		}
		if child.Critical {
			piece = heavy
		}
		at, first, firstLane := len(rows), len(marks.rows), len(marks.lanes)
		rows = append(rows, p.node(child, rest+piece, rest+next, n.Ref, usual, showFinished, width, marks)...)
		shift(marks, first, firstLane, at)
	}
	return append(rows, p.queuedFold(queued, rest+last, rest+blank, marks.project+"\x00"+marks.topic+"\x00"+n.Ref, len(rows), width, marks)...)
}

// shift moves the rows and folds a node added since first and firstLane down
// by at.
func shift(marks *marker, first, firstLane, at int) {
	for i := first; i < len(marks.rows); i++ {
		marks.rows[i].Row += at
	}
	for i := firstLane; i < len(marks.lanes); i++ {
		marks.lanes[i].Row += at
	}
}

// splitQueued parts the leaves whose Run waits to start from the rest, which
// keep their order.
func splitQueued(nodes []*Node) (rest, queued []*Node) {
	for _, n := range nodes {
		if n.Run != nil && n.Run.Status == runs.StatusQueued && len(n.Children) == 0 && !n.Join {
			queued = append(queued, n)
		} else {
			rest = append(rest, n)
		}
	}
	return rest, queued
}

// queuedFold draws Runs that wait to start as one line naming the one that
// starts next, the way the rail folds its Queued stage. It opens in place, and
// is a stop of the cursor like a Worktrees lane. at is its row in the rows the
// caller returns.
func (p painter) queuedFold(queued []*Node, lead, rest, key string, at, width int, marks *marker) []string {
	if len(queued) == 0 {
		return nil
	}
	key = "queued\x00" + key
	open := p.open[key]
	mark := p.glyphs.GroupClosedGlyph
	if open {
		mark = p.glyphs.GroupOpenGlyph
	}
	next := queued[0]
	for _, n := range queued {
		if created(*n.Run).Before(created(*next.Run)) {
			next = n
		}
	}
	title := next.Run.RunTitle()
	if title == "" {
		title = next.Run.TicketRef
	}
	line := lead + p.fg(p.palette.Bright).Render(mark+" "+fmt.Sprintf("%d queued", len(queued))) + p.label(p.sep()+"next "+number(next.Ref)+" "+title)
	marks.lanes = append(marks.lanes, LaneLine{Row: at, Key: key})
	rows := []string{fit(line, width)}
	if !open {
		return rows
	}
	for _, n := range queued {
		first, firstLane, start := len(marks.rows), len(marks.lanes), len(rows)
		rows = append(rows, p.node(n, rest+"   ", rest+"   ", "", 0, false, width, marks)...)
		shift(marks, first, firstLane, at+start)
	}
	return rows
}

// pad cuts s to width cells with an ellipsis and fills what is left with spaces.
func pad(s string, width int) string {
	s = ansi.Truncate(s, width, "…")
	return s + strings.Repeat(" ", max(width-ansi.StringWidth(s), 0))
}

// track is the stage track: stage+1 of five pips filled.
func (p painter) track(stage int) string {
	on, off := "▰", "▱"
	if p.basic {
		on, off = "#", "-"
	}
	color := p.palette.Working
	if stage >= 4 {
		color = p.palette.Finished
	}
	return p.fg(color).Render(strings.Repeat(on, stage+1)) + p.label(strings.Repeat(off, stageCells-stage-1))
}

// detail is the row's detail column: how far a running Run has got, or what a
// Ticket waits on or has become. A blocker the tree draws above is not named;
// the Ticket says its status instead.
func (p painter) detail(n *Node, parent string, usual time.Duration) string {
	if n.Run != nil && n.Run.Status == runs.StatusRunning {
		text := span(n.Elapsed)
		if usual > 0 && n.Elapsed > usual {
			text += " over usual " + span(usual)
		}
		text = p.fg(p.palette.Working).Render(text)
		if a := n.Run.Activity; a != nil && len(a.Steps) > 0 {
			step := 0
			if a.Step != nil {
				step = *a.Step
			}
			text = p.fg(p.palette.Working).Render(p.steps(step, len(a.Steps))) + " " + text
		}
		return text
	}
	if n.Run != nil && n.Run.Status == runs.StatusFailed && n.Run.Failure != nil && !n.Run.Recovering() {
		return p.fg(p.status(n.Run.Status)).Render(n.Run.Failure.Kind + p.recoveries(n.Run))
	}
	if n.Join || parent == "" {
		var others []string
		for _, b := range n.Blockers {
			if b != parent {
				others = append(others, number(b))
			}
		}
		if len(others) > 0 {
			return p.fg(p.palette.Waiting).Render("held by " + strings.Join(others, ", "))
		}
	}
	if n.Run == nil {
		return p.label("no Run yet")
	}
	return p.fg(p.status(n.Run.Status)).Render(n.Run.Status)
}

// lines are the lines under a row: the last line of a running Run's log when
// the row is the selected one, or the
// question of a needs-human Run.
func (p painter) lines(n *Node, selected bool) []string {
	if n.Run == nil {
		return nil
	}
	switch n.Run.Status {
	case runs.StatusFailed:
		return p.failureLines(n)
	case runs.StatusRunning:
		if selected && n.Run.LogTail != "" {
			return []string{p.label(n.Run.LogTail)}
		}
	case runs.StatusNeedsHuman:
		if question, _, _ := strings.Cut(strings.TrimSpace(n.Run.Question()), "\n"); question != "" {
			return []string{p.fg(p.palette.Waiting).Render(question)}
		}
	}
	return nil
}

// steps is the step track of a running Run: one pip per declared step, filled
// up to the current one.
func (p painter) steps(step, steps int) string {
	return presentation.StepTrack(step, steps, p.basic)
}

// recoveries is " 2/2" once a failed Run says how many recoveries it had.
func (p painter) recoveries(run *runs.Record) string {
	if run.Failure.Recovery == nil {
		return ""
	}
	return fmt.Sprintf(" %d/%d", run.Failure.Recovery.Attempt, run.Failure.Recovery.Of)
}

// failureLines say what each Run of a failed Ticket said, oldest first: a
// Failure Kind and the recoveries spent, then one line per Run with a summary.
func (p painter) failureLines(n *Node) []string {
	var lines []string
	if f := n.Run.Failure; f != nil {
		head := f.Kind
		if f.Recovery != nil {
			head += fmt.Sprintf(" · %d of %d recoveries", f.Recovery.Attempt, f.Recovery.Of)
			if f.Recovery.Spent {
				head += " spent"
			}
		}
		lines = append(lines, p.fg(p.palette.Errored).Render(head))
	}
	for i := len(n.Runs) - 1; i >= 0; i-- {
		run := n.Runs[i]
		if run.Result == nil {
			continue
		}
		if summary, _, _ := strings.Cut(strings.TrimSpace(run.Result.Summary), "\n"); summary != "" {
			lines = append(lines, p.label(run.Status+": "+summary))
		}
	}
	return lines
}
