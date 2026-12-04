package rail

import (
	"strconv"
	"strings"

	"github.com/YoanWai/agent-manager/internal/ui/presentation"
	"github.com/YoanWai/agent-manager/internal/ui/pullrequests"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

// PRProject is one Project's fold in the Pull Requests section, with the
// words its row shows already worked out by the root.
type PRProject struct {
	// Name is the Project, owner/name, or the checkout's directory name for a
	// Project whose snapshot was never written.
	Name string
	// Unknown is true when no snapshot was ever written: its pull requests
	// are not none, they are not known.
	Unknown bool
	// Stale is true when the snapshot is older than three ticks; Age says how
	// old it is.
	Stale bool
	Age   string
	// PullRequests are its Followed Pull Requests, most urgent first.
	PullRequests []PullRequest
	// HiddenNote says how many pull requests are hidden by author and whose,
	// e.g. "3 hidden by dependabot"; empty when none.
	HiddenNote string
}

// PullRequest is one Followed Pull Request, with the Sessions and Runs whose
// branch is its head branch.
type PullRequest struct {
	URL    string
	Number int
	Title  string
	// Author is the login of an author who is not the owner, empty otherwise.
	Author string
	Mark   pullrequests.Mark
	// Age is how long ago the forge last changed it; empty when the snapshot
	// does not say.
	Age string
	// Stale dims the row: its Project's snapshot is old.
	Stale bool
	// Hidden is the owner's choice, kept on this machine; the hidden view
	// lists these and the followed view lists the rest.
	Hidden bool
	// AuthorHidden is true when Hidden follows from hiding its author, which
	// only showing the author undoes.
	AuthorHidden bool
	Children     []PRChild
}

// PRChild is a Session or a Run on a pull request's branch. It is also listed
// in its own section.
type PRChild struct {
	// Run is true for a Run, false for a Session; ID is its id.
	Run    bool
	ID     string
	Name   string
	Status string
}

// Key is the child's key in a Selection: "r:id" for a Run, "s:id" for a Session.
func (c PRChild) Key() string { return c.key() }

func (c PRChild) key() string {
	if c.Run {
		return "r:" + c.ID
	}
	return "s:" + c.ID
}

// PullRequestsFold is the section's fold, saved the way RunsFold is; a
// Project's fold is the same path with its name after a colon.
var PullRequestsFold = HostFold{Path: "pull-requests"}

func projectFold(name string) HostFold { return HostFold{Path: "pull-requests:" + name} }

func isPullRequestFold(fold HostFold) bool {
	return fold.Host == "" && (fold.Path == PullRequestsFold.Path || strings.HasPrefix(fold.Path, PullRequestsFold.Path+":"))
}

func (r treeRow) isPullRequests() bool {
	return r.kind == PullRequestsRow || r.kind == PRProjectRow || r.kind == PullRequestRow || r.kind == PRChildRow
}

// listedProjects are the Projects with the pull requests the search and the
// filter let through. A pruned view drops the Projects left with none.
func (m Model) listedProjects() []PRProject {
	query := strings.ToLower(strings.TrimSpace(m.search))
	var listed []PRProject
	for _, project := range m.snapshot.PullRequests {
		kept := make([]PullRequest, 0, len(project.PullRequests))
		for _, pr := range project.PullRequests {
			if pr.Hidden != m.showHidden {
				continue
			}
			if m.filter == statusFilterAttention && !m.needsYou(Selection{Kind: PullRequestRow, PullRequest: pr.URL}.key()) {
				continue
			}
			if query != "" && !strings.Contains(strings.ToLower(project.Name+" #"+strconv.Itoa(pr.Number)+" "+pr.Title+" "+pr.Author+" "+pr.Mark.Label()), query) {
				continue
			}
			kept = append(kept, pr)
		}
		if m.pruned() && len(kept) == 0 {
			continue
		}
		project.PullRequests = kept
		listed = append(listed, project)
	}
	return listed
}

// pullRequestRows is the section: a header, a fold per Project and, under an
// unfolded one, its pull requests with the Sessions and Runs on their
// branches. It is empty while nothing is read, so a manager with no snapshot
// shows no section.
func (m Model) pullRequestRows() []treeRow {
	if m.showArchived || len(m.snapshot.PullRequests) == 0 {
		return nil
	}
	listed := m.listedProjects()
	if len(listed) == 0 {
		return nil
	}
	rows := []treeRow{{kind: PullRequestsRow}}
	if m.honorFolds() && m.hostFolds[PullRequestsFold] {
		return rows
	}
	for _, project := range listed {
		rows = append(rows, treeRow{kind: PRProjectRow, depth: 1, project: project})
		if m.honorFolds() && m.hostFolds[projectFold(project.Name)] {
			continue
		}
		for _, pr := range project.PullRequests {
			rows = append(rows, treeRow{kind: PullRequestRow, depth: 2, project: project, pr: pr})
			for _, child := range pr.Children {
				rows = append(rows, treeRow{kind: PRChildRow, depth: 3, project: project, pr: pr, child: child})
			}
		}
	}
	return rows
}

// pullRequestCount is how many pull requests the section lists.
func (m Model) pullRequestCount() int {
	count := 0
	for _, project := range m.listedProjects() {
		count += len(project.PullRequests)
	}
	return count
}

// markCounts counts a Project's listed pull requests per mark, most urgent
// mark first, skipping the marks nothing carries.
func markCounts(project PRProject) []markCount {
	var counts []markCount
	for _, mark := range pullrequests.Marks {
		n := 0
		for _, pr := range project.PullRequests {
			if pr.Mark == mark {
				n++
			}
		}
		if n > 0 {
			counts = append(counts, markCount{mark, n})
		}
	}
	return counts
}

type markCount struct {
	mark  pullrequests.Mark
	count int
}

// pullRequestMenuItems hides a followed pull request, shows a hidden one, and
// steps between the two views.
func (m Model) pullRequestMenuItems(pr PullRequest) []menuItem {
	items := pullRequestMenuItems()
	if m.showHidden {
		if pr.AuthorHidden {
			items = append(items, menuItem{label: "Show all by " + pr.Author, action: ToggleAuthor})
		} else {
			items = append(items, menuItem{label: "Show", action: Restore})
		}
		return append(items, menuItem{label: "Back to followed", action: ToggleHidden})
	}
	items = append(items, menuItem{label: "Hide", action: Archive})
	if pr.Author != "" {
		items = append(items, menuItem{label: "Hide all by " + pr.Author, action: ToggleAuthor})
	}
	return append(items, menuItem{label: "Hidden pull requests", action: ToggleHidden})
}

// ShowHidden reports whether the Pull Requests section lists hidden pull
// requests.
func (m Model) ShowHidden() bool { return m.showHidden }

func (m *Model) toggleHidden() Decision {
	previous, previousOK := m.Selected()
	m.showHidden = !m.showHidden
	m.rebuildRows()
	current, currentOK := m.Selected()
	decision := filterSelectionDecision(previous, previousOK, current, currentOK)
	decision.Refresh = true
	return decision
}

func pullRequestsHeaderMenuItems(folded bool) []menuItem {
	return []menuItem{foldItem(folded)}
}

// pullRequestMenuItems reuse the editor and copy-reply actions: on a pull
// request row they open and copy its URL, so no key is taken from the list.
func pullRequestMenuItems() []menuItem {
	return []menuItem{{label: "Open an agent", action: Prompt}, {label: "Open in browser", action: OpenEditor}, {label: "Copy URL", action: CopyReply}}
}

func foldItem(folded bool) menuItem {
	if folded {
		return menuItem{label: "Unfold", action: ToggleFold}
	}
	return menuItem{label: "Fold", action: ToggleFold}
}

func (r renderer) markGlyph(mark pullrequests.Mark, dim bool) string {
	style := lipgloss.NewStyle().Foreground(r.palette.statusColor(mark.State()))
	if dim {
		style = r.palette.muted
	}
	return style.Render(mark.Glyph(r.ctx.GlyphMode.Effective() == presentation.GlyphModeAdvanced))
}

func (r renderer) renderPullRequestsHeader(selected bool, width int, pad, background string) renderedTreeRow {
	style := r.palette.subtle.Bold(true)
	if selected {
		style = lipgloss.NewStyle().Foreground(lipgloss.Color(r.ctx.Theme.Bright)).Bold(true)
	}
	marker := r.glyphs().GroupOpenGlyph
	if r.model.rowFolded(treeRow{kind: PullRequestsRow}) {
		marker = r.glyphs().GroupClosedGlyph
	}
	count := "(" + strconv.Itoa(r.model.pullRequestCount()) + ")"
	head := pad + r.palette.subtle.Render(marker) + " " + style.Render("Pull Requests") + " " + r.palette.subtle.Render(count)
	return renderedTreeRow{text: paint(head, width, background), handleX: -1, foldX: ansi.StringWidth(pad)}
}

// renderPRProject is the fold mark and the Project on the left; on the right
// what the owner must know before opening it: unknown, how old a stale
// snapshot is, or while folded the count per mark.
func (r renderer) renderPRProject(row treeRow, selected bool, width int, pad, guides, background string) renderedTreeRow {
	project := row.project
	marker := r.glyphs().GroupOpenGlyph
	if r.model.rowFolded(row) {
		marker = r.glyphs().GroupClosedGlyph
	}
	nameStyle := r.palette.value
	if project.Stale || project.Unknown {
		nameStyle = r.palette.muted
	}
	if selected {
		nameStyle = lipgloss.NewStyle().Foreground(lipgloss.Color(r.ctx.Theme.Bright)).Bold(true)
	}
	var right string
	switch {
	case project.Unknown:
		right = r.palette.muted.Render("unknown")
	case project.Stale:
		right = r.palette.muted.Render("stale " + project.Age)
	case project.HiddenNote != "" && !r.model.showHidden:
		right = r.palette.muted.Render(project.HiddenNote)
	}
	if r.model.rowFolded(row) && !project.Unknown {
		var parts []string
		for _, entry := range markCounts(project) {
			parts = append(parts, r.markGlyph(entry.mark, project.Stale)+r.palette.subtle.Render(strconv.Itoa(entry.count)))
		}
		if len(parts) == 0 {
			parts = append(parts, r.palette.subtle.Render("none"))
		}
		counts := strings.Join(parts, " ")
		if right != "" {
			counts += " " + right
		}
		right = counts
	}
	lead := pad + guides + r.palette.subtle.Render(marker) + " "
	room := width - railGutter - ansi.StringWidth(lead) - ansi.StringWidth(right) - 2
	name := ansi.Truncate(presentation.EscapeControlsInline(project.Name), max(room, 0), "…")
	head := lead + r.palette.highlight(name, r.model.search, nameStyle)
	return renderedTreeRow{text: paint(rowColumns(head, right, width-railGutter), width, background), handleX: -1, foldX: ansi.StringWidth(pad + guides)}
}

func (r renderer) renderPullRequest(row treeRow, selected bool, width int, pad, guides, background string) renderedTreeRow {
	pr := row.pr
	nameStyle := r.palette.value
	if pr.Stale {
		nameStyle = r.palette.muted
	}
	if selected {
		nameStyle = lipgloss.NewStyle().Foreground(lipgloss.Color(r.ctx.Theme.Bright)).Bold(true)
	}
	number := "#" + strconv.Itoa(pr.Number)
	lead := pad + guides + r.markGlyph(pr.Mark, pr.Stale) + " " + r.palette.subtle.Render(number) + " "
	text := presentation.EscapeControlsInline(pr.Title)
	age := ""
	if pr.Age != "" {
		age = r.palette.muted.Render(pr.Age)
	}
	author := age
	if pr.Author != "" {
		author = strings.TrimSpace(r.palette.subtle.Render(presentation.EscapeControlsInline(pr.Author)) + " " + age)
	}
	// The title gets the width first: the author goes before the title is cut, then the age.
	room := func(meta string) int {
		gap := 0
		if meta != "" {
			gap = 2
		}
		return width - railGutter - ansi.StringWidth(lead) - ansi.StringWidth(meta) - gap
	}
	meta := ""
	for _, candidate := range []string{author, age} {
		if ansi.StringWidth(text) <= room(candidate) {
			meta = candidate
			break
		}
	}
	title := ansi.Truncate(text, max(room(meta), 0), "…")
	head := lead + r.palette.highlight(title, r.model.search, nameStyle)
	return renderedTreeRow{text: paint(rowColumns(head, meta, width-railGutter), width, background), handleX: -1}
}

func (r renderer) renderPRChild(row treeRow, selected bool, width int, pad, guides, background string) renderedTreeRow {
	child := row.child
	state, kind := child.Status, "session"
	if child.Run {
		state, kind = sessionStatusOf(child.Status), "run"
	}
	glyph := lipgloss.NewStyle().Foreground(r.palette.statusColor(state)).Render(r.glyphs().StatusGlyph(state))
	nameStyle := r.palette.value
	if row.pr.Stale {
		nameStyle = r.palette.muted
	}
	if selected {
		nameStyle = lipgloss.NewStyle().Foreground(lipgloss.Color(r.ctx.Theme.Bright)).Bold(true)
	}
	lead := pad + guides + glyph + " "
	room := width - railGutter - ansi.StringWidth(lead) - ansi.StringWidth(kind) - 2
	name := ansi.Truncate(presentation.EscapeControlsInline(child.Name), max(room, 0), "…")
	return renderedTreeRow{text: paint(rowColumns(lead+nameStyle.Render(name), r.palette.subtle.Render(kind), width-railGutter), width, background), handleX: -1}
}
