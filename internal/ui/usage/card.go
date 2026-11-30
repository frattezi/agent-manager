// Package usage draws the usage card: the window stepper and one block per
// Login with its Usage Windows and its totals over the stepped window.
package usage

import (
	"strings"
	"time"

	"github.com/charmbracelet/x/ansi"

	"github.com/YoanWai/agent-manager/internal/ui/presentation"
	"github.com/YoanWai/agent-manager/internal/ui/theme"
)

// Window is one step of the card's stepper. Span is how far back its totals
// reach; zero is all of it. Days is the same for `opencode stats`, which
// takes whole days, and negative for `--all`.
type Window struct {
	Label string
	Span  time.Duration
	Days  int
}

// Windows are the stepper's stops, shortest first.
var Windows = []Window{
	{"24h", 24 * time.Hour, 1},
	{"7d", 7 * 24 * time.Hour, 7},
	{"30d", 30 * 24 * time.Hour, 30},
	{"all", 0, -1},
}

// Row is one Login as the card shows it, every figure already formatted.
type Row struct {
	Label string
	// Windows is one "5h 64% ↻14:20" per Usage Window the CLI reported.
	Windows []string
	// Limits says why there are no windows, as the rail's block does.
	Limits string
	// Totals is "182k tokens · ≈$9.80", or why there are none.
	Totals string
	// Unavailable is why the Login's source failed.
	Unavailable string
}

// Cover is the line saying what the totals count.
const Cover = "Claude totals are the sessions this manager ran; OpenCode totals are OpenCode's own. Every cost is the CLI's estimate."

// Step is the stop delta places from i, wrapping.
func Step(i, delta int) int {
	return (i + delta + len(Windows)) % len(Windows)
}

// Stepper is the card's first line and the columns a click on it lands in:
// the previous arrow, each window's label, the next arrow.
type Stepper struct {
	Text  string
	Prev  [2]int
	Next  [2]int
	Stops [][2]int
}

// Hit is what a click at col asks: the stop under it, or -1 with delta ±1 on
// an arrow, or -1 with delta 0 on blank.
func (s Stepper) Hit(col int) (stop, delta int) {
	switch {
	case col >= s.Prev[0] && col < s.Prev[1]:
		return -1, -1
	case col >= s.Next[0] && col < s.Next[1]:
		return -1, 1
	}
	for i, r := range s.Stops {
		if col >= r[0] && col < r[1] {
			return i, 0
		}
	}
	return -1, 0
}

// DrawStepper paints `◂ 24h ▸` with the other stops beside it, the current
// one filled.
func DrawStepper(current int, mode presentation.GlyphMode) Stepper {
	chrome := presentation.ChromeFor(mode)
	s := Stepper{}
	var b strings.Builder
	add := func(text string, style func(string) string) [2]int {
		start := ansi.StringWidth(ansi.Strip(b.String()))
		b.WriteString(style(text))
		return [2]int{start, start + ansi.StringWidth(text)}
	}
	muted := func(t string) string { return theme.MutedStyle().Render(t) }
	s.Prev = add(chrome.ChoiceLeftGlyph, func(t string) string { return theme.KeyStyle().Render(t) })
	for i, w := range Windows {
		add(" ", muted)
		style := muted
		label := " " + w.Label + " "
		if i == current {
			style = func(t string) string { return theme.SelectedRowStyle().Render(t) }
		}
		s.Stops = append(s.Stops, add(label, style))
	}
	add(" ", muted)
	s.Next = add(chrome.ChoiceRightGlyph, func(t string) string { return theme.KeyStyle().Render(t) })
	s.Text = b.String()
	return s
}

// Body is the card's lines under the stepper: a block per Login, then the
// line on what the totals cover.
func Body(rows []Row, width int) []string {
	var lines []string
	if len(rows) == 0 {
		lines = append(lines, theme.MutedStyle().Render("No usage recorded yet"))
	}
	for _, row := range rows {
		lines = append(lines, theme.ValueStyle().Render(ansi.Truncate(row.Label, width, "…")))
		for _, w := range row.Windows {
			lines = append(lines, "  "+theme.SubtleStyle().Render(ansi.Truncate(w, width-2, "…")))
		}
		if row.Limits != "" {
			lines = append(lines, "  "+theme.MutedStyle().Render(ansi.Truncate(row.Limits, width-2, "…")))
		}
		if row.Totals != "" {
			lines = append(lines, "  "+theme.LabelStyle().Render(ansi.Truncate(row.Totals, width-2, "…")))
		}
		if row.Unavailable != "" {
			lines = append(lines, "  "+theme.MutedStyle().Render(ansi.Truncate("unavailable ("+row.Unavailable+")", width-2, "…")))
		}
		lines = append(lines, "")
	}
	for _, l := range strings.Split(ansi.Wrap(Cover, width, ""), "\n") {
		lines = append(lines, theme.MutedStyle().Render(l))
	}
	return lines
}
