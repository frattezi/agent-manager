package ui

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/YoanWai/agent-manager/internal/clipboard"
	"github.com/YoanWai/agent-manager/internal/keybind"
	"github.com/YoanWai/agent-manager/internal/store"
	"github.com/YoanWai/agent-manager/internal/termseq"
	"github.com/YoanWai/agent-manager/internal/ui/pullrequests"
	prread "github.com/YoanWai/agent-manager/internal/ui/pullrequests/read"
	uirail "github.com/YoanWai/agent-manager/internal/ui/rail"
	uirailpersist "github.com/YoanWai/agent-manager/internal/ui/rail/persist"
	"github.com/YoanWai/agent-manager/internal/ui/runs"
	uiterminal "github.com/YoanWai/agent-manager/internal/ui/terminal"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

var prNow = time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)

// prSnapshot decodes a snapshot written with the field names of the zod
// schema in frattezi/fractory, src/contracts/pull-request-snapshot.ts.
func prSnapshot(t *testing.T, repo string, taken time.Time, prs ...string) pullrequests.Snapshot {
	t.Helper()
	doc := fmt.Sprintf(`{"version":1,"repo":%q,"takenAt":%q,"tickIntervalSeconds":60,"pullRequests":[%s]}`,
		repo, taken.Format(time.RFC3339), strings.Join(prs, ","))
	snapshot, err := pullrequests.Parse([]byte(doc))
	if err != nil {
		t.Fatal(err)
	}
	return snapshot
}

func prJSON(number int, title, head, extra string) string {
	return fmt.Sprintf(`{"url":"https://github.com/frattezi/agent-manager/pull/%d","number":%d,"title":%q,"ownerIsAuthor":true,
"reviewRequested":false,"headBranch":%q,"baseBranch":"main","draft":false,"mergeable":"mergeable","checks":"passing",
"failingChecks":[],"unresolvedThreads":0,"outdatedThreads":0,"pendingDraftReview":false%s}`, number, number, title, head, extra)
}

// loadPullRequests loads the snapshots with checkouts whose repository is
// frattezi/<folder>.
func loadPullRequests(t *testing.T, m *Model, repos []string, snapshots ...pullrequests.Snapshot) {
	t.Helper()
	checkouts := make([]prread.Checkout, len(repos))
	for i, path := range repos {
		checkouts[i] = prread.Checkout{Path: path, Repo: "frattezi/" + filepath.Base(path)}
	}
	loadPullRequestCheckouts(t, m, checkouts, snapshots...)
}

func loadPullRequestCheckouts(t *testing.T, m *Model, repos []prread.Checkout, snapshots ...pullrequests.Snapshot) {
	t.Helper()
	m.applyTestMsg(t, pullRequestsLoadedMsg{pullRequestsState{snapshots: snapshots, repos: repos, now: prNow}})
}

func prFixture(t *testing.T) pullrequests.Snapshot {
	return prSnapshot(t, "frattezi/agent-manager", prNow.Add(-time.Minute),
		prJSON(11, "Quiet draft", "quiet", `,"draft":true`),
		prJSON(12, "Red build", "red", `,"checks":"failing","failingChecks":["lint","unit"]`),
		prJSON(13, "Someone's change", "theirs", `,"ownerIsAuthor":false,"authorLogin":"octo","reviewRequested":true`),
		prJSON(14, "Conflicted", "clash", `,"mergeable":"conflicting"`))
}

func prRows(m *Model) []uirail.Row {
	var out []uirail.Row
	for _, row := range m.rail.Rows() {
		switch row.Kind {
		case uirail.PullRequestsRow, uirail.PRProjectRow, uirail.PullRequestRow, uirail.PRChildRow:
			out = append(out, row)
		}
	}
	return out
}

func prNames(m *Model) []string {
	var names []string
	for _, row := range prRows(m) {
		names = append(names, row.Name)
	}
	return names
}

