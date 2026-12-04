package overview

import (
	"cmp"
	"maps"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/YoanWai/agent-manager/internal/ui/runs"
)

// Node is one Ticket in a Blocker Tree.
type Node struct {
	Ref string
	// Run is the Ticket's latest Run; nil for a Ticket known only as a blocker.
	Run *runs.Record
	// Runs is every Run of the Ticket, newest first, for what a failure says.
	Runs []runs.Record
	// Reason is why the Ticket above holds this one, when it is held.
	Reason string
	// Join marks a Ticket's later appearances under its other blockers; it is
	// drawn without its dependents, which sit under the first appearance.
	Join bool
	// Cycle marks a Ticket whose blockers lead back to it.
	Cycle bool
	// Elapsed is how long a running Ticket's Run has run.
	Elapsed time.Duration
	// Blockers are the Tickets it waits on, by number.
	Blockers []string
	// Title is the Ticket's title from its Ticket Snapshot, for a Ticket with
	// no Run to name it.
	Title string
	// Stage is how far it has got through tickets.Statuses, as an index.
	Stage int
	// Blocks is how many unfinished Tickets wait on it, through the whole chain
	// below it.
	Blocks int
	// Critical marks the Ticket on the Project's critical path: the chain
	// holding the most unfinished Tickets.
	Critical bool
	// Finished is true when it and every Ticket under it are finished.
	Finished bool
	Children []*Node
}

// edge is a Ticket's wait on one blocker; reason is Fractory's, when held.
type edge struct{ reason string }

// blockerTree is the Project's Blocker Tree: every unfinished Ticket and every
// Ticket that has a blocker or is one, a lone one a root of its own, each under every Ticket it waits on. Blockers that form a cycle are
// drawn once, as roots. A top-level tree is kept while any Ticket in it is
// unfinished, else while its newest Run is inside the window.
func blockerTree(project string, all []runs.Record, held []runs.HeldTicket, window Window, now time.Time, solved map[string]bool) []*Node {
	latest := latestRuns(all)
	blockers := map[string]map[string]edge{} // ticket -> blocker -> edge
	for ref, run := range latest {
		for _, b := range run.BlockedBy {
			if blockers[ref] == nil {
				blockers[ref] = map[string]edge{}
			}
			blockers[ref][b] = edge{}
		}
	}
	for _, h := range held {
		if len(h.Blockers) == 0 || filepath.Base(h.RepoPath) != project {
			continue
		}
		blockers[h.TicketRef] = map[string]edge{}
		for _, b := range h.Blockers {
			blockers[h.TicketRef][b] = edge{h.Reason(b)}
		}
	}
	dependents := map[string][]string{}
	inTree := map[string]bool{}
	for ref, run := range latest {
		if !finished(run, solved) {
			inTree[ref] = true
		}
	}
	byTicket := map[string][]runs.Record{}
	for _, run := range all {
		byTicket[run.TicketRef] = append(byTicket[run.TicketRef], run)
	}
	newNode := func(ref, reason string) *Node {
		node := &Node{Ref: ref, Run: latest[ref], Runs: byTicket[ref], Reason: reason, Blockers: slices.SortedFunc(maps.Keys(blockers[ref]), compareRefs)}
		if node.Run != nil && node.Run.Status == runs.StatusRunning {
			node.Elapsed = max(now.Sub(created(*node.Run)), 0)
		}
		return node
	}
	for ref, set := range blockers {
		inTree[ref] = true
		for b := range set {
			inTree[b] = true
			dependents[b] = append(dependents[b], ref)
		}
	}
	for _, list := range dependents {
		slices.SortFunc(list, compareRefs)
	}
	var roots []string
	for ref := range inTree {
		if len(blockers[ref]) == 0 {
			roots = append(roots, ref)
		}
	}
	slices.SortFunc(roots, compareRefs)

	drawn := map[string]bool{}
	var grow func(ref, reason string, skip map[string]bool) *Node
	grow = func(ref, reason string, skip map[string]bool) *Node {
		node := newNode(ref, reason)
		if drawn[ref] {
			node.Join = true
			return node
		}
		drawn[ref] = true
		for _, child := range dependents[ref] {
			if !skip[child] {
				node.Children = append(node.Children, grow(child, blockers[child][ref].reason, skip))
			}
		}
		return node
	}
	var trees []*Node
	for _, ref := range roots {
		trees = append(trees, grow(ref, "", nil))
	}
	// What no root reaches waits on a cycle, or on something that does.
	var cyclic []string
	for ref := range inTree {
		if !drawn[ref] && reaches(ref, ref, blockers, map[string]bool{}) {
			cyclic = append(cyclic, ref)
		}
	}
	slices.SortFunc(cyclic, compareRefs)
	members := map[string]bool{}
	for _, ref := range cyclic {
		members[ref] = true
	}
	for _, ref := range cyclic {
		drawn[ref] = true
	}
	for _, ref := range cyclic {
		node := newNode(ref, "")
		node.Cycle = true
		for _, child := range dependents[ref] {
			if !members[child] {
				node.Children = append(node.Children, grow(child, blockers[child][ref].reason, members))
			}
		}
		trees = append(trees, node)
	}

	unfinished := func(ref string) bool { return latest[ref] == nil || !finished(latest[ref], solved) }
	blocks := map[string]int{}
	for ref := range inTree {
		seen := map[string]bool{ref: true}
		var count func(string)
		count = func(r string) {
			for _, d := range dependents[r] {
				if !seen[d] {
					seen[d] = true
					if unfinished(d) {
						blocks[ref]++
					}
					count(d)
				}
			}
		}
		count(ref)
	}
	var annotate func(n *Node)
	annotate = func(n *Node) {
		n.Blocks = blocks[n.Ref]
		n.Finished = !unfinished(n.Ref)
		for _, c := range n.Children {
			annotate(c)
			n.Finished = n.Finished && c.Finished
		}
	}
	for _, tree := range trees {
		annotate(tree)
	}
	markCritical(trees, unfinished)

	var kept []*Node
	for _, tree := range trees {
		if keepTree(tree, window, now, solved) {
			kept = append(kept, tree)
		}
	}
	return kept
}

