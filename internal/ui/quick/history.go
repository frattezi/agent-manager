package quick

import (
	"fmt"
	"time"

	"github.com/YoanWai/agent-manager/internal/ui/presentation"
)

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
	// atDraft is set when a step came back past the newest entry.
	atDraft bool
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
	h.pos, h.atDraft = next, false
	if next == -1 {
		h.walk, h.atDraft = false, true
		return h.draft, true
	}
	return h.rows[next].Text, true
}

// Land puts the walk on rows[row], as a step onto it would. The draft kept
// is the one the walk began from, else current.
func (h *History) Land(row int, current string) {
	if !h.walk {
		h.draft, h.walk = current, true
	}
	h.pos, h.atDraft = row, false
}

// Preload marks the read as asked for without a step waiting on it.
func (h *History) Preload() { h.asked = true }

// Wait makes the step that is being asked for apply when the rows land.
func (h *History) Wait() { h.waiting = true }

// chip is the label of the history chip, empty while nothing is recorded.
// matched is -1 unless the list is filtered. compact drops the words a
// narrow facts line cannot spare.
func (h *History) chip(glyph string, matched int, compact bool) string {
	total := len(h.rows)
	if !h.loaded || total == 0 {
		return ""
	}
	word := " history "
	if compact {
		word = " "
	}
	head := glyph + word
	switch {
	case matched >= 0:
		return fmt.Sprintf("%s%d of %d match", head, matched, total)
	case h.walk:
		row := h.rows[h.pos]
		origin := "never sent"
		if row.Sent {
			origin = "sent"
		}
		if compact {
			return fmt.Sprintf("%s%d/%d · %s", head, h.pos+1, total, origin)
		}
		if !row.Sent {
			origin = "closed " + presentation.RelSince(row.At) + ", " + origin
		} else {
			origin = "sent " + presentation.RelSince(row.At)
		}
		return fmt.Sprintf("%s%d/%d · %s", head, h.pos+1, total, origin)
	case h.atDraft:
		return fmt.Sprintf("%s%d · your draft", head, total)
	}
	return fmt.Sprintf("%s%d", head, total)
}
