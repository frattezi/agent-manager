package ui

import (
	"cmp"
	"time"

	uioverview "github.com/YoanWai/agent-manager/internal/ui/overview"
	"github.com/YoanWai/agent-manager/internal/ui/presentation"
	"github.com/YoanWai/agent-manager/internal/ui/runs"
	uitheme "github.com/YoanWai/agent-manager/internal/ui/theme"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

// overviewMotionInterval caps the Overview's motion at four repaints a
// second, so a terminal reached over SSH is not asked to repaint continuously.
const overviewMotionInterval = 250 * time.Millisecond

// sweepFrames is how many ticks the surface colour takes to cross a row.
const sweepFrames = 4

type overviewMotionTickMsg struct{}

// overviewMotion is what the Runs Overview has in motion: the turning glyph's
// frame, the rows mid-sweep, and the topics mid-fold.
type overviewMotion struct {
	frame int
	// sweeps maps a work row's key to the frames its sweep has taken.
	sweeps map[string]int
	easing map[string]bool
	// states is each Ticket's latest Run status at the last load, so only a
	// row that changed starts a sweep.
	states  map[string]string
	ticking bool
}

func (m *Model) mirrorMotion(motion presentation.Motion) {
	m.prefs.motion = motion
	state := &m.workspace.overview
	if !motion.Sweeps() {
		state.motion.sweeps = nil
	}
	if !motion.Turns() {
		state.motion.easing = nil
	}
	state.cache.valid = false
}

func runStateKey(run runs.Record) string {
	return cmp.Or(run.Project(), uioverview.NoProject) + "\x00" + run.TicketRef
}

// noteRunStates starts a sweep on every Ticket whose latest Run changed status
// since the last load. The first load sweeps nothing.
func (m *Model) noteRunStates() {
	state := &m.workspace.overview.motion
	next := map[string]string{}
	for _, ticket := range m.runTickets() {
		run := ticket.Latest()
		next[runStateKey(run)] = run.Status
	}
	if m.prefs.motion.Sweeps() && state.states != nil {
		for key, status := range next {
			if before, seen := state.states[key]; seen && before != status {
				if state.sweeps == nil {
					state.sweeps = map[string]int{}
				}
				state.sweeps[key] = 0
			}
		}
	}
	state.states = next
}

func (m *Model) anyRunRunning() bool {
	for _, run := range m.workspace.runs.list {
		if run.Status == runs.StatusRunning {
			return true
		}
	}
	return false
}

// overviewMoving is true while something would change on the next tick; never
// with motion off.
func (m *Model) overviewMoving() bool {
	state := m.workspace.overview.motion
	switch {
	case m.prefs.motion == presentation.MotionOff:
		return false
	case len(state.sweeps) > 0 || len(state.easing) > 0:
		return true
	}
	return m.prefs.motion.Turns() && m.anyRunRunning()
}

// overviewMotionCmd schedules the next tick, once, only while something moves.
func (m *Model) overviewMotionCmd() tea.Cmd {
	state := &m.workspace.overview.motion
	if state.ticking || !m.overviewMoving() {
		return nil
	}
	state.ticking = true
	return tea.Tick(overviewMotionInterval, func(time.Time) tea.Msg { return overviewMotionTickMsg{} })
}

// overviewMotionTick advances the frame, a sweep and a fold by one step.
func (m *Model) overviewMotionTick() tea.Cmd {
	state := &m.workspace.overview
	state.motion.ticking = false
	state.motion.frame++
	for key, step := range state.motion.sweeps {
		if step+1 >= sweepFrames {
			delete(state.motion.sweeps, key)
		} else {
			state.motion.sweeps[key] = step + 1
		}
	}
	state.motion.easing = nil
	state.cache.valid = false
	return m.overviewMotionCmd()
}

// overviewTurnFrame is the glyph's frame, constant while nothing turns so the
// drawing is not recomputed for nothing.
func (m *Model) overviewTurnFrame() int {
	if m.prefs.motion.Turns() && m.anyRunRunning() {
		return m.workspace.overview.motion.frame
	}
	return 0
}

// sweepRows paints the band of surface colour a changed row is crossed by.
func (m *Model) sweepRows(lines []contentLine, rows []uioverview.WorkRow, offset, width int) {
	sweeps := m.workspace.overview.motion.sweeps
	if !m.prefs.motion.Sweeps() || len(sweeps) == 0 {
		return
	}
	for _, row := range rows {
		step, sweeping := sweeps[row.Key]
		at := row.Row + offset
		if !sweeping || at >= len(lines) {
			continue
		}
		line := lines[at].Text
		total := max(ansi.StringWidth(line), width)
		from, to := total*step/sweepFrames, total*(step+1)/sweepFrames
		lines[at].Text = ansi.Cut(line, 0, from) + uitheme.Paint(ansi.Cut(line, from, to), to-from, uitheme.SelectedHex()) + ansi.TruncateLeft(line, to, "")
	}
}
