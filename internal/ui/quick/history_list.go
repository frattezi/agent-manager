package quick

import (
	"strings"

	"github.com/YoanWai/agent-manager/internal/ui/frame"
	"github.com/YoanWai/agent-manager/internal/ui/presentation"
	"github.com/YoanWai/agent-manager/internal/ui/spawn"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

// HistoryKey opens and closes the Prompt History as a list.
const HistoryKey = "ctrl+p"

// HistoryList is the filterable list of the Prompt History above the prompt.
// It filters over the whole prompt text and recalls the picked entry.
type HistoryList struct {
	open    bool
	loading bool
	filter  textinput.Model
	cursor  int
	rows    []HistoryRow
	lines   presentation.Lines[int]
}

func openHistoryList(rows []HistoryRow, loading bool) HistoryList {
	filter := textinput.New()
	filter.Placeholder = "filter"
	filter.CharLimit = 60
	filter.Focus()
	return HistoryList{open: true, loading: loading, filter: filter, rows: rows}
}

func (l *HistoryList) Open() bool { return l.open }

func (l *HistoryList) close() { *l = HistoryList{} }

// matches are the indexes into rows whose whole text holds the filter.
func (l *HistoryList) matches() []int {
	query := strings.ToLower(strings.Join(strings.Fields(l.filter.Value()), " "))
	var out []int
	for i, row := range l.rows {
		if query == "" || strings.Contains(strings.ToLower(strings.Join(strings.Fields(row.Text), " ")), query) {
			out = append(out, i)
		}
	}
	return out
}

// key returns the row to recall when enter picked an entry.
func (l *HistoryList) key(msg tea.KeyMsg) (cmd tea.Cmd, row int, picked bool) {
	switch msg.String() {
	case "esc", HistoryKey:
		l.close()
	case "up":
		l.cursor = max(0, l.cursor-1)
	case "down":
		l.cursor = min(l.cursor+1, max(len(l.matches())-1, 0))
	case "enter":
		row, picked = l.pick()
	default:
		l.filter, cmd = l.filter.Update(msg)
		l.cursor = 0
	}
	return cmd, row, picked
}

// pick closes the list and returns the index of the picked row.
func (l *HistoryList) pick() (int, bool) {
	matches := l.matches()
	if l.loading || len(matches) == 0 {
		return 0, false
	}
	row := matches[min(l.cursor, len(matches)-1)]
	l.close()
	return row, true
}

func (l *HistoryList) click(line int) (int, bool) {
	cursor, ok := l.lines.At(line)
	if !ok {
		return 0, false
	}
	l.cursor = cursor
	return l.pick()
}

func originLabel(sent bool, mode presentation.GlyphMode) string {
	if sent {
		glyph := ">"
		if mode.Effective() == presentation.GlyphModeAdvanced {
			glyph = "↵"
		}
		return glyph + " sent"
	}
	return presentation.GlyphsFor(mode).CrossGlyph + " closed"
}

// Lines paints the filter and up to visible-1 rows around the cursor, or
// the state the list is in.
func (l *HistoryList) Lines(width, visible int, st spawn.Styles) []string {
	l.lines.Reset()
	note := func(text string) []string {
		l.lines.Skip(1)
		return []string{st.Muted.Render(ansi.Truncate(text, max(1, width), "…"))}
	}
	if l.loading {
		return note("loading prompt history…")
	}
	if len(l.rows) == 0 {
		return note("no prompts recorded yet")
	}
	matches := l.matches()
	if len(matches) == 0 {
		return note("no prompt matches")
	}
	l.cursor = max(0, min(l.cursor, len(matches)-1))
	presentation.FitInput(&l.filter, width-3)
	lines := []string{st.Input(l.filter)}
	l.lines.Skip(1)
	visible = max(1, visible-1)
	first := max(0, l.cursor-visible+1)
	for i := first; i < min(len(matches), first+visible); i++ {
		row := l.rows[matches[i]]
		marker, style := "  ", st.Muted
		if i == l.cursor {
			marker, style = st.Value.Render(presentation.GlyphsFor(st.GlyphMode).SelectionGlyph+" "), st.Value
		}
		text := frame.RelSince(row.At) + " · " + originLabel(row.Sent, st.GlyphMode) + "  " + spawn.SavedPreview(row.Text, 1<<10)
		lines = append(lines, ansi.Truncate(marker+style.Render(text), max(1, width), "…"))
		l.lines.Show(i, 1)
	}
	return lines
}
