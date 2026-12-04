package ui

import (
	"cmp"
	"fmt"
	"github.com/YoanWai/agent-manager/internal/fractoryhome"
	"maps"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"time"

	"github.com/YoanWai/agent-manager/internal/deps"
	"github.com/YoanWai/agent-manager/internal/git"
	"github.com/YoanWai/agent-manager/internal/keybind"
	"github.com/YoanWai/agent-manager/internal/launch"
	"github.com/YoanWai/agent-manager/internal/sessioncmd"
	"github.com/YoanWai/agent-manager/internal/status"
	"github.com/YoanWai/agent-manager/internal/store"
	"github.com/YoanWai/agent-manager/internal/tmux"
	uioverview "github.com/YoanWai/agent-manager/internal/ui/overview"
	uirail "github.com/YoanWai/agent-manager/internal/ui/rail"
	uireview "github.com/YoanWai/agent-manager/internal/ui/review"
	uireviewsource "github.com/YoanWai/agent-manager/internal/ui/review/source"
	"github.com/YoanWai/agent-manager/internal/ui/runs"
	uilaunch "github.com/YoanWai/agent-manager/internal/ui/spawn/launch"
	uitheme "github.com/YoanWai/agent-manager/internal/ui/theme"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

const runsPollInterval = 2 * time.Second

// runsState is Fractory's Run registry as last read. Runs are read-only here:
// Fractory writes them, and the rail only lists them.
type runsState struct {
	dir  string
	list []runs.Record
	// requested holds the ids of Runs with a Re-run request file.
	requested map[string]bool
	// solved holds the ids of Runs whose Ticket the owner marked solved.
	solved map[string]bool
	// undo is the toast of the last solved mark.
	undo solvedUndo
	// answers maps the ids of Runs with an answer waiting for the next tick
	// to its text.
	answers map[string]string
	// host is Fractory's host.json, nil when absent or invalid.
	host *runs.HostState
	// showFinished lists the finished Tickets too; H toggles it.
	showFinished bool
}

type runsLoadedMsg struct {
	dir       string
	list      []runs.Record
	requested map[string]bool
	solved    map[string]bool
	answers   map[string]string
	host      *runs.HostState
}

type runsTickMsg struct{}

// runsLoadCmd reads the registry off the update path.
func runsLoadCmd() tea.Cmd {
	return func() tea.Msg {
		dir := fractoryhome.Sub("runs")
		if dir == "" {
			return runsLoadedMsg{}
		}
		// An unreadable registry lists nothing; the next poll tries again.
		list, err := runs.Load(dir)
		solved := runs.Solved(dir)
		if err == nil {
			solved = runs.PruneSolved(dir, list)
		}
		return runsLoadedMsg{dir: dir, list: list, requested: runs.Requested(dir), solved: solved, answers: runs.Answers(dir), host: runs.LoadHost(dir)}
	}
}

func (m *Model) routeRunsMsg(msg tea.Msg) (tea.Model, tea.Cmd, bool) {
	switch msg := msg.(type) {
	case runsLoadedMsg:
		next := runsState{dir: msg.dir, list: msg.list, requested: msg.requested, solved: msg.solved, answers: msg.answers, host: msg.host, showFinished: m.workspace.runs.showFinished, undo: m.workspace.runs.undo}
		if !reflect.DeepEqual(m.workspace.runs, next) {
			m.workspace.runs = next
			m.rebuildRows()
			m.noteRunStates()
		}
		alert := m.noteRunAlerts()
		return routed(m, tea.Batch(alert, tea.Tick(runsPollInterval, func(time.Time) tea.Msg { return runsTickMsg{} }), m.overviewMotionCmd()))
	case runsTickMsg:
		return routed(m, runsLoadCmd())
	case overviewMotionTickMsg:
		return routed(m, m.overviewMotionTick())
	case runsAnswerSavedMsg:
		m.answerSaved(msg)
		return routed(m, nil)
	}
	return nil, nil, false
}

// railRuns is one rail row per listed Ticket, and how many Tickets are
// finished. A Ticket whose question is answered is listed under no stage.
func (m *Model) railRuns() ([]uirail.Run, int) {
	var out []uirail.Run
	finished := 0
	for _, ticket := range m.runTickets() {
		run := ticket.Latest()
		done := runs.Done(m.workspace.tickets.snapshots, run)
		stage := m.ticketStage(ticket)
		if stage == runs.StageNone {
			continue
		}
		// H lists the Tickets that are over for good: cleaned up, solved or
		// done in the Ticket Snapshot.
		if stage == runs.StageFinished && (ticket.Finished() || done) {
			finished++
			if !m.workspace.runs.showFinished {
				continue
			}
		}
		row := uirail.Run{
			ID: run.ID, Ticket: run.TicketRef, Status: run.Status, Branch: run.Branch, Mode: run.EffectiveMode(),
			Project: run.Project(), Title: run.RunTitle(), Number: run.Number().String(),
			Reruns: ticket.Reruns, RerunPending: ticket.Pending, CanRerun: run.CanRerun(), Solved: ticket.Solved,
			CanAnswer: run.CanAnswer(), Answered: m.workspace.runs.answers[run.ID] != "",
			Stage: stage, Since: run.Since(), Created: run.CreatedAt, Recovering: ticket.RecoveryLabel(),
		}
		if a := run.Activity; a != nil && run.Status == runs.StatusRunning {
			row.Activity, row.Steps = a.Name, a.Steps
			if a.Step != nil {
				row.Step = *a.Step
			}
		}
		if run.Failure != nil {
			row.Failure = run.Failure.Kind
		}
		out = append(out, row)
	}
	return out, finished
}

// ticketStage is the Stage the header, the Overview and the metrics card all
// count a Ticket under.
func (m *Model) ticketStage(ticket runs.Ticket) runs.Stage {
	run := ticket.Latest()
	return ticket.Stage(m.workspace.runs.answers[run.ID] != "", runs.Done(m.workspace.tickets.snapshots, run))
}

// stageCounts is each Project's Tickets by Stage, by name.
func (m *Model) stageCounts() map[string]map[runs.Stage]int {
	out := map[string]map[runs.Stage]int{}
	for _, ticket := range m.runTickets() {
		name := cmp.Or(ticket.Latest().Project(), uioverview.NoProject)
		if out[name] == nil {
			out[name] = map[runs.Stage]int{}
		}
		out[name][m.ticketStage(ticket)]++
	}
	return out
}

// runTickets is the registry grouped by Ticket: one rail row each.
func (m *Model) runTickets() []runs.Ticket {
	return runs.Tickets(m.workspace.runs.list, m.workspace.runs.requested, m.workspace.runs.solved)
}

// selectedRunID is the Run the keys act on: the one the Overview's cursor
// names while it is inside, else the one the rail's cursor is on.
func (m *Model) selectedRunID() (string, bool) {
	if m.overviewInside() {
		return m.cursorRun()
	}
	selection, ok := m.rail.Selected()
	if !ok || selection.Kind != uirail.RunRow {
		return "", false
	}
	return selection.Run, true
}

// selectedTicket is the Ticket the cursor is on.
func (m *Model) selectedTicket() (runs.Ticket, bool) {
	id, ok := m.selectedRunID()
	if !ok {
		return runs.Ticket{}, false
	}
	for _, ticket := range m.runTickets() {
		if ticket.Latest().ID == id {
			return ticket, true
		}
	}
	return runs.Ticket{}, false
}

// requestRerun asks Fractory to re-run the selected Ticket's latest Run when it
// failed or needs a human. A request already on disk is left as it is.
func (m *Model) requestRerun() {
	ticket, ok := m.selectedTicket()
	if !ok {
		return
	}
	run := ticket.Latest()
	if !run.CanRerun() {
		m.reportErr("Only a failed or needs-human Run can be re-run")
		return
	}
	if m.workspace.runs.dir == "" {
		m.reportErr("no Run registry to write a Re-run request to")
		return
	}
	wrote, err := runs.RequestRerun(m.workspace.runs.dir, run.ID, time.Now())
	if err != nil {
		m.reportErr("could not request a Re-run: " + err.Error())
		return
	}
	m.clearErr()
	if wrote {
		if m.workspace.runs.requested == nil {
			m.workspace.runs.requested = map[string]bool{}
		}
		m.workspace.runs.requested[run.ID] = true
		m.rebuildRows()
	}
}

// toggleSolved marks the selected Ticket solved, or unmarks it when it is.
// The mark is named for the latest Run, so a newer Run lists it again.
func (m *Model) toggleSolved() {
	ticket, ok := m.selectedTicket()
	if !ok {
		return
	}
	m.toggleTicketSolved(ticket)
}

// solvedUndo is the toast a solved mark raised: the Ticket it changed and the
// text, which names it while it is on the status bar.
type solvedUndo struct{ ref, text string }

// undoShowing reports whether the toast of the last solved mark is still up.
func (m *Model) undoShowing() bool {
	return m.workspace.runs.undo.text != "" && m.errBar.text == m.workspace.runs.undo.text
}

// undoSolved flips the Ticket of the toast back while the toast shows.
func (m *Model) undoSolved() {
	for _, ticket := range m.runTickets() {
		if ticket.Ref == m.workspace.runs.undo.ref {
			m.toggleTicketSolved(ticket)
			return
		}
	}
	m.clearErr()
}

func (m *Model) toggleTicketSolved(ticket runs.Ticket) {
	if m.workspace.runs.dir == "" {
		m.reportErr("no Run registry to write a solved mark to")
		return
	}
	id := ticket.Latest().ID
	var err error
	if ticket.Solved {
		_, err = runs.UnmarkSolved(m.workspace.runs.dir, id)
	} else {
		_, err = runs.MarkSolved(m.workspace.runs.dir, id, time.Now())
	}
	if err != nil {
		m.reportErr("could not change the solved mark: " + err.Error())
		return
	}
	m.clearErr()
	solved := maps.Clone(m.workspace.runs.solved)
	if solved == nil {
		solved = map[string]bool{}
	}
	if ticket.Solved {
		delete(solved, id)
	} else {
		solved[id] = true
	}
	m.workspace.runs.solved = solved
	m.rebuildRows()
	key := m.listGlyph(keybind.MarkIdle)
	number := runs.Record{TicketRef: ticket.Ref}.Number().String()
	if number == "" {
		number = ticket.Ref
	}
	text := "Marked " + number + " solved, moved to Finished. " + key + " or click to undo"
	if ticket.Solved {
		text = "Unmarked " + number + " solved. " + key + " or click to mark again"
	}
	m.reportDone(text)
	m.workspace.runs.undo = solvedUndo{ref: ticket.Ref, text: text}
}

// selectedRun is the Run the cursor is on.
func (m *Model) selectedRun() (runs.Record, bool) {
	id, ok := m.selectedRunID()
	if !ok {
		return runs.Record{}, false
	}
	for _, run := range m.workspace.runs.list {
		if run.ID == id {
			return run, true
		}
	}
	return runs.Record{}, false
}

// runIntent runs a rail intent aimed at the Runs section and reports whether
// it took it. The log key opens a Run's log; the keys that change a session refuse,
// since a Run belongs to Fractory.
func (m *Model) runIntent(intent uirail.Intent) (tea.Cmd, bool) {
	if intent.Target.Kind != uirail.RunRow && intent.Target.Kind != uirail.RunsRow && intent.Target.Kind != uirail.RunStageRow {
		return nil, false
	}
	switch intent.Kind {
	case uirail.Prompt:
		if ticket, ok := m.selectedTicket(); ok && ticket.Latest().CanAnswer() {
			m.openAnswer(ticket.Latest())
			return nil, true
		}
		return nil, false
	case uirail.Quit, uirail.OpenSettings, uirail.Resize, uirail.OpenMessages, uirail.OpenHelp, uirail.NewSession, uirail.NewGroup, uirail.NewConnection:
		return nil, false
	case uirail.Focus, uirail.Attach, uirail.OpenRunLog:
		run, ok := m.selectedRun()
		if !ok {
			return nil, true
		}
		return m.openRunLog(run), true
	case uirail.MoveToGroup:
		m.openMetrics()
		return nil, true
	case uirail.Restart:
		m.requestRerun()
		return nil, true
	case uirail.MarkIdle:
		if m.undoShowing() {
			m.undoSolved()
			return nil, true
		}
		m.toggleSolved()
		return nil, true
	case uirail.ToggleFinishedRuns:
		m.workspace.runs.showFinished = !m.workspace.runs.showFinished
		m.rebuildRows()
		return nil, true
	case uirail.OpenReview:
		run, ok := m.selectedRun()
		if !ok {
			return nil, true
		}
		return m.openRunDiff(run), true
	default:
		m.reportErr("Runs are read-only: Fractory owns them")
	}
	return nil, true
}

var nonNameChars = regexp.MustCompile(`[^A-Za-z0-9._-]+`)

// runLogName names a Run's log tab from the Run, so the same Run always finds
// the same tab: log-<short ticket ref>-<first 4 of the run id>.
func runLogName(run runs.Record) string {
	ref := run.TicketRef
	if i := strings.LastIndexAny(ref, ":/"); i >= 0 {
		ref = ref[i+1:]
	}
	ref = strings.Trim(nonNameChars.ReplaceAllString(ref, "-"), "-")
	return "log-" + ref + "-" + run.ID[:min(4, len(run.ID))]
}

// openRunLog follows the Run's log in a shell tab.
func (m *Model) openRunLog(run runs.Record) tea.Cmd {
	return m.openLogTab(runLogName(run), run.LogPath)
}

// openLogTab follows a log in a shell tab named name. -F keeps trying when
// the log has yet to be created. A live tab already named so is focused
// instead of spawning another.
func (m *Model) openLogTab(name, logPath string) tea.Cmd {
	for _, sess := range m.workspace.sessions {
		if sess.Name != name || sess.Archived || sess.Status == status.Dead {
			continue
		}
		m.clearErr()
		if m.focusSession(sess.ID) {
			_, cmd := m.focusSelected()
			return cmd
		}
		return m.attachCmd(sess.ID)
	}
	toolName, _ := m.shellTool()
	width, height := m.paneTargetSize()
	m.clearErr()
	m.dispatchSpawn(uilaunch.Request{
		Kind:     uilaunch.Shell,
		ToolName: toolName,
		Name:     name,
		Dir:      filepath.Dir(logPath),
		Pane:     sessioncmd.PaneSize{Width: width, Height: height},
		Plan:     &launch.Plan{Command: "tail -n 200 -F " + tmux.ShellQuote(logPath)},
	})
	return m.nextEffectCmd()
}

func (m *Model) runLegend() (legendSection, bool) {
	if legend, ok := m.overviewLegend(); ok {
		return legend, true
	}
	selection, ok := m.rail.Selected()
	if !ok || (selection.Kind != uirail.RunRow && selection.Kind != uirail.RunsRow && selection.Kind != uirail.RunStageRow) {
		return legendSection{}, false
	}
	var finished [][2]string
	if action := m.rail.FinishedRunsAction(); action != "" {
		finished = [][2]string{{m.listGlyph(keybind.FinishedRuns), action}}
	}
	if selection.Kind == uirail.RunStageRow {
		fold, mark := "fold", m.glyphs().GroupOpenGlyph
		if m.rail.SelectionCollapsed(selection) {
			fold, mark = "unfold", m.glyphs().GroupClosedGlyph
		}
		pairs := [][2]string{{m.listGlyph(keybind.Open), fold}}
		if m.prefs.arrowStep {
			pairs = [][2]string{{m.listGlyph(keybind.StepIn, keybind.StepOut), fold}, {m.listGlyph(keybind.Open), fold}}
		}
		if !m.prefs.mouseDisabled {
			pairs = append(pairs, [2]string{"click " + mark, fold})
		}
		return legendSection{Title: selection.Stage.Label(), Pairs: append(pairs, finished...)}, true
	}
	if selection.Kind == uirail.RunsRow {
		fold, mark := "fold", m.glyphs().GroupOpenGlyph
		if m.rail.SelectionCollapsed(selection) {
			fold, mark = "unfold", m.glyphs().GroupClosedGlyph
		}
		// With work to stand on, ↵ moves into the Overview and the arrows fold.
		enter := len(m.workspace.overview.cursor.stops) > 0
		primary := [2]string{m.listGlyph(keybind.Open), fold + "s the Runs"}
		var pairs [][2]string
		switch {
		case enter && m.prefs.arrowStep:
			primary[1] = "opens the Overview"
			pairs = [][2]string{{m.listGlyph(keybind.StepIn, keybind.StepOut), fold}}
		case enter:
			primary[1] = "opens the Overview"
		}
		if !m.prefs.mouseDisabled {
			pairs = append(pairs, [2]string{"click " + mark, fold})
		}
		pairs = append(pairs,
			[2]string{m.listGlyph(keybind.OverviewWindow), "window " + m.workspace.overview.window.Next().Label()},
			[2]string{m.listGlyph(keybind.Move), "metrics"},
			[2]string{m.listGlyph(keybind.OverviewUp, keybind.OverviewDown), "scroll"})
		return legendSection{Title: "Runs", Primary: primary, Pairs: append(pairs, finished...)}, true
	}
	openLog := [2]string{m.listGlyph(keybind.RunLog), "open log"}
	primary := [2]string{openLog[0], "opens the log"}
	var pairs [][2]string
	ticket, hasTicket := m.selectedTicket()
	switch {
	case hasTicket && ticket.Latest().CanAnswer():
		primary = [2]string{m.listGlyph(keybind.Prompt), "answers the question"}
		if m.workspace.runs.answers[ticket.Latest().ID] != "" {
			primary[1] = "edits your answer"
		}
		pairs = append(pairs, openLog, [2]string{m.listGlyph(keybind.Restart), "re-run"})
	case hasTicket && ticket.Latest().CanRerun():
		primary = [2]string{m.listGlyph(keybind.Restart), "re-runs it"}
		pairs = append(pairs, openLog)
	}
	if hasTicket {
		pairs = append(pairs, [2]string{m.listGlyph(keybind.MarkIdle), solvedAction(ticket)})
	}
	pairs = append(pairs, [2]string{m.listGlyph(keybind.Move), "metrics"})
	return legendSection{Title: "Run", Primary: primary, Pairs: append(pairs, finished...)}, true
}

// solvedAction is what the mark-handled key does to the Ticket.
func solvedAction(ticket runs.Ticket) string {
	if ticket.Solved {
		return "unmark solved"
	}
	return "mark solved"
}

// runContentLines fills the content column for a Run: its facts and, when it
// waits on a human, the question.
func (m *Model) runContentLines(width int) ([]contentLine, bool) {
	gutter := "  "
	inner := max(width-len(gutter)*2, 10)
	var lines []contentLine
	if held := runs.HeldLine(m.workspace.runs.host, time.Now()); held != "" {
		for _, line := range uitheme.SplitLines(ansi.Wrap(held, inner, "")) {
			lines = append(lines, contentLine{Text: gutter + uitheme.WarnStyle().Render(line)})
		}
		lines = append(lines, contentLine{})
	}
	run, ok := m.selectedRun()
	if !ok {
		return nil, false
	}
	// A Run that needs the owner leads with its title and what to act on; its facts follow, dimmed.
	valueStyle := uitheme.ValueStyle()
	needsOwner := run.CanAnswer() || run.Status == runs.StatusFailed
	if needsOwner {
		for _, line := range uitheme.SplitLines(ansi.Wrap(run.RunTitle(), inner, "")) {
			if line != "" {
				lines = append(lines, contentLine{Text: gutter + uitheme.ValueStyle().Render(line)})
			}
		}
		lines = append(lines, m.runActionLines(run, gutter, inner)...)
		lines = append(lines, contentLine{})
		valueStyle = uitheme.MutedStyle()
	}
	home := userHome()
	ticket := run.TicketRef
	if project := run.Project(); project != "" && !strings.Contains(run.TicketRef, project) {
		ticket += " (" + project + ")"
	}
	identity := []runFact{{label: "Ticket", value: ticket}}
	if !needsOwner {
		identity = append(identity, runFact{label: "Title", value: run.RunTitle()})
	}
	identity = append(identity,
		runFact{label: "Branch", value: run.Branch},
		runFact{label: "PR", value: run.PRURL},
		runFact{label: "Worktree", value: run.WorktreePath, path: true},
		runFact{label: "Log", value: run.LogPath, path: true})
	lines = append(lines, factLines(identity, gutter, inner, valueStyle, home)...)
	orUnknown := func(value string) string {
		if value == "" {
			return runs.Unknown
		}
		return value
	}
	rules := run.Rules()
	lines = append(lines, contentLine{})
	lines = append(lines, factLines([]runFact{
		{label: "Mode", value: orUnknown(run.EffectiveMode())},
		{label: "Flow", value: orUnknown(run.EffectiveFlow())},
		{label: "Agents", value: orUnknown(strings.Join(run.Agents, ", "))},
	}, gutter, inner, valueStyle, home)...)
	lines = append(lines, contentLine{Text: gutter + uitheme.LabelStyle().Render("Workflow rules")})
	lines = append(lines, factLines([]runFact{
		{label: "Merge", value: rules.Merge},
		{label: "Ticket Gate", value: rules.TicketGate},
		{label: "Allowed agents", value: rules.Agents},
	}, gutter, inner, valueStyle, home)...)
	if ticket, ok := m.selectedTicket(); ok && len(ticket.Runs) > 1 {
		lines = append(lines, contentLine{}, contentLine{Text: gutter + uitheme.LabelStyle().Render("Runs of this Ticket, newest first")})
		for _, past := range ticket.Runs {
			lines = append(lines, factLines([]runFact{{label: cmp.Or(past.Trigger.Kind, "run") + " " + runClock(past), value: runResult(past) + " " + tildePath(past.LogPath, home)}}, gutter, inner, valueStyle, home)...)
		}
	}
	return lines, true
}

// runActionLines is the lead of a Run that needs the owner: the question and
// the way to answer it, or the Failure Kind, its summary, the recovery
// attempts and the keys that re-run or open the log.
func (m *Model) runActionLines(run runs.Record, gutter string, inner int) []contentLine {
	var lines []contentLine
	wrap := func(style lipgloss.Style, text string) {
		for _, line := range uitheme.SplitLines(ansi.Wrap(text, inner, "")) {
			lines = append(lines, contentLine{Text: gutter + style.Render(line)})
		}
	}
	if run.CanAnswer() {
		lines = append(lines, contentLine{Text: gutter + uitheme.WarnStyle().Render("Needs a human")})
		wrap(uitheme.ValueStyle(), run.Question())
		return append(lines, m.answerLines(run, gutter, inner)...)
	}
	heading := "Failed"
	if run.Failure != nil && run.Failure.Kind != "" {
		heading += ": " + run.Failure.Kind
	}
	lines = append(lines, contentLine{Text: gutter + uitheme.ErrStyle().Render(heading)})
	if run.Result != nil && run.Result.Summary != "" {
		wrap(uitheme.ValueStyle(), run.Result.Summary)
	}
	if recovery := run.Failure; recovery != nil && recovery.Recovery != nil {
		text := fmt.Sprintf("Recovery attempt %d of %d", recovery.Recovery.Attempt, recovery.Recovery.Of)
		if recovery.Recovery.Spent {
			text += ", spent"
		}
		wrap(uitheme.LabelStyle(), text)
	}
	var hints []string
	for _, hint := range []string{
		m.listKeyHint(keybind.Restart, "%s re-runs it"),
		m.listKeyHint(keybind.RunLog, "%s opens the log"),
	} {
		if hint != "" {
			hints = append(hints, hint)
		}
	}
	if len(hints) > 0 {
		lines = append(lines, contentLine{})
		wrap(uitheme.LabelStyle(), strings.Join(hints, "  "))
	}
	return lines
}

const runCommentsSavedNotice = "Comments saved; the factory will pick them up on the next tick"

// runByTarget is the Run a review target id names; a session id names none.
func (m *Model) runByTarget(targetID string) (runs.Record, bool) {
	id, ok := strings.CutPrefix(targetID, uireviewsource.RunTargetPrefix)
	if !ok {
		return runs.Record{}, false
	}
	for _, run := range m.workspace.runs.list {
		if run.ID == id {
			return run, true
		}
	}
	return runs.Record{}, false
}

// runDiffSession stands in for the session a Run's review is keyed under, so
// its drafts live under the Run's own id and no session row is touched.
func (m *Model) runDiffSession() (store.Session, bool) {
	run, ok := m.runByTarget(m.review.SessionID())
	if !ok {
		return store.Session{}, false
	}
	return store.Session{ID: uireviewsource.RunTargetPrefix + run.ID, Name: run.TicketRef, Cwd: run.WorktreePath}, true
}

func (m *Model) runsDirFor(targetID string) string {
	if _, ok := m.runByTarget(targetID); !ok {
		return ""
	}
	return m.workspace.runs.dir
}

// openRunDiff opens Review on the Run's worktree against its base branch.
func (m *Model) openRunDiff(run runs.Record) tea.Cmd {
	if m.services.gitDrv == nil {
		m.reportErr("git not found in PATH, " + deps.Hint("git"))
		return nil
	}
	if run.WorktreePath == "" {
		m.reportErr("this Run has no worktree to review")
		return nil
	}
	m.reviewNav.Set(uireviewsource.Return{Kind: uireviewsource.ReturnList})
	m.clearSurfaces()
	m.base = baseReview
	m.clearErr()
	target := uireview.Target{ID: uireviewsource.RunTargetPrefix + run.ID, Name: run.TicketRef, Cwd: run.WorktreePath}
	return m.reviewLoadCmd(m.review.Open(target, git.ScopeBranch, ""))
}

// runClock is when a history entry was created, in the local time zone.
func runClock(run runs.Record) string {
	at := run.CreatedAt
	if at.IsZero() {
		at = run.UpdatedAt
	}
	return at.Local().Format("2006-01-02 15:04")
}

// runResult is a history entry's status, with the outcome when it differs.
func runResult(run runs.Record) string {
	if run.Result != nil && run.Result.Outcome != "" && run.Result.Outcome != run.Status {
		return run.Status + " (" + run.Result.Outcome + ")"
	}
	return run.Status
}
