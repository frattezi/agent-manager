package ui

import (
	"slices"

	"github.com/YoanWai/agent-manager/internal/keybind"
	uioverview "github.com/YoanWai/agent-manager/internal/ui/overview"
	"github.com/YoanWai/agent-manager/internal/ui/presentation"
	uitheme "github.com/YoanWai/agent-manager/internal/ui/theme"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

// overviewStop is a place the Overview's cursor can stand, at its row in the
// unscrolled content: a topic's line or a work row.
type overviewStop struct {
	Row   int
	Key   string
	Topic string
	// Work is true for a work row, which carries the Ticket's facts.
	Work  bool
	RunID string
	// Number and Stage are the Ticket as the row writes it.
	Number, Stage string
	// Lane is a Worktrees lane's line. A worktree row has a Path, and carries
	// its repository, branch, Ticket and the Run that names it.
	Lane               bool
	Repo, Path, Branch string
	Ref                string
}

// isRow is true where the row keys step: a work row or a worktree row.
func (s overviewStop) isRow() bool { return s.Work || s.Path != "" }

// overviewCursor is the Overview's own cursor, a region of the base screen.
// It lives in memory only: a restart opens on the rail.
type overviewCursor struct {
	inside bool
	key    string
	// reveal scrolls the cursor into view on the next paint.
	reveal bool
	stops  []overviewStop
}

// overviewInside is true while the keyboard is in the Overview. Leaving the
// Runs header hands it back to the rail.
func (m *Model) overviewInside() bool {
	return m.workspace.overview.cursor.inside && m.runsHeaderSelected()
}

// overviewSelectedKey is the Key of the work row under the cursor, empty when
// the keyboard is not in the Overview.
func (m *Model) overviewSelectedKey() string {
	if !m.overviewInside() {
		return ""
	}
	return m.workspace.overview.cursor.key
}

// overviewStops are the drawing's topic lines and work rows, top down.
func overviewStops(drawing uioverview.Drawing, offset int) []overviewStop {
	var stops []overviewStop
	for _, topic := range drawing.Topics {
		stops = append(stops, overviewStop{Row: topic.Row + offset, Key: topic.Key, Topic: topic.Key})
	}
	for _, row := range drawing.Rows {
		stops = append(stops, overviewStop{Row: row.Row + offset, Key: row.Key, Topic: row.Topic, Work: true, RunID: row.RunID, Number: row.Number, Stage: row.Stage})
	}
	for _, lane := range drawing.Lanes {
		stops = append(stops, overviewStop{Row: lane.Row + offset, Key: lane.Key, Topic: lane.Key, Lane: true})
	}
	for _, row := range drawing.Worktrees {
		stops = append(stops, overviewStop{Row: row.Row + offset, Key: row.Key, Topic: row.Lane, RunID: row.RunID, Ref: row.Ref, Repo: row.Repo, Path: row.Path, Branch: row.Branch})
	}
	slices.SortStableFunc(stops, func(a, b overviewStop) int { return a.Row - b.Row })
	return stops
}

// cursorStop is the stop under the cursor; the first one when the cursor's
// own has left the drawing.
func (m *Model) cursorStop() (overviewStop, int, bool) {
	cursor := &m.workspace.overview.cursor
	if len(cursor.stops) == 0 {
		return overviewStop{}, -1, false
	}
	if i := slices.IndexFunc(cursor.stops, func(s overviewStop) bool { return s.Key == cursor.key }); i >= 0 {
		return cursor.stops[i], i, true
	}
	return cursor.stops[0], 0, true
}

func (m *Model) moveCursorTo(stop overviewStop) {
	cursor := &m.workspace.overview.cursor
	cursor.key, cursor.reveal = stop.Key, true
}

// cursorRun is the Run the cursor's row names.
func (m *Model) cursorRun() (string, bool) {
	if !m.overviewInside() {
		return "", false
	}
	stop, _, ok := m.cursorStop()
	return stop.RunID, ok && stop.Work && stop.RunID != ""
}

// stepCursorRow moves to the next work row in direction dir, skipping topic
// lines; it stays put at either end.
func (m *Model) stepCursorRow(dir int) {
	stop, at, ok := m.cursorStop()
	if !ok {
		return
	}
	stops := m.workspace.overview.cursor.stops
	for i := at + dir; i >= 0 && i < len(stops); i += dir {
		if stops[i].isRow() {
			m.moveCursorTo(stops[i])
			return
		}
	}
	if !stop.isRow() {
		m.moveCursorTo(stop)
	}
}

// stepCursorTopic moves to the topic line before or after the cursor. From a
// work row, [ first goes to the line of the row's own topic.
func (m *Model) stepCursorTopic(dir int) {
	stop, at, ok := m.cursorStop()
	if !ok {
		return
	}
	stops := m.workspace.overview.cursor.stops
	for i := at + dir; i >= 0 && i < len(stops); i += dir {
		if !stops[i].isRow() && (dir > 0 || stops[i].Key != stop.Key) {
			m.moveCursorTo(stops[i])
			return
		}
	}
}

// foldCursorTopic folds the topic under the cursor, leaving the cursor on its
// line.
func (m *Model) foldCursorTopic() tea.Cmd {
	stop, _, ok := m.cursorStop()
	if !ok {
		return nil
	}
	m.workspace.overview.cursor.key = stop.Topic
	if stop.Lane || stop.Path != "" {
		m.toggleWorktreeLane(stop.Topic)
		return nil
	}
	return m.foldTopics(!m.workspace.overview.folded[stop.Topic], stop.Topic)
}

// overviewCursorKey runs a key against the Overview's cursor: ↵ on the Runs
// header moves the keyboard in, and with the cursor inside the keys step,
// fold and act on the row. A key it does not own falls through to the rail.
func (m *Model) overviewCursorKey(msg tea.KeyMsg) (tea.Cmd, bool) {
	cursor := &m.workspace.overview.cursor
	action, _ := m.services.listKeys.ActionFor(keybind.Normalize(msg.String()))
	if !m.overviewInside() {
		if action != keybind.Open || !m.runsHeaderSelected() || len(cursor.stops) == 0 {
			return nil, false
		}
		stop, _, _ := m.cursorStop()
		cursor.inside = true
		m.moveCursorTo(stop)
		return nil, true
	}
	switch msg.String() {
	case "esc":
		cursor.inside = false
		return nil, true
	case "[":
		m.stepCursorTopic(-1)
		return nil, true
	case "]":
		m.stepCursorTopic(1)
		return nil, true
	}
	stop, _, ok := m.cursorStop()
	if !ok {
		return nil, false
	}
	if stop.Path != "" {
		if cmd, ok := m.worktreeRowKey(stop, action); ok {
			return cmd, true
		}
	}
	run, onRun := m.selectedRun()
	switch action {
	case keybind.Up:
		m.stepCursorRow(-1)
	case keybind.Down:
		m.stepCursorRow(1)
	case keybind.Prompt:
		if onRun && run.CanAnswer() {
			m.openAnswer(run)
			return nil, true
		}
		return m.foldCursorTopic(), true
	case keybind.Open, keybind.Attach:
		if !stop.isRow() {
			return m.foldCursorTopic(), true
		}
		if onRun {
			return m.openRunLog(run), true
		}
	case keybind.Restart:
		m.requestRerun()
	case keybind.MarkIdle:
		m.toggleSolved()
	case keybind.Review:
		if onRun {
			return m.openRunDiff(run), true
		}
	default:
		return nil, false
	}
	return nil, true
}

// overviewCursorClick puts the cursor on the topic line or work row painted at
// row, which also moves the keyboard in. A topic line folds as well.
func (m *Model) overviewCursorClick(row int) (tea.Cmd, bool) {
	cursor := &m.workspace.overview.cursor
	state := &m.workspace.overview
	for _, stop := range cursor.stops {
		if stop.Row-state.scroll != row {
			continue
		}
		cursor.inside, cursor.key = true, stop.Key
		if stop.Lane {
			m.toggleWorktreeLane(stop.Key)
			return nil, true
		}
		if !stop.isRow() {
			return m.foldTopics(!state.folded[stop.Key], stop.Key), true
		}
		return nil, true
	}
	return nil, false
}

// overviewLegend is the footer's scope for the cursor: the Ticket under it,
// its stage, and the keys that act on it. It is read off the same state the
// keys are.
func (m *Model) overviewLegend() (legendSection, bool) {
	if !m.overviewInside() {
		return legendSection{}, false
	}
	stop, _, ok := m.cursorStop()
	if !ok {
		return legendSection{}, false
	}
	if stop.Lane || stop.Path != "" {
		return m.worktreeLegend(stop), true
	}
	var pairs [][2]string
	title := "Topic"
	fold := "fold"
	if m.workspace.overview.folded[stop.Key] {
		fold = "unfold"
	}
	if !stop.Work {
		pairs = append(pairs, [2]string{m.listGlyph(keybind.Open, keybind.Prompt), fold})
	} else {
		title = stop.Number + " " + stop.Stage
		if ticket, ok := m.selectedTicket(); ok {
			run := ticket.Latest()
			pairs = append(pairs, [2]string{m.listGlyph(keybind.Open, keybind.Attach), "open log"})
			if run.CanAnswer() {
				pairs = append([][2]string{{m.listGlyph(keybind.Prompt), m.answerAction(run)}}, pairs...)
			}
			if run.WorktreePath != "" {
				pairs = append(pairs, [2]string{m.listGlyph(keybind.Review), "worktree"})
			}
			if run.CanRerun() {
				pairs = append(pairs, [2]string{m.listGlyph(keybind.Restart), "re-run"})
			}
			pairs = append(pairs, [2]string{m.listGlyph(keybind.MarkIdle), solvedAction(ticket)})
		}
		if !m.overviewRowAnswers() {
			pairs = append(pairs, [2]string{m.listGlyph(keybind.Prompt), "fold topic"})
		}
	}
	// Leaving stays ahead of the rest: a tier that is cut drops its tail.
	var primary [2]string
	if len(pairs) > 0 {
		primary, pairs = pairs[0], pairs[1:]
	}
	rest := append([][2]string{{"esc", "back"}}, pairs...)
	rest = append(rest, [2]string{"[", "prev topic"}, [2]string{"]", "next topic"}, [2]string{m.listGlyph(keybind.Up, keybind.Down), "row"})
	return legendSection{Title: title, Primary: primary, Pairs: rest}, true
}

// overviewRowAnswers is true when space on the cursor's row answers its Run
// rather than folding the topic.
func (m *Model) overviewRowAnswers() bool {
	run, ok := m.selectedRun()
	return ok && run.CanAnswer()
}

// paintCursorRow fills the cursor's row with the selection surface and puts
// the selection mark in the row's two-cell gutter, so the cursor survives a
// capture without colour and no column moves.
func (m *Model) paintCursorRow(line string, width int) string {
	mark := presentation.GlyphsFor(m.prefs.glyphMode.Effective()).SelectionGlyph
	line = uitheme.KeyStyle().Render(mark) + " " + ansi.Cut(line, 2, ansi.StringWidth(line))
	return uitheme.Paint(line, max(width, ansi.StringWidth(line)), uitheme.SelectedHex())
}
