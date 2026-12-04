package ui

import (
	"cmp"
	"maps"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/YoanWai/agent-manager/internal/store"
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
	// repos are the checkouts of the repositories the factory manages, each
	// with the repository its .fractory.json names; one without a snapshot
	// reads as unknown.
	repos []prread.Checkout
	// now is the minute the read happened in, so a snapshot growing stale
	// redraws the rail without a new file.
	now time.Time
	// hidden are the URLs the owner hid, from state.db.
	hidden map[string]bool
	// hiddenAuthors are the authors the owner hid, by Project and login.
	hiddenAuthors map[authorKey]bool
}

type authorKey struct{ repo, login string }

func (s pullRequestsState) isHidden(repo string, pr pullrequests.PullRequest) bool {
	return s.hidden[pr.URL] || s.hiddenAuthors[authorKey{repo, pr.AuthorLogin}]
}

// checkedOut is whether path is a checkout of repo, by the repository the
// checkout's own .fractory.json names; two owners may share a repository name.
func (s pullRequestsState) checkedOut(repo, path string) bool {
	return path != "" && slices.ContainsFunc(s.repos, func(c prread.Checkout) bool {
		return c.Repo == repo && c.Path == path
	})
}

type pullRequestsLoadedMsg struct{ state pullRequestsState }

type pullRequestsTickMsg struct{}

type pullRequestCopiedMsg struct{ number int }

// pullRequestsLoadCmd reads the snapshots off the update path.
func pullRequestsLoadCmd(st *store.Store) tea.Cmd {
	return func() tea.Msg {
		snapshots := prread.Load(prread.Dir())
		return pullRequestsLoadedMsg{pullRequestsState{
			snapshots: snapshots,
			repos:     prread.ConfiguredRepos(),
			now:       time.Now().Truncate(time.Minute),
			hidden:    loadHiddenPullRequests(st, snapshots),

			hiddenAuthors: loadHiddenAuthors(st, snapshots),
		}}
	}
}

// loadHiddenPullRequests reads what the owner hid and drops from the store
// the pull requests that left the snapshot of their repository. A pull
// request whose repository has no snapshot is kept: Fractory not having
// looked says nothing about it.
func loadHiddenPullRequests(st *store.Store, snapshots []pullrequests.Snapshot) map[string]bool {
	urls, err := st.HiddenPullRequests()
	if err != nil {
		return nil
	}
	hidden := map[string]bool{}
	for _, url := range urls {
		hidden[url] = true
		for _, snapshot := range snapshots {
			if !strings.HasPrefix(url, "https://github.com/"+snapshot.Repo+"/") {
				continue
			}
			if !slices.ContainsFunc(snapshot.PullRequests, func(pr pullrequests.PullRequest) bool { return pr.URL == url }) {
				if st.ShowPullRequest(url) == nil {
					delete(hidden, url)
				}
			}
			break
		}
	}
	return hidden
}

// loadHiddenAuthors reads the authors the owner hid and drops those with no
// pull request left in their Project's snapshot. A Project without a
// snapshot keeps them.
func loadHiddenAuthors(st *store.Store, snapshots []pullrequests.Snapshot) map[authorKey]bool {
	authors, err := st.HiddenPullRequestAuthors()
	if err != nil {
		return nil
	}
	hidden := map[authorKey]bool{}
	for _, a := range authors {
		key := authorKey{a.Repo, a.Login}
		hidden[key] = true
		for _, snapshot := range snapshots {
			if snapshot.Repo != a.Repo {
				continue
			}
			if !slices.ContainsFunc(snapshot.PullRequests, func(pr pullrequests.PullRequest) bool { return pr.AuthorLogin == a.Login }) {
				if st.ShowPullRequestAuthor(a.Repo, a.Login) == nil {
					delete(hidden, key)
				}
			}
			break
		}
	}
	return hidden
}

// toggleAuthorHidden hides every pull request by login in repo, or shows
// them again, recording it at once like setPullRequestHidden.
func (m *Model) toggleAuthorHidden(repo, login string) tea.Cmd {
	hidden := maps.Clone(m.workspace.prs.hiddenAuthors)
	if hidden == nil {
		hidden = map[authorKey]bool{}
	}
	key := authorKey{repo, login}
	hide := !hidden[key]
	if hide {
		hidden[key] = true
	} else {
		delete(hidden, key)
	}
	m.workspace.prs.hiddenAuthors = hidden
	m.rebuildRows()
	st := m.services.store
	return func() tea.Msg {
		if hide {
			return pullRequestHiddenMsg{st.HidePullRequestAuthor(repo, login, time.Now())}
		}
		return pullRequestHiddenMsg{st.ShowPullRequestAuthor(repo, login)}
	}
}

// hiddenByAuthorNote words the Project line: how many pull requests are
// hidden through their author, and whose.
func hiddenByAuthorNote(counts map[string]int) string {
	if len(counts) == 0 {
		return ""
	}
	total := 0
	for _, n := range counts {
		total += n
	}
	logins := slices.Sorted(maps.Keys(counts))
	return strconv.Itoa(total) + " hidden by " + strings.Join(logins, ", ")
}

type pullRequestHiddenMsg struct{ err error }

