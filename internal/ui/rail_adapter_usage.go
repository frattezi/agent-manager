package ui

import (
	"sort"
	"time"

	"github.com/YoanWai/agent-manager/internal/status"
	"github.com/YoanWai/agent-manager/internal/store"
	"github.com/YoanWai/agent-manager/internal/ui/rail"
	"github.com/YoanWai/agent-manager/internal/usage"
)

// railUsage is each Login's Usage Windows for the AI usage section. A Login
// no session of runs shows its last Reading aged in place.
func (m *Model) railUsage() []rail.UsageLogin {
	if m.prefs.fullLayout {
		return nil
	}
	now := time.Now()
	if m.services.now != nil {
		now = m.services.now()
	}
	return m.usageLogins(now)
}

// usageLogins is every Login's Usage Windows, the rail's blocks and the
// card's rows alike.
func (m *Model) usageLogins(now time.Time) []rail.UsageLogin {
	if m.prefs.hideUsage || len(m.workspace.usageReadings) == 0 && len(m.workspace.sessionUsage) == 0 && len(m.workspace.opencodeUsage) == 0 {
		return nil
	}
	running := map[string]bool{}
	for _, sess := range m.workspace.sessions {
		if !sess.Archived && sess.Status != status.Dead {
			running[usage.Login(sess.Tool, sess.Environment)] = true
		}
	}
	sessions := make([]store.SessionUsage, 0, len(m.workspace.sessionUsage))
	for _, u := range m.workspace.sessionUsage {
		sessions = append(sessions, u)
	}
	today := todayCosts(sessions, now)
	var logins []rail.UsageLogin
	var read time.Time
	for _, reading := range m.workspace.usageReadings {
		if len(logins) == 0 || logins[len(logins)-1].Label != reading.Login {
			logins = append(logins, rail.UsageLogin{Label: reading.Login, Aged: !running[reading.Login]})
			read = time.Time{}
		}
		last := &logins[len(logins)-1]
		last.Windows = append(last.Windows, rail.UsageWindow{Label: usage.WindowLabel(reading.Window), Percent: reading.UsedPercent, Reset: usage.ResetLabel(reading.ResetsAt, now)})
		if reading.ReadAt.After(read) {
			read = reading.ReadAt
			last.Age = usage.AgeLabel(read, now)
		}
	}
	logins = withTodayOnly(logins, today, running)
	for i := range logins {
		if cost, ok := today[logins[i].Label]; ok {
			logins[i].Today = usage.CostLabel(cost)
		}
	}
	logins = append(logins, m.opencodeLogins(now, running)...)
	sort.SliceStable(logins, func(i, j int) bool { return logins[i].Label < logins[j].Label })
	return logins
}

// loginLimits is each Login's fullest Usage Window at or past the waiting
// threshold, for the trailing mark on its Claude session rows.
type loginLimits map[string]float64

func (m *Model) loginLimits() loginLimits {
	if m.prefs.hideUsage {
		return nil
	}
	limits := loginLimits{}
	for _, reading := range m.workspace.usageReadings {
		if reading.UsedPercent >= rail.UsageWaitingFrom && reading.UsedPercent > limits[reading.Login] {
			limits[reading.Login] = reading.UsedPercent
		}
	}
	return limits
}

// of is the mark for a live Claude session; any other row has none.
func (l loginLimits) of(sess store.Session) float64 {
	if sess.Tool != "claude" || sess.Archived || sess.Status == status.Dead {
		return 0
	}
	return l[usage.Login(sess.Tool, sess.Environment)]
}
