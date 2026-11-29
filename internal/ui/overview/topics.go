package overview

import (
	"slices"
	"strconv"
	"time"

	"github.com/YoanWai/agent-manager/internal/ui/runs"
	"github.com/YoanWai/agent-manager/internal/ui/tickets"
)

// Topic is the work under one parent Ticket, or the Ungrouped lane.
type Topic struct {
	// Key identifies the topic across redraws and restarts, for its fold.
	Key string
	// Ref is the parent Ticket; empty for the Ungrouped lane.
	Ref string
	// Title is the parent's title when the snapshot carries it.
	Title string
	// Roots are the Blocker Tree's Tickets in this topic; a Ticket whose
	// blocker is in another topic is a root here.
	Roots []*Node
	// Counts follow tickets.Statuses, over the Tickets drawn.
	Counts [5]int
	Active time.Time
	// Critical is true when the Project's critical path runs through it.
	Critical bool
}

// topics groups the Project's Tree by parent. With no snapshot, or no parent
// on a Ticket, the Ticket is Ungrouped; nothing is guessed.
func topics(project Project, snap *tickets.Snapshot) []Topic {
	byRef := map[string]tickets.Ticket{}
	if snap != nil {
		for _, t := range snap.Tickets {
			byRef[t.Ref] = t
		}
	}
	by := map[string]*Topic{}
	var order []string
	var walk func(n *Node, parent *Node, parentTopic string)
	walk = func(n *Node, parent *Node, parentTopic string) {
		t := byRef[n.Ref]
		c := *n
		c.Children = nil
		c.Title = t.Title
		c.Stage = stageOf(n, t, snap != nil && t.Ref != "")
		topicRef := t.Parent
		top, ok := by[topicRef]
		if !ok {
			top = &Topic{Key: project.Name + "\x00" + topicRef, Ref: topicRef, Title: byRef[topicRef].Title}
			by[topicRef] = top
			order = append(order, topicRef)
		}
		if parent != nil && parentTopic == topicRef {
			parent.Children = append(parent.Children, &c)
		} else {
			top.Roots = append(top.Roots, &c)
		}
		top.Counts[c.Stage]++
		top.Critical = top.Critical || n.Critical
		if n.Run != nil && n.Run.UpdatedAt.After(top.Active) {
			top.Active = n.Run.UpdatedAt
		}
		for _, child := range n.Children {
			walk(child, &c, topicRef)
		}
	}
	for _, root := range project.Tree {
		walk(root, nil, "")
	}
	out := make([]Topic, 0, len(order))
	for _, ref := range order {
		out = append(out, *by[ref])
	}
	// Newest activity first; the Ungrouped lane keeps its place among them.
	slices.SortStableFunc(out, func(a, b Topic) int { return b.Active.Compare(a.Active) })
	return out
}

// stageOf is how far a Ticket has got: the snapshot's status when it carries
// the Ticket, else what its latest Run says.
func stageOf(n *Node, t tickets.Ticket, known bool) int {
	if known {
		if i := slices.Index(tickets.Statuses, t.Status); i >= 0 {
			return i
		}
	}
	if n.Run == nil {
		return 0
	}
	switch {
	case n.Run.Status == runs.StatusDone:
		return 4
	case n.Run.PRURL != "":
		return 3
	case n.Run.Status == runs.StatusRunning, n.Run.Status == runs.StatusNeedsHuman:
		return 2
	}
	return 1
}

// number is a Ticket's number as the number column writes it.
func number(ref string) string {
	if n := refNumber(ref); n > 0 {
		return "#" + strconv.Itoa(n)
	}
	return ref
}