// setPullRequestHidden records the choice at once so the rail follows the
// key, and writes it to state.db off the update path.
func (m *Model) setPullRequestHidden(url string, hide bool) tea.Cmd {
	hidden := maps.Clone(m.workspace.prs.hidden)
	if hidden == nil {
		hidden = map[string]bool{}
	}
	if hide {
		hidden[url] = true
	} else {
		delete(hidden, url)
	}
	m.workspace.prs.hidden = hidden
	m.rebuildRows()
	st := m.services.store
	return func() tea.Msg {
		if hide {
			return pullRequestHiddenMsg{st.HidePullRequest(url, time.Now())}
		}
		return pullRequestHiddenMsg{st.ShowPullRequest(url)}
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
		return routed(m, pullRequestsLoadCmd(m.services.store))
	case pullRequestHiddenMsg:
		if msg.err != nil {
			m.reportErr("could not save the hidden pull request: " + msg.err.Error())
		}
		return routed(m, nil)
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
		known[snapshot.Repo] = true
		stale := pullrequests.Stale(snapshot, now)
		project := uirail.PRProject{Name: snapshot.Repo, Stale: stale, Age: pullrequests.Age(snapshot, now)}
		byAuthor := map[string]int{}
		for _, pr := range snapshot.PullRequests {
			row := uirail.PullRequest{Hidden: state.isHidden(snapshot.Repo, pr), URL: pr.URL, Number: pr.Number, Title: pr.Title, Mark: pullrequests.MarkOf(pr), Stale: stale}
			if !pr.UpdatedAt.IsZero() {
				row.Age = pullrequests.Since(pr.UpdatedAt, now)
			}
			if !pr.OwnerIsAuthor {
				row.Author = pr.AuthorLogin
			}
			if state.hiddenAuthors[authorKey{snapshot.Repo, pr.AuthorLogin}] {
				row.AuthorHidden = true
				byAuthor[pr.AuthorLogin]++
			}
			for _, sess := range m.workspace.sessions {
				onBranch := sess.WorktreeBranch == pr.HeadBranch && state.checkedOut(snapshot.Repo, sess.WorktreeRepo)
				if !sess.Archived && (onBranch || m.workspace.prSessions[sess.ID] == pr.URL) {
					row.Children = append(row.Children, uirail.PRChild{ID: sess.ID, Name: m.displayName(sess), Status: sess.Status})
				}
			}
			for _, ticket := range tickets {
				if run := ticket.Latest(); run.Branch == pr.HeadBranch && state.checkedOut(snapshot.Repo, run.RepoPath) {
					row.Children = append(row.Children, uirail.PRChild{Run: true, ID: run.ID, Name: cmp.Or(run.RunTitle(), run.TicketRef), Status: run.Status})
				}
			}
			project.PullRequests = append(project.PullRequests, row)
		}
		project.HiddenNote = hiddenByAuthorNote(byAuthor)
		slices.SortStableFunc(project.PullRequests, func(a, b uirail.PullRequest) int {
			return cmp.Or(cmp.Compare(a.Mark, b.Mark), cmp.Compare(b.Number, a.Number))
		})
		out = append(out, project)
	}
	slices.SortFunc(out, func(a, b uirail.PRProject) int { return cmp.Compare(a.Name, b.Name) })
	for _, repo := range state.repos {
		if name := cmp.Or(repo.Repo, filepath.Base(repo.Path)); !known[name] {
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
// through; space, ↵ and a double click on a pull request open the card that
// starts an agent on it; ↵ on a Session or Run under it moves to its own row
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
	case uirail.Prompt:
		if intent.Target.Kind == uirail.PullRequestRow || intent.Target.Kind == uirail.PRChildRow {
			return m.openPullRequestCard(), true
		}
		return nil, true
	case uirail.Focus, uirail.Attach:
		if intent.Target.Kind == uirail.PullRequestRow {
			if child, ok := m.pullRequestFirstChild(intent.Target); ok {
				m.focusPullRequestChild(&uirail.Intent{Target: uirail.Selection{Child: child}})
				return nil, true
			}
			return m.openPullRequestCard(), true
		}
		if intent.Target.Kind == uirail.PRChildRow && m.focusPullRequestChild(intent) {
			return nil, false
		}
		return nil, true
	}
	if intent.Kind == uirail.ToggleAuthor && intent.Target.Kind == uirail.PullRequestRow {
		if _, pr, ok := m.pullRequestSelection(); ok && pr.AuthorLogin != "" {
			return m.toggleAuthorHidden(intent.Target.Project, pr.AuthorLogin), true
		}
		return nil, true
	}
	if intent.Target.Kind == uirail.PullRequestRow && (intent.Kind == uirail.Archive || intent.Kind == uirail.Restore) {
		return m.setPullRequestHidden(intent.Target.PullRequest, intent.Kind == uirail.Archive), true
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

// pullRequestFirstChild is the key of the first Session or Run on the pull
// request's branch, as the rail lists it.
func (m *Model) pullRequestFirstChild(target uirail.Selection) (string, bool) {
	for _, project := range m.railPullRequests() {
		if project.Name != target.Project {
			continue
		}
		for _, pr := range project.PullRequests {
			if pr.URL == target.PullRequest && len(pr.Children) > 0 {
				return pr.Children[0].Key(), true
			}
		}
	}
	return "", false
}