// markCritical marks the chain holding the most unfinished Tickets, when it
// holds at least two. Siblings are in Ticket order and only a strictly longer
// chain displaces an earlier one, so equal chains resolve the same on every draw.
func markCritical(trees []*Node, unfinished func(string) bool) {
	weight := map[*Node]int{}
	var measure func(n *Node) int
	measure = func(n *Node) int {
		w := 0
		for _, c := range n.Children {
			w = max(w, measure(c))
		}
		if unfinished(n.Ref) {
			w++
		}
		weight[n] = w
		return w
	}
	var best *Node
	for _, tree := range trees {
		if measure(tree) > weight[best] {
			best = tree
		}
	}
	if weight[best] < 2 {
		return
	}
	for n := best; n != nil; {
		n.Critical = true
		var next *Node
		for _, c := range n.Children {
			if weight[c] > weight[next] {
				next = c
			}
		}
		n = next
	}
}

// reaches reports whether to is a blocker of from, directly or through others.
func reaches(from, to string, blockers map[string]map[string]edge, seen map[string]bool) bool {
	for b := range blockers[from] {
		if b == to {
			return true
		}
		if !seen[b] {
			seen[b] = true
			if reaches(b, to, blockers, seen) {
				return true
			}
		}
	}
	return false
}

// finished is a Ticket whose latest Run is done or marked solved.
func finished(run *runs.Record, solved map[string]bool) bool {
	return run.Status == runs.StatusDone || solved[run.ID]
}

func keepTree(root *Node, window Window, now time.Time, solved map[string]bool) bool {
	var newest time.Time
	unfinished := false
	var walk func(n *Node)
	walk = func(n *Node) {
		if n.Run == nil || !finished(n.Run, solved) {
			unfinished = true
		} else if n.Run.UpdatedAt.After(newest) {
			newest = n.Run.UpdatedAt
		}
		for _, c := range n.Children {
			walk(c)
		}
	}
	walk(root)
	return unfinished || window.Contains(newest, now)
}

// compareRefs orders Tickets by number, then by Ref.
func compareRefs(a, b string) int {
	return cmp.Or(cmp.Compare(refNumber(a), refNumber(b)), cmp.Compare(a, b))
}

func refNumber(ref string) int {
	n, _ := strconv.Atoi(ref[strings.LastIndex(ref, "#")+1:])
	return n
}
