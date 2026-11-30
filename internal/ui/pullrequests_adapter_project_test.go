package ui

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/YoanWai/agent-manager/internal/store"
	prread "github.com/YoanWai/agent-manager/internal/ui/pullrequests/read"
	"github.com/YoanWai/agent-manager/internal/ui/runs"
	tea "github.com/charmbracelet/bubbletea"
)

// A checkout is the Project its .fractory.json names, whatever its folder is
// called; the same repository name under two owners stays two Projects.
func TestPullRequestsMatchCheckoutsByRepositoryNotFolderName(t *testing.T) {
	t.Parallel()
	m := buildModel(t)
	dir := prProject(t, "red")
	renamed := filepath.Join(filepath.Dir(dir), "esquerda-nas-ruas")
	if err := os.Rename(dir, renamed); err != nil {
		t.Fatal(err)
	}
	other := filepath.Join(t.TempDir(), "agent-manager")
	if err := os.MkdirAll(other, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(renamed, ".fractory.json"), []byte(`{"ticketSource":{"repo":"frattezi/agent-manager"}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := prread.RepoOf(renamed); got != "frattezi/agent-manager" {
		t.Fatalf("RepoOf = %q", got)
	}
	savePrompt(t, m, "fix it", "Fix {pr}")
	loadRuns(t, m, []runs.Record{{Version: 1, ID: "r1", TicketRef: "gh:1", Status: runs.StatusRunning, Branch: "red", RepoPath: renamed, Title: "Fix the build", UpdatedAt: time.Now()}})
	m.workspace.sessions = append(m.workspace.sessions,
		store.Session{ID: "s1", Name: "red-fixer", Tool: "claude", Status: "working", WorktreeRepo: renamed, WorktreeBranch: "red"},
		store.Session{ID: "s2", Name: "namesake", Tool: "claude", Status: "working", WorktreeRepo: other, WorktreeBranch: "red"})
	loadPullRequestCheckouts(t, m, []prread.Checkout{
		{Path: renamed, Repo: "frattezi/agent-manager"},
		{Path: other, Repo: "someone/agent-manager"},
	}, prFixture(t))

	want := []string{"pull requests", "frattezi/agent-manager", "Red build", "red-fixer", "Fix the build", "Conflicted", "Someone's change", "Quiet draft", "someone/agent-manager"}
	if got := prNames(m); !slices.Equal(got, want) {
		t.Fatalf("rows = %v; want %v", got, want)
	}
	m.rail.Focus(prSelection(12))
	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeySpace, Runes: []rune{' '}})
	m.applyCmd(t, cmd)
	view := cardText(m)
	for _, want := range []string{"Open an agent on #12", "fix it"} {
		if !strings.Contains(view, want) {
			t.Fatalf("no card on a checkout whose folder differs (lacks %q):\n%s", want, view)
		}
	}
}