func TestPullRequestsSectionIsHiddenWithoutASnapshot(t *testing.T) {
	t.Parallel()
	m := buildModel(t)
	loadPullRequests(t, m, nil)
	loadPullRequests(t, m, []string{"/work/agent-manager"})
	if rows := prRows(m); len(rows) != 0 {
		t.Fatalf("no snapshot listed %+v", rows)
	}
}

func TestPullRequestsSectionListsProjectsRowsAndChildrenBetweenRunsAndAutomations(t *testing.T) {
	t.Parallel()
	m := buildModel(t)
	loadRuns(t, m, []runs.Record{{Version: 1, ID: "r1", TicketRef: "gh:1", Status: runs.StatusRunning, Branch: "red", RepoPath: "/work/agent-manager", Title: "Fix the build", UpdatedAt: time.Now()}})
	m.workspace.sessions = append(m.workspace.sessions, store.Session{ID: "s1", Name: "red-fixer", Tool: "claude", Status: "working", WorktreeRepo: "/work/agent-manager", WorktreeBranch: "red"})
	loadPullRequests(t, m, []string{"/work/agent-manager", "/work/other"}, prFixture(t))

	want := []string{"pull requests", "frattezi/agent-manager", "Red build", "red-fixer", "Fix the build", "Conflicted", "Someone's change", "Quiet draft", "frattezi/other"}
	if got := prNames(m); !slices.Equal(got, want) {
		t.Fatalf("rows = %v; want %v", got, want)
	}
	var kinds []uirail.RowKind
	for _, row := range m.rail.Rows() {
		kinds = append(kinds, row.Kind)
	}
	runsAt := slices.Index(kinds, uirail.RunsRow)
	prsAt := slices.Index(kinds, uirail.PullRequestsRow)
	if runsAt < 0 || prsAt < 0 || prsAt < runsAt || slices.Contains(kinds[runsAt:prsAt], uirail.AutomationsRow) {
		t.Fatalf("section is not right after the Runs: %v", kinds)
	}
	view := ansi.Strip(preparedView(m))
	for _, text := range []string{"Pull Requests (4)", "#12 Red build", "unknown"} {
		if !strings.Contains(view, text) {
			t.Fatalf("view lacks %q:\n%s", text, view)
		}
	}
	if strings.Contains(view, "octo") {
		t.Fatalf("a narrow rail kept the author before the title:\n%s", view)
	}
	m.Update(tea.WindowSizeMsg{Width: 250, Height: 45})
	if wide := ansi.Strip(preparedView(m)); !strings.Contains(wide, "octo") {
		t.Fatalf("a terminal of 150 columns lacks the author:\n%s", wide)
	}
	// The Run is still in its own section.
	if !m.rail.Focus(uirail.Selection{Kind: uirail.RunRow, Run: "r1"}) {
		t.Fatal("the Run left its own section")
	}
}

func TestPullRequestsStaleSnapshotIsLabelledWithItsAge(t *testing.T) {
	t.Parallel()
	m := buildModel(t)
	loadPullRequests(t, m, nil, prSnapshot(t, "frattezi/agent-manager", prNow.Add(-2*time.Hour), prJSON(5, "Old reading", "old", "")))
	view := ansi.Strip(preparedView(m))
	if !strings.Contains(view, "stale 2h") {
		t.Fatalf("a stale Project lacks its age:\n%s", view)
	}
	for _, row := range m.railSnapshot().PullRequests {
		if !row.Stale || !row.PullRequests[0].Stale {
			t.Fatalf("stale snapshot not marked on %+v", row)
		}
	}
}

