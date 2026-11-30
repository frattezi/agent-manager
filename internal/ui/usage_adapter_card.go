package ui

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/YoanWai/agent-manager/internal/ui/rail"
	uiusage "github.com/YoanWai/agent-manager/internal/ui/usage"
	"github.com/YoanWai/agent-manager/internal/usage"
	tea "github.com/charmbracelet/bubbletea"
)

// usageCardRows is every Login with its Usage Windows and its totals over win.
func (m *Model) usageCardRows(win uiusage.Window, now time.Time) []uiusage.Row {
	var rows []uiusage.Row
	logins := m.usageLogins(now)
	have := map[string]bool{}
	for _, login := range logins {
		have[login.Label] = true
	}
	for _, sess := range m.workspace.sessions {
		if label := usage.Login(sess.Tool, sess.Environment); sess.Tool == "opencode" && !have[label] {
			have[label] = true
			logins = append(logins, rail.UsageLogin{Label: label, Limits: "limits not supported"})
		}
	}
	sort.SliceStable(logins, func(i, j int) bool { return logins[i].Label < logins[j].Label })
	for _, login := range logins {
		row := uiusage.Row{Label: login.Label, Limits: login.Limits, Unavailable: login.Unavailable}
		for _, w := range login.Windows {
			text := fmt.Sprintf("%-3s %3.0f%%", w.Label, w.Percent)
			if login.Aged {
				text += " · " + login.Age
			} else {
				text += " ↻" + w.Reset
			}
			row.Windows = append(row.Windows, text)
		}
		if login.Label == "opencode" || strings.HasPrefix(login.Label, "opencode@") {
			row.Totals, row.Unavailable = opencodeTotals(m.opencodeState(login.Label, win.Days))
		} else {
			row.Totals = m.claudeTotals(login, win, now)
		}
		rows = append(rows, row)
	}
	return rows
}

// claudeTotals sums the sessions this manager recorded for the Login within
// win. A session whose transcript gave no tokens adds its cost only, and the
// total says so.
func (m *Model) claudeTotals(login rail.UsageLogin, win uiusage.Window, now time.Time) string {
	var tokens int64
	var cost float64
	var sessions, unknown int
	for _, u := range m.workspace.sessionUsage {
		if u.Login != login.Label || win.Span > 0 && u.ReadAt.Before(now.Add(-win.Span)) {
			continue
		}
		sessions++
		cost += u.CostUSD
		if u.Tokens < 0 {
			unknown++
		} else {
			tokens += u.Tokens
		}
	}
	switch {
	case sessions == 0:
		return "no sessions in this window"
	case unknown == sessions:
		return "tokens unavailable · " + usage.CostLabel(cost)
	case unknown > 0:
		return usage.TokenLabel(tokens) + "+ tokens · " + usage.CostLabel(cost)
	}
	return usage.TokenLabel(tokens) + " tokens · " + usage.CostLabel(cost)
}

// opencodeTotals is an OpenCode Login's answer for the window: its totals,
// loading, or why it failed. A failed ask keeps the last totals.
func opencodeTotals(state *opencodeLogin) (totals, unavailable string) {
	switch {
	case state == nil || !state.have && state.err == "":
		return "loading…", ""
	case !state.have:
		return "", state.err
	}
	return usage.TokenLabel(state.totals.Tokens) + " tokens · " + usage.CostLabel(state.totals.CostUSD), state.err
}

// opencodeCardCmd asks for the card window's total of every OpenCode Login
// that is due, off the update path. Today's window is the rail's own.
func (m *Model) opencodeCardCmd(win uiusage.Window, now time.Time) tea.Cmd {
	if m.workspace.opencodeCard == nil {
		m.workspace.opencodeCard = map[string]*opencodeLogin{}
	}
	var cmds []tea.Cmd
	for _, sess := range m.workspace.sessions {
		if sess.Tool != "opencode" {
			continue
		}
		login := usage.Login(sess.Tool, sess.Environment)
		key := opencodeCardKey(login, win.Days)
		state := m.workspace.opencodeCard[key]
		if state == nil {
			state = &opencodeLogin{environment: sess.Environment}
			m.workspace.opencodeCard[key] = state
		}
		if state.due(now) {
			cmds = append(cmds, m.opencodeStatsCmd(login, sess.Environment, win.Days))
		}
	}
	return tea.Batch(cmds...)
}
