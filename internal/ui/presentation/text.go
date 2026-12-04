// Package presentation holds the pure text helpers every UI package shares:
// the row marks in both symbol modes, width-aware padding, truncation and
// centering, and the control glyphs. It imports nothing from the module.
package presentation

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

// PadRight pads or clips a possibly-styled string to an exact display width.
func PadRight(s string, width int) string {
	w := ansi.StringWidth(s)
	if w > width {
		s = ansi.Truncate(s, width, "…")
		w = ansi.StringWidth(s)
	}
	if w < width {
		s += strings.Repeat(" ", width-w)
	}
	if strings.ContainsRune(s, 0x1b) {
		s += "\x1b[0m"
	}
	return s
}

// ColorSequence is the raw SGR that sets hex as the background or the
// foreground under the live color profile, so a 256-color terminal gets an
// indexed sequence. It is empty when the profile has no colors.
func ColorSequence(hex string, background bool) string {
	sequence := lipgloss.ColorProfile().Color(hex).Sequence(background)
	if sequence == "" {
		return ""
	}
	return "\x1b[" + sequence + "m"
}

// Fill paints bg under every cell of a styled line. Each segment's own
// reset would end the fill partway across, so every reset sets it again.
func Fill(s, bg string) string {
	fill := ColorSequence(bg, true)
	if fill == "" {
		return s
	}
	return fill + strings.ReplaceAll(s, "\x1b[0m", "\x1b[0m"+fill) + "\x1b[0m"
}

// Divider renders a labeled section rule with styles supplied by its caller.
func Divider(label string, width int, section, rule lipgloss.Style, marker string) string {
	head := section.Render(marker+label) + " "
	dashes := width - ansi.StringWidth(label) - 2
	if dashes < 0 {
		dashes = 0
	}
	return head + rule.Render(strings.Repeat("─", dashes))
}

// Window returns a bounded slice and marks content hidden above or below it.
func Window(lines []string, rows, offset int, overflow lipgloss.Style, mode GlyphMode) []string {
	if rows < 1 {
		rows = 1
	}
	if rows >= len(lines) {
		return lines
	}
	maxOffset := max(0, len(lines)-rows)
	offset = min(max(offset, 0), maxOffset)
	window := append([]string(nil), lines[offset:min(offset+rows, len(lines))]...)
	above := offset > 0
	below := offset+rows < len(lines)
	if len(window) == 1 && above && below {
		window[0] = overflow.Render(NavigationFor(mode).UpDownGlyph + " more…")
		return window
	}
	if above {
		window[0] = overflow.Render(NavigationFor(mode).UpGlyph + " more above…")
	}
	if below {
		window[len(window)-1] = overflow.Render(NavigationFor(mode).DownGlyph + " more below…")
	}
	return window
}

// Follow is the first row of a window visible rows tall over count rows
// that keeps cursor on screen. It holds at first while the cursor stays
// inside and scrolls just far enough when it leaves, so the row under the
// pointer holds still between two clicks.
func Follow(first, cursor, count, visible int) int {
	if visible >= count {
		return 0
	}
	switch {
	case cursor < first:
		first = cursor
	case cursor >= first+visible:
		first = cursor - visible + 1
	}
	return min(max(first, 0), count-visible)
}

// Shown is the range of rows, first and last inclusive, that Window shows
// as rows of its own at offset: the rows it spends on "more above" and
// "more below" are not among them.
func Shown(offset, count, rows int) (first, last int) {
	rows = max(rows, 1)
	if rows >= count {
		return 0, count - 1
	}
	offset = min(max(offset, 0), count-rows)
	first, last = offset, offset+rows-1
	if offset > 0 {
		first++
	}
	if offset+rows < count {
		last--
	}
	return first, last
}

// Reveal is the offset nearest to offset at which Window shows every row
// from first to last. A range taller than the window shows as much of it as
// fits ending at last, so the row that matters most goes last.
func Reveal(offset, first, last, count, rows int) int {
	rows = max(rows, 1)
	if rows >= count {
		return 0
	}
	offset = min(max(offset, 0), count-rows)
	top, bottom := Shown(offset, count, rows)
	if first >= top && last <= bottom {
		return offset
	}
	if first < top {
		up := min(max(first-1, 0), count-rows)
		if top, bottom := Shown(up, count, rows); first >= top && last <= bottom {
			return up
		}
	}
	down := count - rows
	if last < count-1 {
		down = min(max(last-rows+2, 0), count-rows)
	}
	return down
}

// TruncateTail keeps the end of the string, best for paths and URLs.
func TruncateTail(s string, max int) string {
	runes := []rune(s)
	if max <= 0 {
		return ""
	}
	if len(runes) <= max {
		return s
	}
	if max == 1 {
		return "…"
	}
	return "…" + string(runes[len(runes)-max+1:])
}

// CenterLine centers text inside width, clipping it when it is wider.
func CenterLine(text string, width int) string {
	if width <= 0 {
		return text
	}
	visible := ansi.StringWidth(text)
	if visible >= width {
		return ansi.Truncate(text, width, "…")
	}
	return strings.Repeat(" ", (width-visible)/2) + text
}

// TruncatePath keeps the end of a path and cuts at a separator when one is near.
func TruncatePath(path string, limit int) string {
	runes := []rune(path)
	if limit <= 0 {
		return ""
	}
	if len(runes) <= limit {
		return path
	}
	if limit == 1 {
		return "…"
	}
	tail := string(runes[len(runes)-limit+1:])
	if i := strings.IndexByte(tail, '/'); i >= 0 && i < len(tail)-1 {
		return "…" + tail[i:]
	}
	return "…" + tail
}

// PadToHeight appends blank rows until the text is height rows tall.
func PadToHeight(s string, height int) string {
	missing := height - lipgloss.Height(s)
	if missing > 0 {
		s += strings.Repeat("\n", missing)
	}
	return s
}

// OverflowLabel names the hidden rows without resembling a foldable group in Compatible.
func OverflowLabel(mode GlyphMode, count int, above bool) string {
	direction, glyph := "below", "↓"
	if above {
		direction, glyph = "above", "↑"
	}
	if mode.Effective() == GlyphModeBasic {
		return fmt.Sprintf("%d more %s", count, direction)
	}
	return fmt.Sprintf("%s %d more", glyph, count)
}

// RelSince is RelTime worded as a moment in the past, for columns that
// answer "when did this last happen" rather than "how long has this run".
func RelSince(t time.Time) string {
	return RelTime(t) + " ago"
}

func RelTime(t time.Time) string {
	d := time.Since(t)
	switch {
	case d < time.Minute:
		// Five-second steps: a column of ages that ticks every second is
		// motion the eye chases for no information.
		return fmt.Sprintf("%ds", int(d.Seconds()/5)*5)
	case d < time.Hour:
		return fmt.Sprintf("%dm", int(d.Minutes()))
	case d < 24*time.Hour:
		return fmt.Sprintf("%dh", int(d.Hours()))
	default:
		return fmt.Sprintf("%dd", int(d.Hours()/24))
	}
}

// NarrowBelow is the terminal width under which a row keeps its title and
// drops what a heading already says, and the header chip keeps its numbers.
const NarrowBelow = 120

// Narrow is true for a measured terminal under NarrowBelow columns.
func Narrow(terminalWidth int) bool { return terminalWidth > 0 && terminalWidth < NarrowBelow }
