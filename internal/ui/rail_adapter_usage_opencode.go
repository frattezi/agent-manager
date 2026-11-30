package ui

import (
	"strconv"
	"time"

	"github.com/YoanWai/agent-manager/internal/ui/rail"
	"github.com/YoanWai/agent-manager/internal/usage"
	tea "github.com/charmbracelet/bubbletea"
)

// opencodeLogin is one OpenCode Login's day total as the last ask left it.
// A failed ask keeps the last total and says why.
type opencodeLogin struct {
	environment string
	totals      usage.Totals
	read        time.Time
	have        bool
	err         string
	loading     bool
	checkedAt   time.Time
}

// opencodeStatsMsg is one Login's answer from `opencode stats`.
type opencodeStatsMsg struct {
	login  string
	days   int
	totals usage.Totals
	err    error
	at     time.Time
}

// The kept total is asked again on the cadence the model catalogs use: after
// ten minutes, and sooner after a failure.
const (
	opencodeRecheck = 10 * time.Minute
	opencodeRetry   = 30 * time.Second
)

// due says whether the Login is asked again now, and marks it loading when so.
func (state *opencodeLogin) due(now time.Time) bool {
	recheck := opencodeRecheck
	if state.err != "" {
		recheck = opencodeRetry
	}
	if state.loading || !state.checkedAt.IsZero() && now.Sub(state.checkedAt) < recheck {
		return false
	}
	state.loading = true
	return true
}

// opencodeUsageCmd asks for the day total of every Login an OpenCode session
// has run under that is due, off the update path.
func (m *Model) opencodeUsageCmd(now time.Time) tea.Cmd {
	if m.prefs.hideUsage || m.prefs.fullLayout {
		return nil
	}
	if m.workspace.opencodeUsage == nil {
		m.workspace.opencodeUsage = map[string]*opencodeLogin{}
	}
	var cmds []tea.Cmd
	for _, sess := range m.workspace.sessions {
		if sess.Tool != "opencode" {
			continue
		}
		login := usage.Login(sess.Tool, sess.Environment)
		state := m.workspace.opencodeUsage[login]
		if state == nil {
			state = &opencodeLogin{environment: sess.Environment}
			m.workspace.opencodeUsage[login] = state
		}
		if state.due(now) {
			cmds = append(cmds, m.opencodeStatsCmd(login, sess.Environment, 0))
		}
	}
	return tea.Batch(cmds...)
}

func (m *Model) opencodeStatsCmd(login, environment string, days int) tea.Cmd {
	st, stats := m.services.store, m.services.opencodeStats
	if stats == nil {
		stats = usage.OpencodeStatsDays
	}
	return func() tea.Msg {
		vars, err := st.LaunchEnv(environment)
		var totals usage.Totals
		if err == nil {
			totals, err = stats(vars, days)
		}
		return opencodeStatsMsg{login: login, days: days, totals: totals, err: err, at: time.Now()}
	}
}

func (m *Model) routeOpencodeUsageMsg(msg tea.Msg) (tea.Model, tea.Cmd, bool) {
	got, ok := msg.(opencodeStatsMsg)
	if !ok {
		return nil, nil, false
	}
	if state := m.opencodeState(got.login, got.days); state != nil {
		state.loading, state.checkedAt, state.err = false, got.at, ""
		if got.err != nil {
			state.err = got.err.Error()
		} else {
			state.totals, state.read, state.have = got.totals, got.at, true
		}
		m.rebuildRows()
	}
	return routed(m, nil)
}

// opencodeLogins are the OpenCode blocks of the AI usage section: no windows,
// since no documented interface gives OpenCode's limits, and the day total.
func (m *Model) opencodeLogins(now time.Time, running map[string]bool) []rail.UsageLogin {
	var logins []rail.UsageLogin
	for label, state := range m.workspace.opencodeUsage {
		if !state.have && state.err == "" {
			continue
		}
		login := rail.UsageLogin{Label: label, Aged: !running[label], Limits: "limits not supported", Unavailable: state.err}
		if state.have {
			login.Today = usage.CostLabel(state.totals.CostUSD)
			if state.err != "" {
				login.TodayAge = usage.AgeLabel(state.read, now)
			}
		}
		logins = append(logins, login)
	}
	return logins
}

// opencodeState is the Login's kept total over days: today's lives with the
// rail's, any other window with the card's.
func (m *Model) opencodeState(login string, days int) *opencodeLogin {
	if days == 0 {
		return m.workspace.opencodeUsage[login]
	}
	return m.workspace.opencodeCard[opencodeCardKey(login, days)]
}

func opencodeCardKey(login string, days int) string { return login + "|" + strconv.Itoa(days) }
