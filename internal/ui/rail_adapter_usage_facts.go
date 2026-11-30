package ui

import (
	"sort"
	"time"

	"github.com/YoanWai/agent-manager/internal/store"
	"github.com/YoanWai/agent-manager/internal/ui/rail"
	"github.com/YoanWai/agent-manager/internal/usage"
)

// sessionUsageFacts is a Claude row's trailing facts: its cost and tokens.
// Tokens the transcript could not give read "tokens unavailable", never zero.
func (m *Model) sessionUsageFacts(sess store.Session) string {
	u, ok := m.workspace.sessionUsage[sess.ID]
	if !ok || m.prefs.hideUsage {
		return ""
	}
	tokens := "tokens unavailable"
	if u.Tokens >= 0 {
		tokens = usage.TokenLabel(u.Tokens)
	}
	return usage.CostLabel(u.CostUSD) + " · " + tokens
}

// todayCosts sums each Login's session costs recorded on now's calendar day.
func todayCosts(sessions []store.SessionUsage, now time.Time) map[string]float64 {
	y, mo, d := now.Date()
	start := time.Date(y, mo, d, 0, 0, 0, 0, now.Location())
	totals := map[string]float64{}
	for _, u := range sessions {
		if !u.ReadAt.Before(start) {
			totals[u.Login] += u.CostUSD
		}
	}
	return totals
}

// withTodayOnly adds a block for each Login that has cost recorded today but
// no Usage Window, so a plan without rate limits still shows its spend.
func withTodayOnly(logins []rail.UsageLogin, today map[string]float64, running map[string]bool) []rail.UsageLogin {
	have := map[string]bool{}
	for _, l := range logins {
		have[l.Label] = true
	}
	for login := range today {
		if !have[login] {
			logins = append(logins, rail.UsageLogin{Label: login, Aged: !running[login]})
		}
	}
	sort.SliceStable(logins, func(i, j int) bool { return logins[i].Label < logins[j].Label })
	return logins
}
