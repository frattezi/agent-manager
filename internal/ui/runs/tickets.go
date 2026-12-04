package runs

import (
	"slices"
	"strings"
)

// Ticket is every Run of one Ticket, newest first. The rail shows one row per
// Ticket: its latest Run.
type Ticket struct {
	Ref string
	// Runs is newest first by creation time.
	Runs []Record
	// Reruns counts the Runs a Re-run started; follow-ups are not Re-runs.
	Reruns int
	// Pending is true while the latest Run has a Re-run request and no Re-run
	// Run exists for it yet.
	Pending bool
	// Solved is true while the owner has marked the latest Run's Ticket
	// handled by hand.
	Solved bool
}

// Latest is the Run the Ticket's row shows: the newest Run whose pull request
// merged or closed, else the newest Run. A follow-up Run created while an
// earlier Run was open can stop after that Run recorded the merge, and must
// not hide it.
func (t Ticket) Latest() Record {
	if i := t.settled(); i >= 0 {
		return t.Runs[i]
	}
	return t.Runs[0]
}

// Settled reports whether a Run of the Ticket records its pull request as
// merged or closed.
func (t Ticket) Settled() bool { return t.settled() >= 0 }

func (t Ticket) settled() int {
	return slices.IndexFunc(t.Runs, func(r Record) bool { return r.PRState == "MERGED" || r.PRState == "CLOSED" })
}

// LatestRuns is each Ticket's Latest Run by ticket ref, over runs in any order.
func LatestRuns(list []Record) map[string]Record {
	out := map[string]Record{}
	for _, t := range Tickets(list, nil, nil) {
		out[t.Ref] = t.Latest()
	}
	return out
}

// Finished reports whether the Ticket needs nothing more: the owner marked it
// solved, or its latest Run is done and Fractory has cleaned it up.
func (t Ticket) Finished() bool {
	if t.Solved || t.Settled() {
		return true
	}
	latest := t.Latest()
	return latest.Status == StatusDone && !latest.CleanedAt.IsZero()
}

func (r Record) created() int64 {
	if r.CreatedAt.IsZero() {
		return r.UpdatedAt.UnixNano()
	}
	return r.CreatedAt.UnixNano()
}

// Tickets groups Runs by Ticket. Tickets keep the order their first Run has in
// list, which Load sorts active first and then by recent update. requested is
// the set of Run ids with a Re-run request file, solved those with a solved
// mark.
func Tickets(list []Record, requested, solved map[string]bool) []Ticket {
	var tickets []Ticket
	index := map[string]int{}
	keys := map[string]bool{}
	for _, run := range list {
		keys[run.Key] = true
		i, ok := index[run.TicketRef]
		if !ok {
			i = len(tickets)
			index[run.TicketRef] = i
			tickets = append(tickets, Ticket{Ref: run.TicketRef})
		}
		tickets[i].Runs = append(tickets[i].Runs, run)
		if strings.Contains(run.Key, RerunKeyInfix) {
			tickets[i].Reruns++
		}
	}
	for i := range tickets {
		runs := tickets[i].Runs
		slices.SortStableFunc(runs, func(a, b Record) int {
			switch {
			case a.created() > b.created():
				return -1
			case a.created() < b.created():
				return 1
			}
			return 0
		})
		latest := tickets[i].Latest()
		tickets[i].Pending = requested[latest.ID] && !keys[latest.TicketRef+RerunKeyInfix+latest.ID]
		tickets[i].Solved = solved[latest.ID]
	}
	return tickets
}

// FindTicket is the Ticket an id names: one of its Runs' ids, or its ref.
func FindTicket(tickets []Ticket, id string) (Ticket, bool) {
	for _, ticket := range tickets {
		if ticket.Ref == id || slices.ContainsFunc(ticket.Runs, func(run Record) bool { return run.ID == id }) {
			return ticket, true
		}
	}
	return Ticket{}, false
}
