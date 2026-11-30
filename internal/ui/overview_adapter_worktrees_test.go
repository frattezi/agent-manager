package ui

import (
	"slices"
	"strings"
	"testing"
	"time"

	uidialogs "github.com/YoanWai/agent-manager/internal/ui/dialogs"
	"github.com/YoanWai/agent-manager/internal/ui/runs"
	"github.com/YoanWai/agent-manager/internal/ui/worktrees"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

func worktreeModel(t *testing.T) *Model {
	t.Helper()
	m := buildModel(t)
	now := time.Now()
	list := []runs.Record{
		{Version: 1, ID: "r1", TicketRef: "o/proj#1", Status: runs.StatusRunning, RepoPath: "/src/proj", Branch: "fractory/1-alpha", WorktreePath: "/w/alpha", Title: "Alpha", CreatedAt: now.Add(-2 * time.Hour), UpdatedAt: now, Mode: runs.ModeWork},
		{Version: 1, ID: "r2", TicketRef: "o/proj#2", Status: runs.StatusDone, RepoPath: "/src/proj", Branch: "fractory/2-beta", WorktreePath: "/w/beta", Title: "Beta", CreatedAt: now.Add(-3 * time.Hour), UpdatedAt: now, Mode: runs.ModeWork},
		{Version: 1, ID: "r3", TicketRef: "o/proj#3", Status: runs.StatusDone, RepoPath: "/src/proj", Branch: "fractory/3-gone", WorktreePath: "/w/gone", Title: "Gone", CreatedAt: now.Add(-3 * time.Hour), UpdatedAt: now, Mode: runs.ModeWork},
	}
	m.applyTestMsg(t, runsLoadedMsg{dir: t.TempDir(), list: list})
	m.applyWorktreesRead(worktrees.Readings{"/src/proj": {At: now, Entries: []worktrees.Entry{
		{Path: "/w/alpha", Branch: "fractory/1-alpha", Dirty: true},
		{Path: "/w/beta", Branch: "fractory/2-beta"},
	}}}, nil)
	selectRunsHeader(t, m)
	overviewText(m, 100, 40)
	return m
}

func stepToWorktreeRow(t *testing.T, m *Model) {
	t.Helper()
	cursorPress(m, "enter")
	for i := 0; i < 20; i++ {
		if stop, _, _ := m.cursorStop(); stop.Path != "" {
			return
		}
		cursorPress(m, "j")
	}
	t.Fatal("the cursor never reached a worktree row")
}

func TestTheWorktreesLaneStartsFoldedAndOpensFromTheCursor(t *testing.T) {
	t.Parallel()
	m := worktreeModel(t)
	text := overviewText(m, 100, 40)
	if !strings.Contains(text, "Worktrees  2 open · 1 dirty") || strings.Contains(text, "fractory/2-beta") || strings.Contains(text, "gone") {
		t.Fatalf("folded lane:\n%s", text)
	}
	cursorPress(m, "enter")
	for {
		if stop, _, _ := m.cursorStop(); stop.Lane {
			break
		}
		before := m.workspace.overview.cursor.key
		cursorPress(m, "]")
		if m.workspace.overview.cursor.key == before {
			t.Fatal("no lane line to stand on")
		}
	}
	cursorPress(m, "enter")
	text = overviewText(m, 100, 40)
	for _, want := range []string{"fractory/1-alpha", "dirty", "fractory/2-beta", "clean", "no session"} {
		if !strings.Contains(text, want) {
			t.Errorf("opened lane lacks %q:\n%s", want, text)
		}
	}
	if strings.Contains(text, "fractory/3-gone") {
		t.Fatalf("a worktree the repository no longer lists was drawn:\n%s", text)
	}
}

func TestAWorktreeRowNamesItsKeysInTheFooterAndRemovalIsConfirmed(t *testing.T) {
	t.Parallel()
	m := worktreeModel(t)
	m.workspace.overview.lanesOpen = map[string]bool{"proj\x00worktrees": true}
	m.workspace.overview.cache.valid = false
	overviewText(m, 100, 40)
	stepToWorktreeRow(t, m)

	section, ok := m.overviewLegend()
	if !ok || !strings.HasPrefix(section.Title, "Worktree ") {
		t.Fatalf("legend = %+v", section)
	}
	var actions []string
	for _, pair := range section.Pairs {
		actions = append(actions, pair[1])
	}
	for _, want := range []string{"open session", "show path", "diff", "remove"} {
		found := false
		for _, action := range actions {
			found = found || action == want
		}
		if !found {
			t.Errorf("footer lacks %q: %v", want, actions)
		}
	}
	if footer := ansi.Strip(m.footer().Text); !strings.Contains(footer, "remove") {
		t.Fatalf("footer = %q", footer)
	}

	stop, _, _ := m.cursorStop()
	cursorPress(m, "d")
	confirm, ok := surfaceOf[*uidialogs.ConfirmSurface](m)
	if !ok || confirm.Prompt().Action != uidialogs.ConfirmRemoveWorktree {
		t.Fatal("d did not ask before removing a worktree")
	}
	if len(m.effects.Main.Pending) != 0 || m.effects.Main.Active != nil {
		t.Fatal("something was queued before the answer")
	}
	m.applyTestMsg(t, runeKey("y"))
	if len(m.effects.Main.Pending)+btoi(m.effects.Main.Active != nil) == 0 {
		t.Fatal("yes queued nothing")
	}
	request := m.effects.Main.Pending
	if len(request) > 0 {
		if got, ok := request[0].Request.(worktrees.RemoveRequest); !ok || got.Path != stop.Path || got.Repo != "/src/proj" {
			t.Fatalf("queued %+v, want a removal of %s", request[0].Request, stop.Path)
		}
	}
}

func btoi(b bool) int {
	if b {
		return 1
	}
	return 0
}

func TestARemovedWorktreeLeavesTheLaneAtOnce(t *testing.T) {
	t.Parallel()
	m := worktreeModel(t)
	m.applyWorktreeRemoved(worktrees.RemoveRequest{Repo: "/src/proj", Path: "/w/beta"}, nil)
	if text := overviewText(m, 100, 40); !strings.Contains(text, "1 open") {
		t.Fatalf("lane after removal:\n%s", text)
	}
}

func TestAReadFailureIsReportedOnceAndTheLaneKeepsItsRows(t *testing.T) {
	t.Parallel()
	m := worktreeModel(t)
	m.applyWorktreesRead(worktrees.Readings{"/src/proj": {At: time.Now().Add(-time.Minute), Old: true, Entries: m.workspace.worktrees.readings["/src/proj"].Entries}}, nil)
	if text := overviewText(m, 100, 40); !strings.Contains(text, "2 open") || !strings.Contains(text, "old: read") {
		t.Fatalf("old lane:\n%s", text)
	}
}

func TestEveryWorktreeRowKeyHasAClickInTheFooter(t *testing.T) {
	t.Parallel()
	m := worktreeModel(t)
	m.workspace.overview.lanesOpen = map[string]bool{"proj\x00worktrees": true}
	m.workspace.overview.cache.valid = false
	m.layout.width, m.layout.height = 140, 40
	overviewText(m, 100, 40)
	stepToWorktreeRow(t, m)
	preparedView(m)
	for _, want := range []string{"enter", "A", "ctrl+r", "d"} {
		if !slices.ContainsFunc(m.layout.keyHits, func(hit keyHit) bool { return hit.Key.String() == want }) {
			t.Errorf("the footer paints no click for %q: %+v", want, m.layout.keyHits)
		}
	}
	for _, hit := range m.layout.keyHits {
		if hit.Key.String() == "d" {
			m.handleMouse(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonLeft, X: hit.X0, Y: hit.Y})
			m.handleMouse(tea.MouseMsg{Action: tea.MouseActionRelease, Button: tea.MouseButtonLeft, X: hit.X0, Y: hit.Y})
		}
	}
	if _, ok := surfaceOf[*uidialogs.ConfirmSurface](m); !ok {
		t.Fatal("a click on remove in the footer did not ask first")
	}
}
