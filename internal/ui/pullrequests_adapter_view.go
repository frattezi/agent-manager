package ui

import (
	"strconv"
	"strings"
	"time"

	"github.com/YoanWai/agent-manager/internal/keybind"
	"github.com/YoanWai/agent-manager/internal/ui/presentation"
	"github.com/YoanWai/agent-manager/internal/ui/pullrequests"
	uirail "github.com/YoanWai/agent-manager/internal/ui/rail"
	uitheme "github.com/YoanWai/agent-manager/internal/ui/theme"
	"github.com/charmbracelet/x/ansi"
)

func isPullRequestRow(kind uirail.RowKind) bool {
	return kind == uirail.PullRequestsRow || kind == uirail.PRProjectRow || kind == uirail.PullRequestRow || kind == uirail.PRChildRow
}

func (m *Model) pullRequestsLegend() (legendSection, bool) {
	selection, ok := m.rail.Selected()
	if !ok || !isPullRequestRow(selection.Kind) {
		return legendSection{}, false
	}
	title := "Pull Requests"
	switch selection.Kind {
	case uirail.PRProjectRow:
		title = "Project"
	case uirail.PullRequestRow:
		title = "Pull Request"
	case uirail.PRChildRow:
		title = "On a Pull Request"
	}
	var pairs [][2]string
	switch selection.Kind {
	case uirail.PullRequestsRow, uirail.PRProjectRow:
		action, mark := "fold", m.glyphs().GroupOpenGlyph
		if m.rail.SelectionCollapsed(selection) {
			action, mark = "unfold", m.glyphs().GroupClosedGlyph
		}
		pairs = append(pairs, [2]string{m.listGlyph(keybind.Open), action})
		if !m.prefs.mouseDisabled {
			pairs = append(pairs, [2]string{"click " + mark, action})
		}
	case uirail.PullRequestRow:
		pairs = append(pairs, [2]string{m.listGlyph(keybind.Prompt), "open an agent"}, [2]string{m.listGlyph(keybind.Editor), "open in browser"}, [2]string{m.listGlyph(keybind.CopyReply), "copy URL"})
	case uirail.PRChildRow:
		pairs = append(pairs, [2]string{m.listGlyph(keybind.Open, keybind.Attach), "go to it"})
		if !m.prefs.mouseDisabled {
			pairs = append(pairs, [2]string{"double click", "go to it"})
		}
	}
	if selection.Kind != uirail.PRChildRow {
		hiddenAction := "hidden"
		if m.rail.ShowHidden() {
			hiddenAction = "back to followed"
		}
		if selection.Kind == uirail.PullRequestRow {
			if m.rail.ShowHidden() {
				pairs = append(pairs, [2]string{m.listGlyph(keybind.Restore), "show"})
			} else {
				pairs = append(pairs, [2]string{m.listGlyph(keybind.Archive), "hide"})
			}
		}
		pairs = append(pairs, [2]string{m.listGlyph(keybind.Archived), hiddenAction})
	}
	return legendSection{Title: title, Pairs: pairs}, true
}

// pullRequestContentLines fills the content column for the Pull Requests
// section: the section's marks, a Project's table, or one pull request.
func (m *Model) pullRequestContentLines(width int) ([]contentLine, bool) {
	selection, ok := m.rail.Selected()
	if !ok || !isPullRequestRow(selection.Kind) {
		return nil, false
	}
	gutter := "  "
	inner := max(width-len(gutter)*2, 10)
	now := m.workspace.prs.now
	if now.IsZero() {
		now = time.Now()
	}
	var lines []contentLine
	wrap := func(text string) {
		for _, line := range uitheme.SplitLines(ansi.Wrap(text, inner, "")) {
			lines = append(lines, contentLine{Text: gutter + line})
		}
	}
	add := func(label, value string) {
		if value != "" {
			wrap(uitheme.LabelStyle().Render(label) + " " + uitheme.ValueStyle().Render(value))
		}
	}
	advanced := m.prefs.glyphMode.Effective() == presentation.GlyphModeAdvanced
	switch selection.Kind {
	case uirail.PullRequestsRow:
		wrap(uitheme.LabelStyle().Render("Your open pull requests and the reviews waiting on you, by Project, from Fractory's snapshots"))
		lines = append(lines, contentLine{})
		for _, mark := range pullrequests.Marks {
			add(mark.Glyph(advanced)+" "+mark.Label(), mark.Meaning())
		}
		return lines, true
	case uirail.PRProjectRow:
		return m.projectTableLines(selection.Project, inner, advanced, now), true
	}
	snapshot, pr, ok := m.pullRequestSelection()
	if !ok {
		return lines, true
	}
	mark := pullrequests.MarkOf(pr)
	add("Project", snapshot.Repo)
	add("Pull request", "#"+strconv.Itoa(pr.Number)+" "+pr.Title)
	add("State", mark.Glyph(advanced)+" "+mark.Label())
	add("Author", pr.AuthorLogin)
	add("Head", pr.HeadBranch)
	add("Base", pr.BaseBranch)
	add("URL", pr.URL)
	lines = append(lines, contentLine{})
	if len(pr.FailingChecks) > 0 {
		add("Failing checks", strings.Join(pr.FailingChecks, ", "))
	} else {
		add("Checks", pr.Checks)
	}
	add("Review", orNone(pr.ReviewDecision))
	add("Threads", strconv.Itoa(pr.UnresolvedThreads)+" unresolved, "+strconv.Itoa(pr.OutdatedThreads)+" outdated")
	merge := pr.Mergeable
	if pr.Draft {
		merge += ", draft"
	}
	add("Merge", merge)
	if pr.PendingDraftReview {
		add("Your review", "draft pending")
	}
	if kids := m.pullRequestChildren(snapshot, pr); len(kids) > 0 {
		lines = append(lines, contentLine{}, contentLine{Text: gutter + uitheme.LabelStyle().Render("On its branch")})
		for _, kid := range kids {
			add(kid[0], kid[1])
		}
	}
	lines = append(lines, contentLine{})
	age := "snapshot " + pullrequests.Age(snapshot, now) + " old"
	if pullrequests.Stale(snapshot, now) {
		lines = append(lines, contentLine{Text: gutter + uitheme.WarnStyle().Render(age+": stale")})
	} else {
		add("Read", age)
	}
	return lines, true
}