func TestPullRequestsFoldByKeyAndMouseAndCountMarksWhenFolded(t *testing.T) {
	t.Parallel()
	m := buildModel(t)
	loadPullRequests(t, m, nil, prFixture(t))
	project := uirail.Selection{Kind: uirail.PRProjectRow, Project: "frattezi/agent-manager"}
	if !m.rail.Focus(project) {
		t.Fatal("no Project row")
	}
	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m.drainEffects(t)
	m.applyCmd(t, cmd)
	m.drainEffects(t)
	if got := prNames(m); !slices.Equal(got, []string{"pull requests", "frattezi/agent-manager"}) {
		t.Fatalf("a folded Project listed %v", got)
	}
	view := ansi.Strip(preparedView(m))
	if !strings.Contains(view, "▸ frattezi/") || !strings.Contains(view, "✗1 ≠1 ◆1 ○1") {
		t.Fatalf("folded Project lacks its counts per mark:\n%s", view)
	}
	if !uirailpersist.Load(m.services.store).SelectionCollapsed(project) {
		t.Fatal("the Project fold did not survive a restart")
	}
	// The mouse unfolds it: a double click on the row.
	m.applyCmd(t, doubleClick(t, m, project))
	m.drainEffects(t)
	if got := prNames(m); len(got) != 6 {
		t.Fatalf("a double click left %v", got)
	}
	// Right arrow and the header: fold the whole section by key.
	m.rail.Focus(uirail.Selection{Kind: uirail.PullRequestsRow})
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m.drainEffects(t)
	if got := prNames(m); !slices.Equal(got, []string{"pull requests"}) {
		t.Fatalf("a folded section listed %v", got)
	}
}

func TestPullRequestsDownStepsThroughTheRowsInMarkOrder(t *testing.T) {
	t.Parallel()
	m := buildModel(t)
	loadPullRequests(t, m, nil, prFixture(t))
	m.rail.Focus(uirail.Selection{Kind: uirail.PullRequestsRow})
	var seen []int
	for range 5 {
		m.Update(tea.KeyMsg{Type: tea.KeyDown})
		if sel, _ := m.rail.Selected(); sel.PullRequest != "" {
			var n int
			fmt.Sscanf(sel.PullRequest, "https://github.com/frattezi/agent-manager/pull/%d", &n)
			seen = append(seen, n)
		}
	}
	if !slices.Equal(seen, []int{12, 14, 13, 11}) {
		t.Fatalf("stepped through %v; want failing, conflict, needs you, quiet", seen)
	}
}

func TestPullRequestDetailAndProjectTable(t *testing.T) {
	t.Parallel()
	m := buildModel(t)
	loadPullRequests(t, m, []string{"/work/other"}, prFixture(t))
	m.rail.Focus(uirail.Selection{Kind: uirail.PullRequestRow, Project: "frattezi/agent-manager", PullRequest: "https://github.com/frattezi/agent-manager/pull/12"})
	text := pullRequestText(t, m)
	for _, want := range []string{"Failing checks", "lint, unit", "Head", "red", "Base", "main", "https://github.com/frattezi/agent-manager/pull/12", "0 unresolved, 0 outdated"} {
		if !strings.Contains(text, want) {
			t.Fatalf("detail lacks %q:\n%s", want, text)
		}
	}
	m.rail.Focus(uirail.Selection{Kind: uirail.PRProjectRow, Project: "frattezi/agent-manager"})
	table := pullRequestText(t, m)
	for _, want := range []string{"✗ #12", "≠ #14", "◆ #13", "octo", "○ #11"} {
		if !strings.Contains(table, want) {
			t.Fatalf("Project table lacks %q:\n%s", want, table)
		}
	}
	m.rail.Focus(uirail.Selection{Kind: uirail.PRProjectRow, Project: "frattezi/other"})
	if unknown := pullRequestText(t, m); !strings.Contains(unknown, "unknown") {
		t.Fatalf("an unread Project does not say unknown:\n%s", unknown)
	}
}

func pullRequestText(t *testing.T, m *Model) string {
	t.Helper()
	lines, ok := m.pullRequestContentLines(100)
	if !ok {
		t.Fatal("no Pull Requests detail")
	}
	var text []string
	for _, line := range lines {
		text = append(text, ansi.Strip(line.Text))
	}
	return strings.Join(text, "\n")
}

