package rail

import (
	"slices"
	"testing"

	"github.com/YoanWai/agent-manager/internal/keybind"
	tea "github.com/charmbracelet/bubbletea"
)

func TestPullRequestMenuHidesShowsAndStepsToTheHiddenView(t *testing.T) {
	model := New(nil)
	model.Reconcile(Snapshot{PullRequests: []PRProject{{Name: "o/r", PullRequests: []PullRequest{
		{URL: "u1", Number: 1, Title: "one"},
		{URL: "u2", Number: 2, Title: "two", Hidden: true},
	}}}})
	one := Selection{Kind: PullRequestRow, Project: "o/r", PullRequest: "u1"}
	if got := menuLabels(model, one); !slices.Equal(got, []string{"Open an agent", "Open in browser", "Copy URL", "Hide", "Hidden pull requests"}) {
		t.Fatalf("followed menu = %v", got)
	}
	model.openMenu(one, 0, 0, false)
	keys := KeyContext{ListKeys: keybind.DefaultList()}
	if decision := model.menuKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("a")}, keys); decision.Intent != (Intent{Kind: Archive, Target: one}) {
		t.Fatalf("a in the menu = %+v", decision.Intent)
	}

	model.openMenu(one, 0, 0, false)
	model.menuKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("t")}, keys)
	if !model.ShowHidden() {
		t.Fatal("the menu's hidden view entry did not open it")
	}
	two := Selection{Kind: PullRequestRow, Project: "o/r", PullRequest: "u2"}
	if got := menuLabels(model, two); !slices.Equal(got, []string{"Open an agent", "Open in browser", "Copy URL", "Show", "Back to followed"}) {
		t.Fatalf("hidden menu = %v", got)
	}
}
