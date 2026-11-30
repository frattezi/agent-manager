package ui

import (
	"path/filepath"

	"github.com/YoanWai/agent-manager/internal/ui/pullrequests"
	prcard "github.com/YoanWai/agent-manager/internal/ui/pullrequests/card"
	uipersist "github.com/YoanWai/agent-manager/internal/ui/settings/persist"
	uilaunch "github.com/YoanWai/agent-manager/internal/ui/spawn/launch"
	uitheme "github.com/YoanWai/agent-manager/internal/ui/theme"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// pullRequestDir is the checkout of the Project the factory manages under
// that name, or "" when the config names none.
func (m *Model) pullRequestDir(snapshot pullrequests.Snapshot) string {
	for _, repo := range m.workspace.prs.repos {
		if filepath.Base(repo) == snapshot.Name() {
			return repo
		}
	}
	return ""
}

// openPullRequestCard opens the card over the pull request under the cursor:
// the Saved Prompts that carry {pr}, read off the update path.
func (m *Model) openPullRequestCard() tea.Cmd {
	snapshot, pr, ok := m.pullRequestSelection()
	if !ok {
		return nil
	}
	tools, index := m.cachedDefaultToolSelection()
	if len(tools) == 0 {
		m.reportErr("no CLIs enabled: open settings (s), then CLIs, to turn some on")
		return nil
	}
	tool := tools[index]
	if m.services.cfg.Tools[tool].Shell {
		m.reportErr(tool + " opens a shell, not an agent: pick an agent CLI in settings")
		return nil
	}
	dir := m.pullRequestDir(snapshot)
	if dir == "" {
		m.reportErr(snapshot.Repo + " is not a repository Fractory manages on this machine")
		return nil
	}
	place := "project directory, no worktree"
	if pr.OwnerIsAuthor {
		place = "worktree on " + pr.HeadBranch
	}
	m.clearErr()
	m.gens.dialog++
	target := prcard.Target{Number: pr.Number, URL: pr.URL, Tool: tool, Place: place, Group: "root"}
	m.push(prcard.New(pullRequestCardRoot{m, snapshot, pr, dir}, target, int(m.gens.dialog)))
	return uipersist.SavedCmd(m.services.store, uipersist.SavedForPullRequest, uint64(m.gens.dialog), 0)
}

func (m *Model) loadPullRequestSaved(msg uipersist.SavedMsg) {
	card, ok := surfaceOf[*prcard.Surface](m)
	if !ok || uint64(card.Gen()) != msg.Gen {
		return
	}
	rows := make([]prcard.Prompt, len(msg.Rows))
	for i, row := range msg.Rows {
		rows[i] = prcard.Prompt{Name: row.Name, Text: row.Instructions}
	}
	card.Load(rows, msg.Err)
}

// pullRequestCardRoot is the root as the card reaches it, with the pull
// request and the checkout it was opened on.
type pullRequestCardRoot struct {
	*Model
	snapshot pullrequests.Snapshot
	pr       pullrequests.PullRequest
	dir      string
}

func (r pullRequestCardRoot) Paint(title, body string, hints [][2]string) string {
	return r.CardSized(r.cardWidth(), title, body, hints)
}

func (r pullRequestCardRoot) InnerWidth() int { return r.cardWidth() - 8 }

func (r pullRequestCardRoot) Styles() prcard.Styles {
	return prcard.Styles{
		Label: uitheme.LabelStyle(), Value: uitheme.ValueStyle(), Muted: uitheme.MutedStyle(), Warn: uitheme.WarnStyle(),
		Selected: lipgloss.NewStyle().Foreground(uitheme.ColorAccent2()).Bold(true),
		Marker:   r.glyphs().SelectionGlyph,
	}
}

// Send spawns a Session through the one spawn path, on the effect lane. The
// owner's own pull request gets a worktree that checks out its head branch;
// anyone else's is read in the Project's directory, which creates nothing to
// clean up.
func (r pullRequestCardRoot) Send(prompt prcard.Prompt, text string) tea.Cmd {
	card, ok := surfaceOf[*prcard.Surface](r.Model)
	if !ok {
		return nil
	}
	r.Pop()
	tools, index := r.cachedDefaultToolSelection()
	if len(tools) == 0 {
		return nil
	}
	defaults := r.spawnDefaults("")
	request := uilaunch.Request{
		Kind:        uilaunch.PullRequest,
		ToolName:    tools[index],
		Name:        card.Target().SessionName(prompt),
		Prompt:      text,
		Pane:        defaults.Pane,
		Base:        defaults.Base,
		Environment: defaults.Env,
		RawDir:      r.dir,
		PullRequest: r.pr.URL,
	}
	if r.pr.OwnerIsAuthor {
		request.WantWorktree, request.Branch = true, r.pr.HeadBranch
	}
	r.dispatchSpawn(request)
	return r.nextEffectCmd()
}
