package ui

import (
	"strings"
	"testing"

	"github.com/YoanWai/agent-manager/internal/ui/pullrequests/card"
	tea "github.com/charmbracelet/bubbletea"
)

// openValuesCard opens the card on #12 with one prompt, in a checkout that is
// a worktree-capable project, and two groups to choose from.
func openValuesCard(t *testing.T) (*Model, string) {
	t.Helper()
	m := buildModel(t)
	dir := prProject(t, "red")
	savePrompt(t, m, "fix it", "Fix {pr}")
	seedGroups(t, m, "alpha")
	loadPullRequests(t, m, []string{dir}, prFixture(t))
	m.rail.Focus(prSelection(12))
	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeySpace, Runes: []rune{' '}})
	m.applyCmd(t, cmd)
	return m, dir
}

func prCardTarget(t *testing.T, m *Model) card.Target {
	t.Helper()
	surface, ok := surfaceOf[*card.Surface](m)
	if !ok {
		t.Fatal("the card is not open")
	}
	return surface.Target()
}

func prPress(m *Model, key tea.KeyMsg) { m.Update(key) }

func TestPullRequestCardStepsToolPlaceAndGroupByKeyAndSendsThem(t *testing.T) {
	t.Parallel()
	m, dir := openValuesCard(t)
	first := prCardTarget(t, m)
	if len(first.Tools) < 2 {
		t.Fatalf("tools = %v; want a choice", first.Tools)
	}
	prPress(m, tea.KeyMsg{Type: tea.KeyTab}) // tool
	prPress(m, tea.KeyMsg{Type: tea.KeyRight})
	prPress(m, tea.KeyMsg{Type: tea.KeyTab}) // place
	prPress(m, tea.KeyMsg{Type: tea.KeyRight})
	prPress(m, tea.KeyMsg{Type: tea.KeyTab}) // group
	prPress(m, tea.KeyMsg{Type: tea.KeyRight})
	got := prCardTarget(t, m)
	if got.Tool != first.Tools[1] || got.Place != placeProject || got.Group != "alpha" {
		t.Fatalf("target = %+v", got)
	}
	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m.applyCmd(t, cmd)
	m.drainEffects(t)
	sess := sessionNamed(t, m, "pr-12-fix-it")
	if sess.Tool != first.Tools[1] || sess.Group != "alpha" || sess.WorktreeBranch != "" || sess.Cwd != dir {
		t.Fatalf("session = %+v; want %s in alpha, in %s with no worktree", sess, first.Tools[1], dir)
	}
}

func TestPullRequestCardStepsValuesByClickAndSendsThem(t *testing.T) {
	t.Parallel()
	m, _ := openValuesCard(t)
	first := prCardTarget(t, m)
	click := func(line int) {
		c := m.layout.card
		var cmd tea.Cmd
		m, cmd = leftClickCmd(m, c.bodyLeft+2, c.bodyTop+line)
		m.applyCmd(t, cmd)
	}
	// One prompt, a blank line, then tool, place, group and name.
	click(2)
	click(3)
	click(4)
	got := prCardTarget(t, m)
	if got.Tool != first.Tools[1] || got.Place != placeProject || got.Group != "alpha" {
		t.Fatalf("target = %+v", got)
	}
	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m.applyCmd(t, cmd)
	m.drainEffects(t)
	sess := sessionNamed(t, m, "pr-12-fix-it")
	if sess.Tool != first.Tools[1] || sess.Group != "alpha" || sess.WorktreeBranch != "" {
		t.Fatalf("session = %+v", sess)
	}
}

func TestPullRequestCardNameIsTypedByKeyAndClickFocusesIt(t *testing.T) {
	t.Parallel()
	m, _ := openValuesCard(t)
	c := m.layout.card
	var cmd tea.Cmd
	m, cmd = leftClickCmd(m, c.bodyLeft+2, c.bodyTop+5)
	m.applyCmd(t, cmd)
	for range len("fix-it") {
		prPress(m, tea.KeyMsg{Type: tea.KeyBackspace})
	}
	for _, r := range "a/b" {
		prPress(m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
	}
	if name := prCardTarget(t, m).Name; name != "pr-12-a-b" {
		t.Fatalf("name = %q", name)
	}
	if view := cardText(m); !strings.Contains(view, "pr-12-a-b") {
		t.Fatalf("card:\n%s", view)
	}
	_, cmd = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m.applyCmd(t, cmd)
	m.drainEffects(t)
	sessionNamed(t, m, "pr-12-a-b")
}

func TestPullRequestFooterNamesSpace(t *testing.T) {
	t.Parallel()
	m := buildModel(t)
	loadPullRequests(t, m, nil, prFixture(t))
	m.rail.Focus(prSelection(12))
	legend, ok := m.pullRequestsLegend()
	if !ok {
		t.Fatal("no legend")
	}
	for _, pair := range legend.Pairs {
		if pair[1] == "open an agent" && pair[0] != "" {
			return
		}
	}
	t.Fatalf("legend = %+v; want the key that opens an agent", legend.Pairs)
}
