package ui

import (
	"fmt"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/YoanWai/agent-manager/internal/notify"
	"github.com/YoanWai/agent-manager/internal/ui/rail"
	uisettings "github.com/YoanWai/agent-manager/internal/ui/settings"
)

// usageAlerts remembers how full each Login's fullest live Usage Window was
// at the last load, so a banner fires only on a crossing between two loads.
// The first load only sets the baseline.
type usageAlerts struct {
	levels map[string]int
}

// usageAlertEvents raises one banner per Login whose fullest window moved up
// past 80% or past 100% since the last load. Falling back raises nothing.
func (m *Model) usageAlertEvents(now time.Time) []notify.Event {
	state := &m.workspace.usageAlerts
	next := map[string]int{}
	var events []notify.Event
	for _, login := range m.usageLogins(now) {
		if login.Aged {
			continue
		}
		var percent float64
		for _, w := range login.Windows {
			percent = max(percent, w.Percent)
		}
		level := rail.UsageLevel(percent)
		next[login.Label] = level
		if state.levels == nil || level <= state.levels[login.Label] {
			continue
		}
		kind := notify.Waiting
		if level == 2 {
			kind = notify.Errored
		}
		events = append(events, notify.Event{
			ID:      fmt.Sprintf("usage:%s:%d", login.Label, level),
			Session: login.Label,
			Kind:    kind,
			Text:    fmt.Sprintf("%.0f%% of a usage limit", percent),
		})
	}
	state.levels = next
	return events
}

// noteUsageAlerts delivers those banners off the update path, unless the
// notifications setting is off.
func (m *Model) noteUsageAlerts(now time.Time) tea.Cmd {
	events := m.usageAlertEvents(now)
	if len(events) == 0 {
		return nil
	}
	st := m.services.store
	return func() tea.Msg {
		if chosen, err := st.Setting(uisettings.NotificationsSetting); err == nil && chosen == "off" {
			return nil
		}
		for _, event := range events {
			postNotification(event)
		}
		return nil
	}
}
