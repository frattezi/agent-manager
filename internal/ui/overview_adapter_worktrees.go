package ui

import (
	"maps"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/YoanWai/agent-manager/internal/git"
	"github.com/YoanWai/agent-manager/internal/keybind"
	"github.com/YoanWai/agent-manager/internal/sessioncmd"
	"github.com/YoanWai/agent-manager/internal/status"
	uidialogs "github.com/YoanWai/agent-manager/internal/ui/dialogs"
	"github.com/YoanWai/agent-manager/internal/ui/runs"
	uilaunch "github.com/YoanWai/agent-manager/internal/ui/spawn/launch"
	"github.com/YoanWai/agent-manager/internal/ui/worktrees"
	tea "github.com/charmbracelet/bubbletea"
)

// worktreesState is the open worktrees of each repository the Runs name, as
// the last reading found them. One read is on the effect lane at a time; the
// next is scheduled when it finishes, at the Run poll's interval.
type worktreesState struct {
	readings worktrees.Readings
	// reported is the failure last put on the status bar.
	reported string
}

type worktreesTickMsg struct{}

// worktreesReadNow reads on startup.
func worktreesReadNow() tea.Msg { return worktreesTickMsg{} }

func (m *Model) routeWorktreesMsg(msg tea.Msg) (tea.Model, tea.Cmd, bool) {
	if _, ok := msg.(worktreesTickMsg); !ok {
		return nil, nil, false
	}
	repos := m.worktreeRepos()
	if m.services.gitDrv == nil || len(repos) == 0 {
		return routed(m, worktreesTick())
	}
	m.enqueueEffect(worktrees.ReadRequest{Repos: repos, Previous: m.workspace.worktrees.readings, Now: time.Now()}, 0, false)
	return routed(m, nil)
}

func worktreesTick() tea.Cmd {
	return tea.Tick(runsPollInterval, func(time.Time) tea.Msg { return worktreesTickMsg{} })
}

// worktreeRepos are the repositories of Runs that carry a worktree path and no
// cleanup: the only ones whose worktrees a Project can list.
func (m *Model) worktreeRepos() []string {
	var open []runs.Record
	for _, run := range m.workspace.runs.list {
		if run.WorktreePath != "" && run.CleanedAt.IsZero() {
			open = append(open, run)
		}
	}
	return runs.Repositories(open)
}

func (m *Model) applyWorktreesRead(readings worktrees.Readings, err error) tea.Cmd {
	report := ""
	if err != nil {
		report = "could not read worktrees: " + err.Error()
	} else if state := &m.workspace.worktrees; !maps.EqualFunc(state.readings, readings, sameReading) {
		state.readings = readings
		m.workspace.overview.cache.valid = false
	}
	if report != "" && report != m.workspace.worktrees.reported {
		m.reportErr(report)
	}
	m.workspace.worktrees.reported = report
	return worktreesTick()
}

func sameReading(a, b worktrees.Reading) bool {
	return a.Old == b.Old && a.At.Equal(b.At) && slices.Equal(a.Entries, b.Entries)
}

// applyWorktreeRemoved reports a removal and drops the worktree from the
// reading at once; the next poll confirms it against the repository.
func (m *Model) applyWorktreeRemoved(request worktrees.RemoveRequest, err error) {
	if err != nil {
		m.reportErr("could not remove worktree " + request.Path + ": " + err.Error())
		return
	}
	m.reportDone("removed worktree " + request.Path)
	state := &m.workspace.worktrees
	reading := state.readings[request.Repo]
	reading.Entries = slices.DeleteFunc(slices.Clone(reading.Entries), func(e worktrees.Entry) bool {
		return filepath.Clean(e.Path) == filepath.Clean(request.Path)
	})
	state.readings = maps.Clone(state.readings)
	state.readings[request.Repo] = reading
	m.workspace.overview.cache.valid = false
}

// worktreeSessions maps a worktree path to the live session whose directory it
// is.
func (m *Model) worktreeSessions() map[string]string {
	out := map[string]string{}
	for _, sess := range m.workspace.sessions {
		if sess.Cwd != "" && !sess.Archived && sess.Status != status.Dead {
			out[filepath.Clean(sess.Cwd)] = sess.Name
		}
	}
	return out
}

// worktreesKey changes when what a Worktrees lane draws from does.
func (m *Model) worktreesKey() string {
	sessions := m.worktreeSessions()
	var b strings.Builder
	for _, path := range slices.Sorted(maps.Keys(sessions)) {
		b.WriteString(path + "=" + sessions[path] + "\x00")
	}
	b.WriteString(strconv.Itoa(len(m.workspace.worktrees.readings)))
	return b.String()
}

