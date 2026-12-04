package ui

import (
	"strconv"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/YoanWai/agent-manager/internal/notify"
	"github.com/YoanWai/agent-manager/internal/ui/pullrequests"
	uisettings "github.com/YoanWai/agent-manager/internal/ui/settings"
)

// attentionAlerts remembers, at the last look, each pull request's Mark, each
// Automation's last firing status and which Sessions asked through an Agent
// Surface, so a banner fires only on a change between two looks. The first
// look only sets the baseline.
type attentionAlerts struct {
	seen   bool
	marks  map[string]pullrequests.Mark
	last   map[string]string
	asking map[string]bool
}

// attentionAlertEvents raises one banner per pull request that newly fails or
// conflicts (none for a hidden one), per Automation whose last firing newly
// failed, and per Session that newly asks through an Agent Surface.
func (m *Model) attentionAlertEvents() []notify.Event {
	state := &m.workspace.attentionAlerts
	next := attentionAlerts{seen: true, marks: map[string]pullrequests.Mark{}, last: map[string]string{}, asking: map[string]bool{}}
	var events []notify.Event
	for _, project := range m.railPullRequests() {
		for _, pr := range project.PullRequests {
			next.marks[pr.URL] = pr.Mark
			previous, known := state.marks[pr.URL]
			if !state.seen || pr.Hidden || pr.AuthorHidden || (known && previous == pr.Mark) {
				continue
			}
			text := "checks are failing"
			switch pr.Mark {
			case pullrequests.Failing:
			case pullrequests.Conflict:
				text = "merge conflict"
			default:
				continue
			}
			events = append(events, notify.Event{ID: pr.URL, Session: project.Name + "#" + strconv.Itoa(pr.Number), Kind: notify.Errored, Text: pr.Title + ": " + text})
		}
	}
	for _, automation := range m.workspace.automations.shown {
		next.last[automation.ID] = automation.LastStatus
		if state.seen && automation.LastStatus == "failed" && state.last[automation.ID] != "failed" {
			events = append(events, notify.Event{ID: automation.ID, Session: automation.Name, Kind: notify.Errored, Text: automation.Last})
		}
	}
	for _, session := range m.workspace.sessions {
		if !m.workspace.surfaces.inbox.Asking(session.ID) {
			continue
		}
		next.asking[session.ID] = true
		if state.seen && !state.asking[session.ID] {
			events = append(events, notify.Event{ID: session.ID, Session: m.displayName(session), Tool: session.Tool, Kind: notify.Waiting, Dir: session.Cwd, Branch: session.WorktreeBranch, Repo: session.WorktreeRepo, Text: "asking you something"})
		}
	}
	*state = next
	return events
}

// noteAttentionAlerts delivers those banners off the update path, unless the
// notifications setting is off.
func (m *Model) noteAttentionAlerts() tea.Cmd {
	events := m.attentionAlertEvents()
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
