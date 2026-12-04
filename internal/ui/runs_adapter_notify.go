package ui

import (
	"cmp"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/YoanWai/agent-manager/internal/notify"
	"github.com/YoanWai/agent-manager/internal/ui/runs"
	uisettings "github.com/YoanWai/agent-manager/internal/ui/settings"
)

// runAlerts remembers each Ticket's Stage at the last load, so a banner fires
// only on a change between two loads. The first load only sets the baseline.
type runAlerts struct {
	stages map[string]runs.Stage
}

// noteRunAlerts raises one banner per Ticket that moved into Needs you or
// Failed since the last load. A Recovery Run is Running, so a recovering
// Ticket raises nothing until its recovery is spent.
func (m *Model) runAlertEvents() []notify.Event {
	state := &m.workspace.runAlerts
	next := map[string]runs.Stage{}
	var events []notify.Event
	for _, ticket := range m.runTickets() {
		run := ticket.Latest()
		stage := m.ticketStage(ticket)
		key := runStateKey(run)
		next[key] = stage
		if state.stages == nil || state.stages[key] == stage {
			continue
		}
		kind := notify.Waiting
		switch stage {
		case runs.StageNeedsYou:
		case runs.StageFailed:
			kind = notify.Errored
		default:
			continue
		}
		events = append(events, notify.Event{ID: run.ID, Session: cmp.Or(run.RunTitle(), run.TicketRef), Kind: kind, Dir: run.RepoPath, Branch: run.Branch})
	}
	state.stages = next
	return events
}

// noteRunAlerts delivers those banners off the update path, unless the
// notifications setting is off.
func (m *Model) noteRunAlerts() tea.Cmd {
	events := m.runAlertEvents()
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
