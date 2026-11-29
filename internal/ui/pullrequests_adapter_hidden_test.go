package ui

import (
	"slices"
	"testing"
	"time"

	"github.com/YoanWai/agent-manager/internal/keybind"
	"github.com/YoanWai/agent-manager/internal/ui/pullrequests"
	uirail "github.com/YoanWai/agent-manager/internal/ui/rail"
	tea "github.com/charmbracelet/bubbletea"
)

const redURL = "https://github.com/frattezi/agent-manager/pull/12"

func focusPullRequest(t *testing.T, m *Model, url string) {
	t.Helper()
	if !m.rail.Focus(uirail.Selection{Kind: uirail.PullRequestRow, Project: "frattezi/agent-manager", PullRequest: url}) {
		t.Fatalf("no row for %s in %v", url, prNames(m))
	}
}

// pressAndRun sends a key and runs the command it returns, so the store
// write the key asks for has happened when it returns.
func pressAndRun(t *testing.T, m *Model, key string) {
	t.Helper()
	updated, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(key)})
	*m = *updated.(*Model)
	for i := 0; i < 4 && cmd != nil; i++ {
		cmd = m.stepCmd(t, cmd)
	}
}

func TestPullRequestHideByKeyShowByKeyAndTheHiddenView(t *testing.T) {
	t.Parallel()
	m := buildModel(t)
	loadPullRequests(t, m, nil, prFixture(t))
	focusPullRequest(t, m, redURL)

	pressAndRun(t, m, "a")
	if names := prNames(m); slices.Contains(names, "Red build") {
		t.Fatalf("hidden row still listed: %v", names)
	}
	hidden, err := m.services.store.HiddenPullRequests()
	if err != nil || !slices.Equal(hidden, []string{redURL}) {
		t.Fatalf("stored = %v, %v", hidden, err)
	}

	m.rail.Focus(uirail.Selection{Kind: uirail.PRProjectRow, Project: "frattezi/agent-manager"})
	m.applyTestMsg(t, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("t")})
	if !m.rail.ShowHidden() {
		t.Fatal("t on a Pull Requests row did not open the hidden view")
	}
	if got, want := prNames(m), []string{"pull requests", "frattezi/agent-manager", "Red build"}; !slices.Equal(got, want) {
		t.Fatalf("hidden view = %v; want %v", got, want)
	}

	focusPullRequest(t, m, redURL)
	pressAndRun(t, m, "u")
	if hidden, _ := m.services.store.HiddenPullRequests(); len(hidden) != 0 {
		t.Fatalf("still stored: %v", hidden)
	}
	m.rail.Focus(uirail.Selection{Kind: uirail.PullRequestsRow})
	m.applyTestMsg(t, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("t")})
	if m.rail.ShowHidden() || !slices.Contains(prNames(m), "Red build") {
		t.Fatalf("followed view = %v", prNames(m))
	}
}

func TestPullRequestHideAndShowAreOnTheLegend(t *testing.T) {
	t.Parallel()
	m := buildModel(t)
	loadPullRequests(t, m, nil, prFixture(t))
	focusPullRequest(t, m, redURL)
	legend, _ := m.pullRequestsLegend()
	if !slices.Contains(legend.Pairs, [2]string{m.listGlyph(keybind.Archive), "hide"}) || !slices.Contains(legend.Pairs, [2]string{m.listGlyph(keybind.Archived), "hidden"}) {
		t.Fatalf("legend = %+v", legend)
	}
}

func TestHiddenPullRequestsThatLeftTheirSnapshotArePruned(t *testing.T) {
	t.Parallel()
	m := buildModel(t)
	st := m.services.store
	const gone = "https://github.com/frattezi/agent-manager/pull/99"
	const elsewhere = "https://github.com/other/repo/pull/1"
	for _, url := range []string{redURL, gone, elsewhere} {
		if err := st.HidePullRequest(url, time.Now()); err != nil {
			t.Fatal(err)
		}
	}
	hidden := loadHiddenPullRequests(st, prFixtureSnapshots(t))
	if len(hidden) != 2 || !hidden[redURL] || !hidden[elsewhere] {
		t.Fatalf("hidden = %v", hidden)
	}
	stored, _ := st.HiddenPullRequests()
	if slices.Contains(stored, gone) || len(stored) != 2 {
		t.Fatalf("stored = %v", stored)
	}
}

func prFixtureSnapshots(t *testing.T) []pullrequests.Snapshot {
	return []pullrequests.Snapshot{prFixture(t)}
}
