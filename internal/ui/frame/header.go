package frame

import (
	"strings"

	"github.com/charmbracelet/x/ansi"
)

// JoinHeaderPieces joins the header's non-empty readings with a separator.
func JoinHeaderPieces(sep string, pieces ...string) string {
	kept := pieces[:0:0]
	for _, piece := range pieces {
		if piece != "" {
			kept = append(kept, piece)
		}
	}
	return strings.Join(kept, sep)
}

// Header is the full-width band over both columns: the wordmark on the left,
// and the richest reading of the fleet that fits set against the right edge
// (scope and rollup, then a compact rollup, then the scope alone).
type Header struct {
	Left string
	// Version follows Left, before Tag, and is the first piece a narrow
	// row drops.
	Version string
	Tag     string
	// Chip is an optional action beside the version, such as the Rebuild;
	// it drops with the version when the row is narrow.
	Chip   string
	Scope  string
	Agents string
	// Rollup is the status strip, richest first: full, compact, and absent.
	Rollup []string
	Sep    string
	Width  int
	Gutter int
}

// Row is the band as one painted line. The readings run richest first, so
// the band drops the version, then the fleet cost, then the rollup, then
// the scope, and keeps the scope alone before it gives up the room.
func (h Header) Row() string {
	readings := h.readings()
	if h.fitsWide(readings) {
		return HeaderRow(h.wide(), readings[:1], h.Width, h.Gutter)
	}
	return HeaderRow(h.Left+h.Tag, readings, h.Width, h.Gutter)
}

func (h Header) readings() []string {
	readings := make([]string, 0, len(h.Rollup)+2)
	for _, rollup := range h.Rollup {
		readings = append(readings, JoinHeaderPieces(h.Sep, h.Scope, rollup, h.Agents))
	}
	if len(h.Rollup) > 0 {
		readings = append(readings, JoinHeaderPieces(h.Sep, h.Scope, h.Rollup[len(h.Rollup)-1]))
	}
	return append(readings, h.Scope, "")
}

// fitsWide reports whether the version and the chip fit beside the richest
// reading.
func (h Header) fitsWide(readings []string) bool {
	return h.Width-h.Gutter-ansi.StringWidth(h.wide())-ansi.StringWidth(readings[0]) >= 2
}

func (h Header) wide() string { return h.Left + h.Version + h.Tag + h.Chip }

// ChipColumn is the column the chip starts at, false when the row is too
// narrow to carry it.
func (h Header) ChipColumn() (int, bool) {
	if h.Chip == "" || !h.fitsWide(h.readings()) {
		return 0, false
	}
	return ansi.StringWidth(h.Left + h.Version + h.Tag), true
}
