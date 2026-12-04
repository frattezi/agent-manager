package ui

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/YoanWai/agent-manager/internal/store"
	uirail "github.com/YoanWai/agent-manager/internal/ui/rail"
	"github.com/YoanWai/agent-manager/internal/ui/runs"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

const theirsURL = "https://github.com/frattezi/agent-manager/pull/13"

func TestPullRequestRowShowsItsAgeOnlyWhenTheSnapshotHasUpdatedAt(t *testing.T) {
	t.Parallel()
	m := buildModel(t)
	loadPullRequests(t, m, nil, prSnapshot(t, "frattezi/agent-manager", prNow.Add(-time.Minute),
		prJSON(11, "Aged", "aged", `,"updatedAt":"`+prNow.Add(-3*time.Hour).Format(time.RFC3339)+`"`),
		prJSON(12, "Ageless", "ageless", ``)))
	var aged, ageless string
	for _, line := range strings.Split(ansi.Strip(preparedView(m)), "\n") {
		switch {
		case strings.Contains(line, "Aged"):
			aged = line
		case strings.Contains(line, "Ageless"):
			ageless = line
		}
	}
	if !strings.Contains(aged, "3h") || strings.Contains(ageless, "3h") || strings.Contains(ageless, "0s") {
		t.Fatalf("aged = %q, ageless = %q", aged, ageless)
	}
}

func TestEnterOnAPullRequestMovesToItsRunAndFallsBackToTheCardWithNone(t *testing.T) {
	t.Parallel()
	m := buildModel(t)
	loadRuns(t, m, []runs.Record{{Version: 1, ID: "r1", TicketRef: "gh:1", Status: runs.StatusRunning, Branch: "red", RepoPath: "/work/agent-manager", Title: "Fix the build", UpdatedAt: time.Now()}})
	loadPullRequests(t, m, []string{"/work/agent-manager"}, prFixture(t))

	focusPullRequest(t, m, redURL)
	m.applyTestMsg(t, tea.KeyMsg{Type: tea.KeyEnter})
	if sel, _ := m.rail.Selected(); sel.Kind != uirail.RunRow || sel.Run != "r1" {
		t.Fatalf("selection = %+v; want the Run", sel)
	}

	focusPullRequest(t, m, "https://github.com/frattezi/agent-manager/pull/11")
	m.applyTestMsg(t, tea.KeyMsg{Type: tea.KeyEnter})
	if sel, _ := m.rail.Selected(); sel.Kind != uirail.PullRequestRow {
		t.Fatalf("selection moved to %+v with nothing on the branch", sel)
	}
}

func TestEnterOnAPullRequestMovesToItsSession(t *testing.T) {
	t.Parallel()
	m := buildModel(t)
	m.workspace.sessions = append(m.workspace.sessions, store.Session{ID: "s1", Name: "red-fixer", Tool: "claude", Status: "working", WorktreeRepo: "/work/agent-manager", WorktreeBranch: "red"})
	loadPullRequests(t, m, []string{"/work/agent-manager"}, prFixture(t))
	focusPullRequest(t, m, redURL)
	m.applyTestMsg(t, tea.KeyMsg{Type: tea.KeyEnter})
	if sel, _ := m.rail.Selected(); sel.Kind != uirail.SessionRow || sel.SessionID != "s1" {
		t.Fatalf("selection = %+v; want the Session", sel)
	}
}

func hideTheirs(t *testing.T, m *Model) {
	t.Helper()
	sel, _ := m.rail.Selected()
	cmd, ok := m.pullRequestIntent(&uirail.Intent{Kind: uirail.ToggleAuthor, Target: sel})
	if !ok || cmd == nil {
		t.Fatalf("intent not taken: %v %v", cmd, ok)
	}
	m.applyTestMsg(t, cmd())
}

func TestHideAllByAuthorHidesTheRowsSaysSoAndTheHiddenViewRestores(t *testing.T) {
	t.Parallel()
	m := buildModel(t)
	loadPullRequests(t, m, nil, prFixture(t))
	focusPullRequest(t, m, theirsURL)
	hideTheirs(t, m)

	if names := prNames(m); slices.Contains(names, "Someone's change") {
		t.Fatalf("author's row still listed: %v", names)
	}
	if view := ansi.Strip(preparedView(m)); !strings.Contains(view, "1 hidden by octo") || !strings.Contains(view, "Pull Requests (3)") {
		t.Fatalf("view:\n%s", view)
	}
	authors, err := m.services.store.HiddenPullRequestAuthors()
	if err != nil || len(authors) != 1 || authors[0].Repo != "frattezi/agent-manager" || authors[0].Login != "octo" {
		t.Fatalf("stored = %v, %v", authors, err)
	}

	m.rail.Focus(uirail.Selection{Kind: uirail.PRProjectRow, Project: "frattezi/agent-manager"})
	m.applyTestMsg(t, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("t")})
	if !slices.Contains(prNames(m), "Someone's change") {
		t.Fatalf("hidden view = %v", prNames(m))
	}
	focusPullRequest(t, m, theirsURL)
	hideTheirs(t, m)
	if authors, _ := m.services.store.HiddenPullRequestAuthors(); len(authors) != 0 {
		t.Fatalf("still stored: %v", authors)
	}
}

func TestHiddenAuthorsWithNoPullRequestLeftArePruned(t *testing.T) {
	t.Parallel()
	m := buildModel(t)
	st := m.services.store
	for _, a := range [][2]string{{"frattezi/agent-manager", "octo"}, {"frattezi/agent-manager", "gone"}, {"other/repo", "x"}} {
		if err := st.HidePullRequestAuthor(a[0], a[1], time.Now()); err != nil {
			t.Fatal(err)
		}
	}
	hidden := loadHiddenAuthors(st, prFixtureSnapshots(t))
	if len(hidden) != 2 || !hidden[authorKey{"frattezi/agent-manager", "octo"}] || !hidden[authorKey{"other/repo", "x"}] {
		t.Fatalf("hidden = %v", hidden)
	}
}