// toggleWorktreeLane opens a Worktrees lane that is folded, and folds one that
// is open.
func (m *Model) toggleWorktreeLane(key string) {
	state := &m.workspace.overview
	state.lanesOpen = maps.Clone(state.lanesOpen)
	if state.lanesOpen == nil {
		state.lanesOpen = map[string]bool{}
	}
	if state.lanesOpen[key] {
		delete(state.lanesOpen, key)
	} else {
		state.lanesOpen[key] = true
	}
	state.cache.valid = false
}

// worktreeRowKey runs the keys of a worktree row: open a session in it, show
// its path, see its diff and remove it. Any other key is the Overview's.
func (m *Model) worktreeRowKey(stop overviewStop, action string) (tea.Cmd, bool) {
	switch action {
	case keybind.Open:
		return m.openWorktreeSession(stop), true
	case keybind.Attach:
		m.reportDone(stop.Path)
		return nil, true
	case keybind.Review:
		return m.openRunDiff(runs.Record{ID: stop.RunID, TicketRef: stop.Ref, WorktreePath: stop.Path}), true
	case keybind.Delete:
		m.openConfirm(confirmTarget{
			prompt:   uidialogs.Confirm{Action: uidialogs.ConfirmRemoveWorktree, Label: "remove worktree " + stop.Branch + "? Its directory at " + stop.Path + " is deleted and the branch stays; git refuses one holding uncommitted work."},
			worktree: &worktrees.RemoveRequest{Repo: stop.Repo, Path: stop.Path},
		})
		return nil, true
	}
	return nil, false
}

// openWorktreeSession focuses the live session already in the worktree, else
// opens a shell there.
func (m *Model) openWorktreeSession(stop overviewStop) tea.Cmd {
	path := filepath.Clean(stop.Path)
	for _, sess := range m.workspace.sessions {
		if filepath.Clean(sess.Cwd) != path || sess.Archived || sess.Status == status.Dead {
			continue
		}
		m.clearErr()
		if m.focusSession(sess.ID) {
			_, cmd := m.focusSelected()
			return cmd
		}
		return m.attachCmd(sess.ID)
	}
	toolName, _ := m.shellTool()
	width, height := m.paneTargetSize()
	m.clearErr()
	m.dispatchSpawn(uilaunch.Request{
		Kind:     uilaunch.Shell,
		ToolName: toolName,
		Name:     "wt-" + strings.Trim(nonNameChars.ReplaceAllString(stop.Branch, "-"), "-"),
		Dir:      stop.Path,
		Pane:     sessioncmd.PaneSize{Width: width, Height: height},
	})
	return m.nextEffectCmd()
}

// worktreeLegend is the footer's scope for a worktree row or its lane.
func (m *Model) worktreeLegend(stop overviewStop) legendSection {
	fold := "open lane"
	if m.workspace.overview.lanesOpen[stop.Topic] {
		fold = "fold lane"
	}
	if stop.Lane {
		title := "Worktrees"
		if strings.HasPrefix(stop.Key, "queued\x00") {
			title, fold = "Queued", strings.Replace(fold, "lane", "queue", 1)
		}
		return legendSection{Title: title, Pairs: [][2]string{
			{m.listGlyph(keybind.Open, keybind.Prompt), fold},
			{m.listGlyph(keybind.Up, keybind.Down), "row"}, {"[", "prev topic"}, {"]", "next topic"}, {"esc", "back"},
		}}
	}
	return legendSection{Title: "Worktree " + stop.Branch, Pairs: [][2]string{
		{m.listGlyph(keybind.Open), "open session"},
		{m.listGlyph(keybind.Attach), "show path"},
		{m.listGlyph(keybind.Review), "diff"},
		{m.listGlyph(keybind.Delete), "remove"},
		{m.listGlyph(keybind.Prompt), fold},
		{m.listGlyph(keybind.Up, keybind.Down), "row"}, {"[", "prev topic"}, {"]", "next topic"}, {"esc", "back"},
	}}
}

type worktreeGit struct{ drv *git.Driver }

func (g worktreeGit) List(root string) ([]worktrees.Entry, error) {
	listed, err := g.drv.Worktrees(root)
	if err != nil {
		return nil, err
	}
	out := make([]worktrees.Entry, len(listed))
	for i, wt := range listed {
		out[i] = worktrees.Entry{Path: wt.Root, Branch: wt.Branch}
	}
	return out, nil
}

func (g worktreeGit) Dirty(dir string) (bool, error) { return g.drv.Dirty(dir) }

func (g worktreeGit) Remove(root, path string) error { return g.drv.RemoveWorktree(root, path) }

func (s effectServices) worktreesServices() worktrees.Services {
	return worktrees.Services{Git: worktreeGit{s.gitDrv}}
}
