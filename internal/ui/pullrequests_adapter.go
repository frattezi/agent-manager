package ui

import (
	"cmp"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"time"

	"github.com/YoanWai/agent-manager/internal/ui/pullrequests"
	prread "github.com/YoanWai/agent-manager/internal/ui/pullrequests/read"
	uirail "github.com/YoanWai/agent-manager/internal/ui/rail"
	tea "github.com/charmbracelet/bubbletea"
)

const pullRequestsPollInterval = 2 * time.Second

// pullRequestsState is Fractory's Pull Request Snapshots as last read. They
// are read-only here: Fractory writes them, and the rail only lists them.
type pullRequestsState struct {
	snapshots []pullrequests.Snapshot
	// repos are the paths of the repositories the factory manages; one
	// without a snapshot reads as unknown.
	repos []string
	// now is the minute the read happened in, so a snapshot growing stale
	// redraws the rail without a new file.
	now time.Time
}

type pullRequestsLoadedMsg struct{ state pullRequestsState }

type pullRequestsTickMsg struct{}

type pullRequestCopiedMsg struct{ number int }

// pullRequestsLoadCmd reads the snapshots off the update path.
func pullRequestsLoadCmd() tea.Cmd {
	return func() tea.Msg {
		return pullRequestsLoadedMsg{pullRequestsState{
			snapshots: prread.Load(prread.Dir()),
			repos:     prread.ConfiguredRepos(),
			now:       time.Now().Truncate(time.Minute),
		}}
	}
}

func (m *Model) routePullRequestsMsg(msg tea.Msg) (tea.Model, tea.Cmd, bool) {
	switch msg := msg.(type) {
	case pullRequestsLoadedMsg:
		if !reflect.DeepEqual(m.workspace.prs, msg.state) {
			m.workspace.prs = msg.state
			m.rebuildRows()
		}
		return routed(m, tea.Tick(pullRequestsPollInterval, func(time.Time) tea.Msg { return pullRequestsTickMsg{} }))
	case pullRequestCopiedMsg:
		m.reportDone("copied the URL of pull request #" + strconv.Itoa(msg.number))
		return routed(m, nil)
	case pullRequestsTickMsg:
		return routed(m, pullRequestsLoadCmd())
	}
	return nil, nil, false
}

// railPullRequests is one Project per snapshot, and one more for each
// configured repository no snapshot names. Each carries its pull requests,
// most urgent first, with the Sessions and Runs on their head branches.
func (m *Model) railPullRequests() []uirail.PRProject {
	state := m.workspace.prs
	if len(state.snapshots) == 0 {
		return nil
	}
	now := state.now
	if now.IsZero() {
		now = time.Now()
	}
	tickets := m.runTickets()
	var out []uirail.PRProject
	known := map[string]bool{}
	for _, snapshot := range state.snapshots {
		known[snapshot.Name()] = true
		stale := pullrequests.Stale(snapshot, now)
		project := uirail.PRProject{Name: snapshot.Repo, Stale: stale, Age: pullrequests.Age(snapshot, now)}
		for _, pr := range snapshot.PullRequests {
			row := uirail.PullRequest{URL: pr.URL, Number: pr.Number, Title: pr.Title, Mark: pullrequests.MarkOf(pr), Stale: stale}
			if !pr.OwnerIsAuthor {
				row.Author = pr.AuthorLogin
			}
			for _, sess := range m.workspace.sessions {
				if !sess.Archived && sess.WorktreeBranch == pr.HeadBranch && filepath.Base(sess.WorktreeRepo) == snapshot.Name() {
					row.Children = append(row.Children, uirail.PRChild{ID: sess.ID, Name: m.displayName(sess), Status: sess.Status})
				}
			}
			for _, ticket := range tickets {
				if run := ticket.Latest(); run.Branch == pr.HeadBranch && run.Project() == snapshot.Name() {
					row.Children = append(row.Children, uirail.PRChild{Run: true, ID: run.ID, Name: cmp.Or(run.RunTitle(), run.TicketRef), Status: run.Status})
				}
			}
			project.PullRequests = append(project.PullRequests, row)
		}
		slices.SortStableFunc(project.PullRequests, func(a, b uirail.PullRequest) int {
			return cmp.Or(cmp.Compare(a.Mark, b.Mark), cmp.Compare(b.Number, a.Number))
		})
		out = append(out, project)
	}
	slices.SortFunc(out, func(a, b uirail.PRProject) int { return cmp.Compare(a.Name, b.Name) })
	for _, repo := range state.repos {
		if name := filepath.Base(repo); !known[name] {
			known[name] = true
			out = append(out, uirail.PRProject{Name: name, Unknown: true})
		}
	}
	return out
}

