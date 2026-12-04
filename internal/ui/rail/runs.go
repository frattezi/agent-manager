package rail

import (
	"strconv"
	"strings"
	"time"

	"github.com/YoanWai/agent-manager/internal/ui/presentation"
	"github.com/YoanWai/agent-manager/internal/ui/runs"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

// Run is the copied part of a Fractory Run the rail lists. Runs are read-only:
// the rail never changes one.
type Run struct {
	ID     string
	Ticket string
	// Status is the Run's own: queued, running, done, failed or needs-human.
	Status string
	Branch string
	// Project, Title and Number are what the row shows in place of the Ticket
	// Ref; Number reads "PR 293" or "#270".
	Project, Title, Number string
	// Mode is work or personal; empty when the Run does not say.
	Mode string
	// Reruns is how many Re-runs the Run's Ticket has needed; the row is the
	// Ticket's latest Run.
	Reruns int
	// RerunPending is true while a Re-run request waits for Fractory's tick.
	RerunPending bool
	// CanRerun is true when the Run failed or needs a human, so R asks for a
	// Re-run.
	CanRerun bool
	// Solved is true while the owner has marked the Ticket solved, so . on
	// the row unmarks it.
	Solved bool
	// CanAnswer is true when the Run stopped with a question, so the prompt
	// key opens the answer field.
	CanAnswer bool
	// Answered is true while an answer waits for Fractory's tick.
	Answered bool
	// Stage is the heading the Run's Ticket is listed under.
	Stage runs.Stage
	// Activity is what a running Run is doing; Step and Steps place it in the
	// flow's declared steps, and Steps is empty when the flow declares none.
	Activity string
	Step     int
	Steps    []string
	// Failure is the Failure Kind of a failed Run, empty when it names none.
	Failure string
	// Recovering is "recovering 1 of 2" while the factory recovers the Ticket.
	Recovering string
	// Since is when the Run last changed, and Created when it was queued.
	Since, Created time.Time
}

func (r treeRow) isRun() bool { return r.kind == RunRow || r.kind == RunsRow || r.kind == RunStageRow }

// runRows is the Runs section: a header, then one row per listed Run, or the
// header alone while the section is folded. It is empty when there is
// nothing to list, so a manager with no registry shows no section.
func (m Model) runRows() []treeRow {
	if m.showArchived {
		return nil
	}
	rows := m.listedRunRows()
	// The header stays while finished Tickets are hidden, so H can bring
	// them back.
	if len(rows) == 0 && m.snapshot.RunsFinished == 0 {
		return nil
	}
	header := []treeRow{{kind: RunsRow}}
	if m.honorFolds() && m.hostFolds[RunsFold] {
		return header
	}
	for _, stage := range runs.Stages {
		listed := m.stageRuns(stage)
		if len(listed) == 0 {
			continue
		}
		header = append(header, treeRow{kind: RunStageRow, depth: 1, stage: stage})
		if m.honorFolds() && m.runStageFolded(stage) {
			continue
		}
		for _, run := range listed {
			header = append(header, treeRow{kind: RunRow, depth: 2, run: run})
		}
	}
	return header
}

// stageRuns is the listed Runs under one stage heading, in list order.
func (m Model) stageRuns(stage runs.Stage) []Run {
	var listed []Run
	for _, row := range m.listedRunRows() {
		if row.run.Stage == stage {
			listed = append(listed, row.run)
		}
	}
	return listed
}

// multipleProjects is true when the section holds Runs of more than one
// Project, which is when a row names its own.
func (m Model) multipleProjects() bool {
	for _, run := range m.snapshot.Runs {
		if run.Project != m.snapshot.Runs[0].Project {
			return true
		}
	}
	return false
}

// listedRunRows is one row per Run the search and the filter let through,
// whether or not the section is folded.
func (m Model) listedRunRows() []treeRow {
	query := strings.ToLower(strings.TrimSpace(m.search))
	var rows []treeRow
	for _, run := range m.snapshot.Runs {
		if m.filter == statusFilterAttention && !m.needsYou(Selection{Kind: RunRow, Run: run.ID}.key()) {
			continue
		}
		if query != "" && !strings.Contains(strings.ToLower(run.Ticket+" "+run.Branch+" "+run.Project+" "+run.Title+" "+run.Status), query) {
			continue
		}
		rows = append(rows, treeRow{kind: RunRow, depth: 1, run: run})
	}
	return rows
}

func (m Model) hasRunsSection() bool {
	return m.rowIndex(Selection{Kind: RunsRow}.key()) >= 0
}

// FinishedRunsAction is what H does to the Runs section, show finished or
// hide finished, empty when no Ticket is finished.
func (m Model) FinishedRunsAction() string {
	switch {
	case m.snapshot.RunsFinished == 0:
		return ""
	case m.snapshot.RunsShowFinished:
		return "hide finished"
	}
	return "show finished"
}

// runsHeaderMenuItems is the header's row menu: fold or unfold, and the
// finished toggle beside it.
func (m Model) runsHeaderMenuItems() []menuItem {
	fold := menuItem{label: "Fold", action: ToggleFold}
	if m.hostFolds[RunsFold] {
		fold.label = "Unfold"
	}
	return append([]menuItem{fold}, m.finishedRunsMenuItems()...)
}

func (m Model) finishedRunsMenuItems() []menuItem {
	switch m.FinishedRunsAction() {
	case "":
		return nil
	case "hide finished":
		return []menuItem{{label: "Hide finished", action: ToggleFinishedRuns}}
	}
	return []menuItem{{label: "Show finished", action: ToggleFinishedRuns}}
}

// runsCount is the header's count: the Runs listed, and the finished
// Tickets when there are any.
func (m Model) runsCount() string {
	count := strconv.Itoa(len(m.listedRunRows()))
	if m.snapshot.RunsFinished > 0 {
		count += ", " + strconv.Itoa(m.snapshot.RunsFinished) + " finished"
	}
	return "(" + count + ")"
}

// sessionStatusOf maps a Run's status onto the session status that paints the
// same way, so a Run reads like an agent: working, waiting, finished, errored.
func sessionStatusOf(run string) string {
	switch run {
	case "running":
		return "working"
	case "needs-human":
		return "waiting"
	case "done":
		return "finished"
	case "failed":
		return "errored"
	}
	return "idle"
}

func (r renderer) renderRunsHeader(selected bool, width int, pad, background string) renderedTreeRow {
	style := r.palette.subtle.Bold(true)
	if selected {
		style = lipgloss.NewStyle().Foreground(lipgloss.Color(r.ctx.Theme.Bright)).Bold(true)
	}
	marker := r.glyphs().GroupOpenGlyph
	if r.model.rowFolded(treeRow{kind: RunsRow}) {
		marker = r.glyphs().GroupClosedGlyph
	}
	head := pad + r.palette.subtle.Render(marker) + " " + style.Render("Runs") + " " + r.palette.subtle.Render(r.model.runsCount()+" fractory")
	return renderedTreeRow{text: paint(head, width, background), handleX: -1, foldX: ansi.StringWidth(pad)}
}

// renderRunStage is a stage heading: its fold mark, its name and how many
// Tickets it holds. Folded, Queued names the Projects waiting and the Ticket
// that starts next.
func (r renderer) renderRunStage(row treeRow, selected bool, width int, pad, guides, background string) renderedTreeRow {
	marker := r.glyphs().GroupOpenGlyph
	folded := r.model.rowFolded(row)
	if folded {
		marker = r.glyphs().GroupClosedGlyph
	}
	style := r.palette.subtle.Bold(true)
	if selected {
		style = lipgloss.NewStyle().Foreground(lipgloss.Color(r.ctx.Theme.Bright)).Bold(true)
	}
	listed := r.model.stageRuns(row.stage)
	head := pad + guides + r.palette.subtle.Render(marker) + " " + style.Render(row.stage.Label()) + " " + r.palette.subtle.Render("("+strconv.Itoa(len(listed))+")")
	if folded && row.stage == runs.StageQueued {
		if summary := queuedSummary(listed); summary != "" {
			room := width - railGutter - ansi.StringWidth(head) - 2
			head += "  " + r.palette.muted.Render(ansi.Truncate(presentation.EscapeControlsInline(summary), max(room, 0), "…"))
		}
	}
	return renderedTreeRow{text: paint(head, width, background), handleX: -1, foldX: ansi.StringWidth(pad + guides)}
}

// queuedSummary names the Projects with Runs waiting, with how many each, and
// the Ticket that starts next: the one queued longest.
func queuedSummary(queued []Run) string {
	var names []string
	counts := map[string]int{}
	for _, run := range queued {
		if run.Project == "" {
			continue
		}
		if counts[run.Project] == 0 {
			names = append(names, run.Project)
		}
		counts[run.Project]++
	}
	var parts []string
	for _, name := range names {
		parts = append(parts, name+" "+strconv.Itoa(counts[name]))
	}
	summary := strings.Join(parts, ", ")
	next := queued[0]
	for _, run := range queued {
		if !run.Created.IsZero() && run.Created.Before(next.Created) {
			next = run
		}
	}
	if next.name() != "" {
		summary += " · next " + next.name()
	}
	return strings.TrimPrefix(summary, " · ")
}

func (r renderer) renderRun(row treeRow, selected bool, width int, pad, guides, background string) renderedTreeRow {
	state := sessionStatusOf(row.run.Status)
	if row.run.Recovering != "" {
		state = "recovering"
	}
	glyph := lipgloss.NewStyle().Foreground(r.palette.statusColor(state)).Render(r.glyphs().StatusGlyph(state))
	nameStyle := r.palette.value
	if selected {
		nameStyle = lipgloss.NewStyle().Foreground(lipgloss.Color(r.ctx.Theme.Bright)).Bold(true)
	}
	if marker := r.rerunMarker(row.run); marker != "" {
		glyph += " " + r.palette.subtle.Render(marker)
	}
	lead := pad + guides + glyph + " "
	age := ""
	if row.run.Stage == runs.StageNeedsYou || row.run.Stage == runs.StageFailed {
		age = runs.Ago(row.run.Since, time.Now())
	}
	budget := width - railGutter - ansi.StringWidth(lead) - 2
	title := presentation.EscapeControlsInline(row.run.name())
	project := ""
	if r.model.multipleProjects() {
		project = presentation.EscapeControlsInline(row.run.Project)
	}
	keep := min(ansi.StringWidth(title), titleFloor)
	// The fact is the one thing a row says that its heading does not, so the
	// Title shrinks for it, never the other way round: the first form that
	// leaves the Title its floor wins, else the shortest.
	fact := runFact{}
	forms := r.runFactForms(row.run, age, r.narrow())
	for _, form := range forms {
		fact = form
		if budget-form.width() >= min(keep, factTitleFloor) {
			break
		}
	}
	room := func() int { return budget - fact.width() }
	if project != "" && room()-ansi.StringWidth(project)-1 < keep {
		project = ""
	}
	if project != "" {
		room := room() - ansi.StringWidth(project) - 1
		if row.run.Number != "" && room < keep+numberWidth(row.run.Number) {
			row.run.Number = ""
		}
	} else if row.run.Number != "" && room() < keep+numberWidth(row.run.Number) {
		row.run.Number = ""
	}
	number := row.run.Number
	available := room() - numberWidth(number)
	name := ""
	if project != "" {
		available -= ansi.StringWidth(project) + 1
		name = r.palette.highlight(project, r.model.search, r.palette.subtle) + " "
	}
	name += r.palette.highlight(ansi.Truncate(title, max(available, 0), "…"), r.model.search, nameStyle)
	right := lipgloss.NewStyle().Foreground(r.palette.statusColor(state)).Render(fact.main)
	if fact.age != "" {
		if fact.main != "" {
			right += " "
		}
		right += r.palette.subtle.Render(fact.age)
	}
	if number != "" {
		right = r.palette.subtle.Render(number) + " " + right
	}
	return renderedTreeRow{text: paint(rowColumns(lead+name, right, width-railGutter), width, background), handleX: -1}
}

// runFact is what a row says on its right besides the number: main in the
// state's colour, then how long ago it changed.
type runFact struct{ main, age string }

// width is the columns the fact takes with the space before it.
func (f runFact) width() int {
	w := ansi.StringWidth(f.main) + ansi.StringWidth(f.age)
	if f.main != "" && f.age != "" {
		w++
	}
	if w == 0 {
		return 0
	}
	return w + 1
}

// titleFloor is the columns a Title keeps before the row gives up its fact's
// longer form, then the Project, then the number.
const titleFloor = 12

// factTitleFloor is the Title columns a row keeps before it picks the shorter
// form of its fact; the Project and the number need the full titleFloor.
const factTitleFloor = 8

// narrow is true when the terminal is under presentation.NarrowBelow columns.
// An unmeasured terminal is not narrow.
func (r renderer) narrow() bool { return presentation.Narrow(r.ctx.TerminalWidth) }

// name is what a human reads for the Run: its Title, else its Ticket Ref.
func (r Run) name() string {
	if r.Title != "" {
		return r.Title
	}
	return r.Ticket
}

// numberWidth is the columns a number takes on the right, with its space.
func numberWidth(number string) int {
	if number == "" {
		return 0
	}
	return ansi.StringWidth(number) + 1
}

func runMenuItems(run Run) []menuItem {
	items := []menuItem{{label: "Open log", action: OpenRunLog}}
	if run.CanAnswer {
		answer := menuItem{label: "Answer", action: Prompt}
		if run.Answered {
			answer.label = "Edit answer"
		}
		items = append(items, answer)
	}
	if run.CanRerun {
		items = append(items, menuItem{label: "Re-run", action: Restart})
	}
	solved := menuItem{label: "Mark solved", action: MarkIdle}
	if run.Solved {
		solved.label = "Unmark solved"
	}
	return append(items, solved, menuItem{label: "Project metrics", action: MoveToGroup})
}

// rerunMarker is the Re-run count after the status dot: ↻N in Advanced glyph
// mode, RN in Compatible, with … for N while a request waits for the tick.
func (r renderer) rerunMarker(run Run) string {
	count := ""
	switch {
	case run.RerunPending:
		count = "…"
	case run.Reruns > 0:
		count = strconv.Itoa(run.Reruns)
	default:
		return ""
	}
	if r.ctx.GlyphMode.Effective() == presentation.GlyphModeAdvanced {
		return "↻" + count
	}
	return "R" + count
}

// modeBadge is the one-letter Mode marker: W for work, P for personal.
func modeBadge(mode string) string {
	switch mode {
	case "work":
		return "W"
	case "personal":
		return "P"
	}
	return ""
}

// runFactForms are the ways a row can say its one fact, longest first; the
// last is the shortest and is never dropped. The heading names the state, so
// the fact is what the heading does not: the Activity with its step track of a
// running Run, "recovering 1 of 2" (a fraction when short) of a recovering
// one, the Failure Kind with its age of a failed one, the age of one that
// needs the owner. A narrow terminal gets only the short forms, and there the
// Failure Kind replaces the age.
func (r renderer) runFactForms(run Run, age string, narrow bool) []runFact {
	var full, short []runFact
	switch {
	case run.Recovering != "":
		full = []runFact{{main: run.Recovering}}
		short = []runFact{{main: recoveryFraction(run.Recovering)}}
	case run.Status == "running" && (run.Activity != "" || len(run.Steps) > 0):
		track := ""
		if len(run.Steps) > 0 {
			track = presentation.StepTrack(run.Step, len(run.Steps), r.ctx.GlyphMode.Effective() != presentation.GlyphModeAdvanced)
		}
		activity := func(cells int) string {
			return presentation.EscapeControlsInline(ansi.Truncate(run.Activity, cells, "…"))
		}
		for _, cells := range []int{activityCells, 12, shortActivityCells} {
			full = append(full, runFact{main: strings.TrimSpace(activity(cells) + " " + track)})
		}
		if track != "" {
			short = []runFact{{main: track}}
		} else {
			for _, cells := range []int{shortActivityCells, shortActivityCells - 3, 4} {
				short = append(short, runFact{main: activity(cells)})
			}
		}
	case run.Status == "failed" && run.Failure != "":
		kind := presentation.EscapeControlsInline(run.Failure)
		full = []runFact{{main: kind, age: age}}
		short = []runFact{{main: kind}}
	case age != "":
		full = []runFact{{age: age}}
		short = full
	default:
		return []runFact{{}}
	}
	if narrow {
		return short
	}
	return append(full, short...)
}

// recoveryFraction turns "recovering 1 of 2" into "1/2", the form that sits
// beside the recovery glyph, and "recovering 1" (no total known) into "rec 1",
// so a bare number never stands alone.
func recoveryFraction(recovering string) string {
	parts := strings.Fields(recovering)
	switch {
	case len(parts) == 4 && parts[0] == "recovering" && parts[2] == "of":
		return parts[1] + "/" + parts[3]
	case len(parts) == 2 && parts[0] == "recovering":
		return "rec " + parts[1]
	}
	return recovering
}

// shortActivityCells caps an Activity's name on a narrow terminal, where the
// step track is not there to carry it; it halves again when the Title needs
// the room.
const shortActivityCells = 8

// activityCells caps an Activity's name so it cannot push the Title out.
const activityCells = 20
