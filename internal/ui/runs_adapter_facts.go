package ui

import (
	"os"
	"strings"

	uitheme "github.com/YoanWai/agent-manager/internal/ui/theme"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

// runFact is one labelled line of a Run's detail column. path marks a value
// that is shortened in the middle instead of wrapped.
type runFact struct {
	label, value string
	path         bool
}

// tildePath writes the home directory as "~".
func tildePath(path, home string) string {
	if home == "" || home == "/" {
		return path
	}
	if path == home {
		return "~"
	}
	if rest, ok := strings.CutPrefix(path, home+"/"); ok {
		return "~/" + rest
	}
	return path
}

// middleEllipsis keeps the start and the end of text within width cells,
// cutting on grapheme boundaries. The end gets the larger share: a path is
// told apart by its last element.
func middleEllipsis(text string, width int) string {
	if ansi.StringWidth(text) <= width {
		return text
	}
	if width <= 1 {
		return ansi.Truncate(text, width, "")
	}
	room := width - 1
	head := room / 3
	tail := room - head
	start := ansi.Truncate(text, head, "")
	end := strings.TrimLeft(ansi.TruncateLeft(text, ansi.StringWidth(text)-tail, ""), " ")
	return start + "…" + end
}

// factLines draws facts with their labels in one column: each on one line,
// a path shortened in the middle, any other long value wrapped under its own
// start. Empty values are skipped.
func factLines(facts []runFact, gutter string, inner int, value lipgloss.Style, home string) []contentLine {
	labelWidth := 0
	for _, fact := range facts {
		if fact.value != "" {
			labelWidth = max(labelWidth, ansi.StringWidth(fact.label))
		}
	}
	room := max(inner-labelWidth-1, 1)
	var lines []contentLine
	for _, fact := range facts {
		if fact.value == "" {
			continue
		}
		label := uitheme.LabelStyle().Render(fact.label) + strings.Repeat(" ", labelWidth-ansi.StringWidth(fact.label)+1)
		text := fact.value
		if fact.path {
			text = middleEllipsis(tildePath(text, home), room)
		}
		for i, part := range uitheme.SplitLines(ansi.Wrap(text, room, "")) {
			prefix := strings.Repeat(" ", labelWidth+1)
			if i == 0 {
				prefix = label
			}
			lines = append(lines, contentLine{Text: gutter + prefix + value.Render(part)})
		}
	}
	return lines
}

func userHome() string {
	home, _ := os.UserHomeDir()
	return home
}
