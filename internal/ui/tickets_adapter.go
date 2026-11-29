package ui

import (
	"reflect"
	"time"

	"github.com/YoanWai/agent-manager/internal/ui/tickets"
	ticketsread "github.com/YoanWai/agent-manager/internal/ui/tickets/read"
	tea "github.com/charmbracelet/bubbletea"
)

const ticketsPollInterval = 2 * time.Second

// ticketsState is Fractory's Ticket Snapshots as last read. They are read-only
// here: Fractory writes them, and the Runs Overview draws their stage counts.
type ticketsState struct {
	snapshots []tickets.Snapshot
	// now is the minute the read happened in, so a snapshot growing old
	// redraws the Overview without a new file.
	now time.Time
}

type ticketsLoadedMsg struct{ state ticketsState }

type ticketsTickMsg struct{}

// ticketsLoadCmd reads the snapshots off the update path. A document that does
// not parse leaves its Project's board unknown, never zero.
func ticketsLoadCmd() tea.Cmd {
	return func() tea.Msg {
		snapshots, _ := ticketsread.Load(ticketsread.Dir())
		return ticketsLoadedMsg{ticketsState{snapshots: snapshots, now: time.Now().Truncate(time.Minute)}}
	}
}

func (m *Model) routeTicketsMsg(msg tea.Msg) (tea.Model, tea.Cmd, bool) {
	switch msg := msg.(type) {
	case ticketsLoadedMsg:
		if !reflect.DeepEqual(m.workspace.tickets, msg.state) {
			m.workspace.tickets = msg.state
			m.workspace.overview.cache.valid = false
		}
		return routed(m, tea.Tick(ticketsPollInterval, func(time.Time) tea.Msg { return ticketsTickMsg{} }))
	case ticketsTickMsg:
		return routed(m, ticketsLoadCmd())
	}
	return nil, nil, false
}
