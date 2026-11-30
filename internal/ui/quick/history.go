package quick

import "time"

// HistoryRow is one remembered prompt.
type HistoryRow struct {
	Text string
	Sent bool
	At   time.Time
}

// History is the walk through the Prompt History: the rows read once, where
// the walk stands and the draft it began from. It knows no store and no
// prompt box; a step takes the box's text and returns the text to show.
type History struct {
	rows    []HistoryRow
	loaded  bool
	asked   bool
	waiting bool
	// pos is -1 on the draft, else the index into rows, newest first.
	pos   int
	draft string
	walk  bool
}

func (h *History) Loaded() bool { return h.loaded }

// Ask marks the read as requested. It is false when one is already in
// flight, whose answer the key that began it waits on.
func (h *History) Ask() bool {
	if h.asked {
		return false
	}
	h.asked, h.waiting = true, true
	return true
}

// Load takes the rows and reports whether a step was waiting on them.
func (h *History) Load(rows []HistoryRow) bool {
	h.rows, h.loaded = rows, true
	waiting := h.waiting
	h.waiting = false
	return waiting
}

// Step moves one entry older or newer and returns the text the prompt
// takes, false where the walk does not move: no rows, the oldest entry, or
// the draft. current is the prompt's text, kept as the draft when a walk
// starts. A step past the newest entry returns that draft.
func (h *History) Step(older bool, current string) (string, bool) {
	if !h.walk {
		h.pos = -1
	}
	next := h.pos - 1
	if older {
		next = h.pos + 1
	}
	if next < -1 || next >= len(h.rows) || (next == -1 && !h.walk) {
		return "", false
	}
	if !h.walk {
		h.draft, h.walk = current, true
	}
	h.pos = next
	if next == -1 {
		h.walk = false
		return h.draft, true
	}
	return h.rows[next].Text, true
}
