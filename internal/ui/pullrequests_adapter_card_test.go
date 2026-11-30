package ui

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/YoanWai/agent-manager/internal/store"
	uirail "github.com/YoanWai/agent-manager/internal/ui/rail"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

// prProject is a checkout named like the Project, with its head branches
// pushed to an origin, so a worktree can check one out.
func prProject(t *testing.T, branches ...string) string {
	t.Helper()
	root := t.TempDir()
	origin := filepath.Join(root, "origin.git")
	dir := filepath.Join(root, "agent-manager")
	runGit(t, root, "init", "--bare", "-b", "main", origin)
	runGit(t, root, "clone", origin, dir)
	runGit(t, dir, "checkout", "-b", "main")
	if err := os.WriteFile(filepath.Join(dir, "a.txt"), []byte("a"), 0o644); err != nil {
		t.Fatal(err)
	}
	runGit(t, dir, "add", ".")
	runGit(t, dir, "commit", "-m", "init")
	runGit(t, dir, "push", "-u", "origin", "main")
	for _, branch := range branches {
		runGit(t, dir, "push", "origin", "main:refs/heads/"+branch)
	}
	// The Session records the resolved path, which differs from the temp
	// directory's own on macOS (/var is /private/var).
	resolved, err := filepath.EvalSymlinks(dir)
	if err != nil {
		t.Fatal(err)
	}
	return resolved
}

func prSelection(number int) uirail.Selection {
	return uirail.Selection{Kind: uirail.PullRequestRow, Project: "frattezi/agent-manager", PullRequest: "https://github.com/frattezi/agent-manager/pull/" + strconv.Itoa(number)}
}

func sessionNamed(t *testing.T, m *Model, name string) store.Session {
	t.Helper()
	list, err := m.services.store.ListSessions(false)
	if err != nil {
		t.Fatal(err)
	}
	for _, sess := range list {
		if sess.Name == name {
			return sess
		}
	}
	t.Fatalf("no session named %q in %+v", name, list)
	return store.Session{}
}

func cardText(m *Model) string { return ansi.Strip(preparedView(m)) }

// Space on an owned pull request opens the card with only the prompts that
// carry {pr}, expanded; sending starts a Session in a worktree on the head
// branch, which shows under the pull request at once.
func TestPullRequestSpaceOpensTheCardAndSendsInAWorktreeOnTheHeadBranch(t *testing.T) {
	t.Parallel()
	m := buildModel(t)
	dir := prProject(t, "red")
	savePrompt(t, m, "fix it", "Fix the failing checks on {pr} and push.")
	savePrompt(t, m, "plain", "No placeholder here")
	loadPullRequests(t, m, []string{dir}, prFixture(t))
	if !m.rail.Focus(prSelection(12)) {
		t.Fatal("no row for #12")
	}
	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeySpace, Runes: []rune{' '}})
	m.applyCmd(t, cmd)
	view := cardText(m)
	for _, want := range []string{"Open an agent on #12", "fix it", "worktree on red", "pr-12-fix-it", "Fix the failing checks on", "https://github.com/frattezi/agent-manager/pull/12 and"} {
		if !strings.Contains(view, want) {
			t.Fatalf("card lacks %q:\n%s", want, view)
		}
	}
	if strings.Contains(view, "plain") || strings.Contains(view, "{pr}") {
		t.Fatalf("card lists a prompt without {pr}, or leaves the placeholder:\n%s", view)
	}
	_, cmd = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m.applyCmd(t, cmd)
	m.drainEffects(t)
	sess := sessionNamed(t, m, "pr-12-fix-it")
	if sess.WorktreeBranch != "red" || sess.WorktreeRepo != dir || sess.Cwd == dir {
		t.Fatalf("session = %+v; want a worktree on red of %s", sess, dir)
	}
	if !strings.Contains(sess.LaunchPrompt, "pull/12") || strings.Contains(sess.LaunchPrompt, "{pr}") {
		t.Fatalf("launch prompt = %q; want {pr} replaced by the URL", sess.LaunchPrompt)
	}
	if len(m.surfaces) != 0 {
		t.Fatalf("the card stayed open: %d surfaces", len(m.surfaces))
	}
	for _, project := range m.railSnapshot().PullRequests {
		for _, pr := range project.PullRequests {
			if pr.Number == 12 && (len(pr.Children) != 1 || pr.Children[0].ID != sess.ID) {
				t.Fatalf("#12 children = %+v; want the new Session", pr.Children)
			}
		}
	}
}

// A review pull request starts in the Project's directory with no worktree,
// opened from the row's menu and sent with a click; it still shows under the
// pull request.
func TestPullRequestMenuAndClickSendInTheProjectDirectoryForAReview(t *testing.T) {
	t.Parallel()
	m := buildModel(t)
	dir := prProject(t, "theirs")
	savePrompt(t, m, "review", "Review {pr}")
	loadPullRequests(t, m, []string{dir}, prFixture(t))
	y0, _ := m.bodyYRange()
	m.rail.Focus(prSelection(13))
	m.handleMouse(tea.MouseMsg{X: 8, Y: y0 + railLineOf(t, m, prSelection(13)), Action: tea.MouseActionPress, Button: tea.MouseButtonRight})
	if !m.rail.MenuOpen() {
		t.Fatal("a right click on the pull request opened no menu")
	}
	entry := menuEntry(t, m, "Open an agent")
	m, cmd := leftClickCmd(m, m.layout.displayedRail.MenuRect.Left+2, m.layout.displayedRail.MenuRect.Top+1+entry)
	m.applyCmd(t, cmd)
	view := cardText(m)
	if !strings.Contains(view, "project directory, no worktree") || !strings.Contains(view, "Review https://github.com/frattezi/agent-manager/pull/13") {
		t.Fatalf("card:\n%s", view)
	}
	// The first click lands on the prompt under the cursor, which sends it.
	card := m.layout.card
	m, cmd = leftClickCmd(m, card.bodyLeft+2, card.bodyTop)
	m.applyCmd(t, cmd)
	m.drainEffects(t)
	sess := sessionNamed(t, m, "pr-13-review")
	if sess.Cwd != dir || sess.WorktreeBranch != "" {
		t.Fatalf("session = %+v; want it in %s with no worktree", sess, dir)
	}
	for _, project := range m.railSnapshot().PullRequests {
		for _, pr := range project.PullRequests {
			if pr.Number == 13 && (len(pr.Children) != 1 || pr.Children[0].ID != sess.ID) {
				t.Fatalf("#13 children = %+v; want the new Session", pr.Children)
			}
		}
	}
}

// With no prompt carrying {pr}, the card says so, names Settings, and sends
// nothing.
func TestPullRequestCardWithoutAPromptPointsToSettings(t *testing.T) {
	t.Parallel()
	m := buildModel(t)
	savePrompt(t, m, "plain", "No placeholder here")
	loadPullRequests(t, m, []string{prProject(t)}, prFixture(t))
	m.rail.Focus(prSelection(12))
	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeySpace, Runes: []rune{' '}})
	m.applyCmd(t, cmd)
	view := cardText(m)
	if !strings.Contains(view, "No Saved Prompt contains {pr}") || !strings.Contains(view, "Settings › saved prompts") {
		t.Fatalf("card:\n%s", view)
	}
	_, cmd = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m.applyCmd(t, cmd)
	if list, _ := m.services.store.ListSessions(false); len(list) != 0 {
		t.Fatalf("an empty card started %+v", list)
	}
}
