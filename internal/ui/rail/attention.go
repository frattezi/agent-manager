package rail

import (
	"fmt"
	"slices"

	"github.com/YoanWai/agent-manager/internal/ui/attention"
	"github.com/YoanWai/agent-manager/internal/ui/pullrequests"
	"github.com/YoanWai/agent-manager/internal/ui/runs"
)

// Attention is every row that needs the owner, whatever the view: the one
// list the filter, the header chip and the jump read.
func (m Model) Attention() attention.List { return m.attention }

// mapAttention maps each section's rows onto Items, once per snapshot.
func (m Model) mapAttention() attention.List {
	list := m.sessionAttention(nil, "", m.snapshot.Sessions, m.snapshot.ArchivedGroups)
	for _, run := range m.snapshot.Runs {
		state := attention.Waiting
		switch run.Stage {
		case runs.StageNeedsYou:
		case runs.StageFailed:
			state = attention.Failed
		default:
			continue
		}
		list = append(list, attention.Item{Kind: attention.Run, Key: Selection{Kind: RunRow, Run: run.ID}.key(), State: state, Since: run.Since})
	}
	for _, project := range m.snapshot.PullRequests {
		for _, pr := range project.PullRequests {
			if pr.Mark > pullrequests.NeedsYou {
				continue
			}
			state := attention.Failed
			if pr.Mark == pullrequests.NeedsYou {
				state = attention.Waiting
			}
			list = append(list, attention.Item{Kind: attention.PullRequest, Key: Selection{Kind: PullRequestRow, PullRequest: pr.URL}.key(), State: state, Aside: pr.Hidden})
		}
	}
	for _, automation := range m.snapshot.Automations {
		if automation.LastStatus != "failed" && automation.LastStatus != "needs-human" {
			continue
		}
		state := attention.Failed
		if automation.LastStatus == "needs-human" {
			state = attention.Waiting
		}
		list = append(list, attention.Item{Kind: attention.Automation, Key: Selection{Kind: AutomationRow, Automation: automation.ID}.key(), State: state})
	}
	if item, ok := usageAttention(m.snapshot.Usage); ok {
		list = append(list, item)
	}
	for _, host := range m.snapshot.Hosts {
		list = m.sessionAttention(list, host.Name, host.Sessions, host.ArchivedGroups)
	}
	return list
}

func (m Model) sessionAttention(list attention.List, host string, sessions []Session, archivedGroups map[string]bool) attention.List {
	for _, session := range sessions {
		if !attentionStatus(session.Status) && !session.Asking {
			continue
		}
		state := attention.Waiting
		if session.Status == "errored" {
			state = attention.Failed
		}
		list = append(list, attention.Item{
			Kind:  attention.Session,
			Key:   Selection{Kind: SessionRow, SessionID: session.ID, Host: host}.key(),
			State: state,
			Since: session.LastStatusAt,
			Aside: session.Archived || effectivelyArchived(archivedGroups, session.Group),
		})
	}
	return list
}

// needsYou is whether the row under key is in the shared list.
func (m Model) needsYou(key string) bool { return m.attention.Has(key) }

// JumpAttention moves the cursor to the next row that needs the owner, after
// the cursor's row and wrapping past the last, and unfolds what hides it.
func (m *Model) JumpAttention() Decision {
	expanded := *m
	expanded.expandAll = true
	rows := expanded.buildRows()
	order := make([]string, len(rows))
	for i, row := range rows {
		order[i] = row.key()
	}
	from := ""
	if row, ok := m.row(); ok {
		from = row.key()
	}
	key, ok := m.attention.Next(order, from)
	if !ok {
		return Decision{Consumed: true}
	}
	target := rows[slices.Index(order, key)]
	unfolded := false
	need := target.depth
	for i := slices.Index(order, key) - 1; i >= 0 && need > 0; i-- {
		row := rows[i]
		if row.depth >= need {
			continue
		}
		need = row.depth
		if row.kind != SessionRow && row.folds() && m.rowFolded(row) {
			m.setRowFolded(row, false)
			unfolded = true
		}
	}
	previous, previousOK := m.Selected()
	m.rebuildRows()
	if !m.Focus(target.selection()) {
		return Decision{Consumed: true}
	}
	current, _ := m.Selected()
	decision := Decision{Consumed: true, Selection: current, SelectionChanged: !previousOK || previous != current}
	if decision.SelectionChanged {
		decision.SelectionEffect = SelectionEffectPreview
	}
	if target.kind == UsageRow {
		decision.Intent = Intent{Kind: OpenUsage, Target: current}
	}
	if unfolded {
		decision.Mutations = []Mutation{m.saveFolds()}
	}
	return decision
}

// UsageLevel is how far a Usage Window has filled: 0 below the waiting
// threshold, 1 from it, 2 at the limit.
func UsageLevel(percent float64) int {
	switch {
	case percent >= UsageErroredAt:
		return 2
	case percent >= UsageWaitingFrom:
		return 1
	}
	return 0
}

// usageAttention is the fullest Login at or past the waiting threshold. A
// Login read while none of its sessions runs is aged, not live, and is left out.
func usageAttention(logins []UsageLogin) (attention.Item, bool) {
	var best UsageLogin
	var percent float64
	for _, login := range logins {
		if login.Aged {
			continue
		}
		for _, w := range login.Windows {
			if UsageLevel(w.Percent) > 0 && w.Percent > percent {
				best, percent = login, w.Percent
			}
		}
	}
	if percent == 0 {
		return attention.Item{}, false
	}
	state := attention.Waiting
	if UsageLevel(percent) == 2 {
		state = attention.Failed
	}
	return attention.Item{Kind: attention.Usage, Key: Selection{Kind: UsageRow}.key(), State: state, Text: fmt.Sprintf("%s %.0f%%", best.Label, percent)}, true
}
