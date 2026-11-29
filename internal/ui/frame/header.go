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

// Header is the full-width band over both columns: the wordmark and the
// version on the left, then the Rebuild chip, and the richest reading of
// the fleet that fits set against the right edge (scope and rollup, then a
// compact rollup, then the scope alone).
type Header struct {
	Left string
	// Version follows Left, before Chip and Tag, and is the first piece a
	// narrow row drops.
	Version string
	Tag     string
	// Chip is an optional action after the version, such as the Rebuild;
	// it outlasts the version and drops before the scope.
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
// the scope, and keeps the scope alone before it gives up the room. The
// chip follows the version, outlasts it, and goes last, once no reading
// fits beside it.
func (h Header) Row() string {
	left, readings, _ := h.layout()
	return HeaderRow(left, readings, h.Width, h.Gutter)
}

// layout picks the left side and the readings that fit: the version and
// chip beside the richest reading, else the wordmark and chip beside a
// reading that fits, else the wordmark beside the plain readings. chipAt is
// the column the chip starts at, -1 when it is not drawn.
func (h Header) layout() (left string, readings []string, chipAt int) {
	readings = h.readings()
	if h.Chip == "" {
		if h.fits(h.wide(), readings[0]) {
			return h.wide(), readings[:1], -1
		}
		return h.Left + h.Tag, readings, -1
	}
	if h.fits(h.wideChip(), readings[0]) {
		return h.wideChip(), readings[:1], ansi.StringWidth(h.Left + h.Version + " ")
	}
	short := h.Left + " " + h.Chip + h.Tag
	for _, reading := range readings {
		if reading != "" && h.fits(short, reading) {
			return short, []string{reading}, ansi.StringWidth(h.Left + " ")
		}
	}
	return h.Left + h.Tag, readings, -1
}

func (h Header) wideChip() string { return h.Left + h.Version + " " + h.Chip + h.Tag }

func (h Header) fits(left, right string) bool {
	return h.Width-h.Gutter-ansi.StringWidth(left)-ansi.StringWidth(right) >= 2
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

func (h Header) wide() string { return h.Left + h.Version + h.Tag }

// ChipColumn is the column the chip starts at, false when the row is too
// narrow to carry it.
func (h Header) ChipColumn() (int, bool) {
	if h.Chip == "" {
		return 0, false
	}
	_, _, at := h.layout()
	return at, at >= 0
}