func TestPullRequestsLegendNamesTheFoldKeyAndMouse(t *testing.T) {
	t.Parallel()
	m := buildModel(t)
	loadPullRequests(t, m, nil, prFixture(t))
	m.rail.Focus(uirail.Selection{Kind: uirail.PRProjectRow, Project: "frattezi/agent-manager"})
	legend, ok := m.pullRequestsLegend()
	if !ok || !slices.Contains(legend.Pairs, [2]string{m.listGlyph(keybind.Open), "fold"}) || !slices.Contains(legend.Pairs, [2]string{"click ▾", "fold"}) {
		t.Fatalf("legend = %+v", legend)
	}
}

func TestPullRequestChildEnterMovesToItsOwnRow(t *testing.T) {
	t.Parallel()
	m := buildModel(t)
	loadRuns(t, m, []runs.Record{{Version: 1, ID: "r1", TicketRef: "gh:1", Status: runs.StatusRunning, Branch: "red", RepoPath: "/work/agent-manager", UpdatedAt: time.Now()}})
	loadPullRequests(t, m, []string{"/work/agent-manager"}, prFixture(t))
	child := uirail.Selection{Kind: uirail.PRChildRow, Project: "frattezi/agent-manager", PullRequest: "https://github.com/frattezi/agent-manager/pull/12", Child: "r:r1"}
	if !m.rail.Focus(child) {
		t.Fatalf("no child row in %v", prRows(m))
	}
	intent := uirail.Intent{Kind: uirail.Attach, Target: child}
	if _, taken := m.pullRequestIntent(&intent); taken || intent.Target.Kind != uirail.RunRow {
		t.Fatalf("intent = %+v, taken %v; want it aimed at the Run row", intent, taken)
	}
	if sel, _ := m.rail.Selected(); sel.Kind != uirail.RunRow || sel.Run != "r1" {
		t.Fatalf("cursor on %+v", sel)
	}
}

// The seams are package variables, so this test does not run in parallel.
func TestPullRequestRowOpensAndCopiesItsURLOnPullRequestRowsOnly(t *testing.T) {
	var opened, copied string
	openBrowser = func(url string) error { opened = url; return nil }
	copyBrowserURL = func(url string) error { copied = url; return nil }
	remoteTerminal = func() bool { return false }
	t.Cleanup(func() {
		openBrowser = uiterminal.DefaultOpenBrowser
		copyBrowserURL = clipboard.WriteText
		remoteTerminal = termseq.Remote
	})
	m := buildModel(t)
	loadPullRequests(t, m, nil, prFixture(t))
	const url = "https://github.com/frattezi/agent-manager/pull/12"
	press := func(key string) {
		_, cmd := m.handleKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(key)})
		m.applyCmd(t, cmd)
	}

	m.rail.Focus(uirail.Selection{Kind: uirail.PRProjectRow, Project: "frattezi/agent-manager"})
	press("o")
	press("y")
	if opened != "" || copied != "" {
		t.Fatalf("a Project row opened %q and copied %q", opened, copied)
	}

	if !m.rail.Focus(uirail.Selection{Kind: uirail.PullRequestRow, Project: "frattezi/agent-manager", PullRequest: url}) {
		t.Fatal("no pull request row")
	}
	press("o")
	press("y")
	if opened != url || copied != url {
		t.Fatalf("opened %q, copied %q; want %q", opened, copied, url)
	}

	legend, _ := m.pullRequestsLegend()
	if !slices.Contains(legend.Pairs, [2]string{m.listGlyph(keybind.Editor), "open in browser"}) || !slices.Contains(legend.Pairs, [2]string{m.listGlyph(keybind.CopyReply), "copy URL"}) {
		t.Fatalf("legend = %+v", legend)
	}
}