// pullRequestSelection finds the snapshot and the pull request a selection
// on a pull request row, or a Session or Run under it, names.
func (m *Model) pullRequestSelection() (pullrequests.Snapshot, pullrequests.PullRequest, bool) {
	selection, ok := m.rail.Selected()
	if !ok || (selection.Kind != uirail.PullRequestRow && selection.Kind != uirail.PRChildRow) {
		return pullrequests.Snapshot{}, pullrequests.PullRequest{}, false
	}
	for _, snapshot := range m.workspace.prs.snapshots {
		if snapshot.Repo != selection.Project {
			continue
		}
		for _, pr := range snapshot.PullRequests {
			if pr.URL == selection.PullRequest {
				return snapshot, pr, true
			}
		}
	}
	return pullrequests.Snapshot{}, pullrequests.PullRequest{}, false
}

// pullRequestIntent runs a rail intent aimed at the Pull Requests section and
// reports whether it took it. The keys that reach the whole workspace pass
// through; ↵ on a Session or Run under a pull request moves to its own row
// and carries on from there; the rest do nothing, since the section is read
// only.
func (m *Model) pullRequestIntent(intent *uirail.Intent) (tea.Cmd, bool) {
	switch intent.Target.Kind {
	case uirail.PullRequestsRow, uirail.PRProjectRow, uirail.PullRequestRow, uirail.PRChildRow:
	default:
		return nil, false
	}
	switch intent.Kind {
	case uirail.Quit, uirail.OpenSettings, uirail.Resize, uirail.OpenMessages, uirail.OpenHelp, uirail.NewSession, uirail.NewGroup, uirail.NewConnection:
		return nil, false
	case uirail.OpenEditor, uirail.CopyReply:
		if intent.Target.Kind != uirail.PullRequestRow {
			break
		}
		_, pr, ok := m.pullRequestSelection()
		if !ok {
			return nil, true
		}
		if intent.Kind == uirail.OpenEditor {
			return openLink(pr.URL), true
		}
		return func() tea.Msg {
			if err := copyBrowserURL(pr.URL); err != nil {
				return errMsg{err}
			}
			return pullRequestCopiedMsg{number: pr.Number}
		}, true
	case uirail.Focus, uirail.Attach:
		if intent.Target.Kind == uirail.PRChildRow && m.focusPullRequestChild(intent) {
			return nil, false
		}
		return nil, true
	}
	m.reportErr("Pull Requests are read-only: Fractory owns them")
	return nil, true
}

// focusPullRequestChild moves the cursor to the Session or Run row the child
// stands for and aims the intent at it.
func (m *Model) focusPullRequestChild(intent *uirail.Intent) bool {
	var target uirail.Selection
	switch id := intent.Target.Child[2:]; intent.Target.Child[0] {
	case 'r':
		target = uirail.Selection{Kind: uirail.RunRow, Run: id}
	default:
		sess, ok := m.sessionByID(id)
		if !ok {
			return false
		}
		target = uirail.Selection{Kind: uirail.SessionRow, SessionID: id, Group: sess.Group}
	}
	if !m.rail.Focus(target) {
		return false
	}
	intent.Target = target
	return true
}