func orNone(value string) string {
	if value == "" {
		return "none"
	}
	return value
}

// pullRequestChildren are the Sessions and Runs on the pull request's head
// branch as (kind, name) pairs.
func (m *Model) pullRequestChildren(snapshot pullrequests.Snapshot, pr pullrequests.PullRequest) [][2]string {
	for _, project := range m.railPullRequests() {
		if project.Name != snapshot.Repo {
			continue
		}
		for _, row := range project.PullRequests {
			if row.URL != pr.URL {
				continue
			}
			var kids [][2]string
			for _, child := range row.Children {
				kind := "Session"
				if child.Run {
					kind = "Run"
				}
				kids = append(kids, [2]string{kind, child.Name + " (" + child.Status + ")"})
			}
			return kids
		}
	}
	return nil
}

// projectTableLines is a Project's pull requests as a table, or what the
// Project's snapshot lacks.
func (m *Model) projectTableLines(name string, inner int, advanced bool, now time.Time) []contentLine {
	gutter := "  "
	wrap := func(text string) []contentLine {
		var lines []contentLine
		for _, line := range uitheme.SplitLines(ansi.Wrap(text, inner, "")) {
			lines = append(lines, contentLine{Text: gutter + line})
		}
		return lines
	}
	var snapshot *pullrequests.Snapshot
	for i := range m.workspace.prs.snapshots {
		if m.workspace.prs.snapshots[i].Repo == name {
			snapshot = &m.workspace.prs.snapshots[i]
		}
	}
	if snapshot == nil {
		return wrap(uitheme.LabelStyle().Render(name + ": its pull requests are unknown. Fractory has not written a snapshot for this Project yet"))
	}
	lines := wrap(uitheme.LabelStyle().Render(name) + " " + uitheme.ValueStyle().Render("read "+pullrequests.Age(*snapshot, now)+" ago"))
	if pullrequests.Stale(*snapshot, now) {
		lines = append(lines, wrap(uitheme.WarnStyle().Render("Stale: older than three of Fractory's ticks"))...)
	}
	lines = append(lines, contentLine{})
	if len(snapshot.PullRequests) == 0 {
		return append(lines, wrap(uitheme.LabelStyle().Render("No Followed Pull Requests"))...)
	}
	for _, project := range m.railPullRequests() {
		if project.Name != name {
			continue
		}
		numberWidth := 0
		for _, row := range project.PullRequests {
			numberWidth = max(numberWidth, len(strconv.Itoa(row.Number))+1)
		}
		for _, row := range project.PullRequests {
			head := ""
			for _, pr := range snapshot.PullRequests {
				if pr.URL == row.URL {
					head = pr.HeadBranch
				}
			}
			number := "#" + strconv.Itoa(row.Number)
			text := row.Mark.Glyph(advanced) + " " + number + strings.Repeat(" ", numberWidth-len(number)) + " " + row.Title
			if row.Author != "" {
				text += "  " + row.Author
			}
			text += "  " + head
			lines = append(lines, contentLine{Text: gutter + ansi.Truncate(uitheme.ValueStyle().Render(text), inner, "…")})
		}
	}
	return lines
}
