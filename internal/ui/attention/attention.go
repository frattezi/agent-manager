// Package attention is the one answer to which rows need the owner. Each
// section maps its rows onto Items once; the attention filter, the header
// chip and the jump key all read that list.
package attention

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// Kind is the section an Item's row belongs to.
type Kind string

const (
	Session     Kind = "session"
	Run         Kind = "run"
	PullRequest Kind = "pull request"
	Automation  Kind = "automation"
	// Usage is a Login near a Usage Window's limit. It is drawn on the chip
	// as its own reading and is not part of the waiting and failed counts.
	Usage Kind = "usage"
)

// State is what the row waits for: an answer or a look, or a repair.
type State uint8

const (
	Waiting State = iota
	Failed
)

// Item is one row that needs the owner. Key names the row the way the rail's
// selections do. Since is when the row last changed, zero when its section
// does not say. Aside marks a row in a view the owner set aside (archived
// Sessions, hidden pull requests): the filter keeps it there, and neither
// the count nor the jump visits it.
type Item struct {
	Kind  Kind
	Key   string
	State State
	Since time.Time
	Aside bool
	// Text is what a Usage Item reads on the chip: the Login and its percent.
	Text string
}

// List is every Item, in the order the sections map them.
type List []Item

// Has reports whether the row under key needs the owner.
func (l List) Has(key string) bool {
	for _, item := range l {
		if item.Key == key {
			return true
		}
	}
	return false
}

// Counts is how many counted Items wait and how many failed.
func (l List) Counts() (waiting, failed int) {
	for _, item := range l {
		switch {
		case item.Aside, item.Kind == Usage:
		case item.State == Failed:
			failed++
		default:
			waiting++
		}
	}
	return waiting, failed
}

// Counted is how many Items the count and the jump visit.
func (l List) Counted() int {
	waiting, failed := l.Counts()
	if _, _, ok := l.Usage(); ok {
		return waiting + failed + 1
	}
	return waiting + failed
}

// Usage is the Login nearest its limit: its reading and whether it is at the
// limit (Failed) or near it (Waiting). False when no Login is near one.
func (l List) Usage() (text string, state State, ok bool) {
	for _, item := range l {
		if item.Kind == Usage {
			return item.Text, item.State, true
		}
	}
	return "", Waiting, false
}

// Reading is the chip's words: the two counts, or that nothing needs the
// owner.
func (l List) Reading() string { return l.ReadingFor(false) }

// ReadingFor is Reading, or only its numbers when narrow: "2 · 1", "0".
func (l List) ReadingFor(narrow bool) string {
	waiting, failed := l.Counts()
	if narrow {
		if waiting+failed == 0 {
			return "0"
		}
		return strings.Join(nonZero(waiting, failed), " · ")
	}
	var parts []string
	if waiting > 0 {
		parts = append(parts, fmt.Sprintf("%d waiting", waiting))
	}
	if failed > 0 {
		parts = append(parts, fmt.Sprintf("%d failed", failed))
	}
	if len(parts) == 0 {
		return "nothing needs you"
	}
	return strings.Join(parts, " · ")
}

// Next is the key of the first counted Item after from, in the order of
// order (the rows the owner sees, top to bottom), wrapping past the end. From
// may be any row; the walk starts after its place in order, or at the top
// when it is not there. It is false when no counted Item is in order.
func (l List) Next(order []string, from string) (string, bool) {
	counted := make(map[string]bool, len(l))
	for _, item := range l {
		if !item.Aside {
			counted[item.Key] = true
		}
	}
	start := 0
	for i, key := range order {
		if key == from {
			start = i + 1
			break
		}
	}
	for i := range order {
		key := order[(start+i)%len(order)]
		if counted[key] {
			return key, true
		}
	}
	return "", false
}

func nonZero(counts ...int) []string {
	var parts []string
	for _, n := range counts {
		if n > 0 {
			parts = append(parts, strconv.Itoa(n))
		}
	}
	return parts
}
