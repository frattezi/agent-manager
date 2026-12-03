package rail

import (
	"strconv"

	"github.com/charmbracelet/lipgloss"
)

// renderOlderArchived is the one line the archived view folds Sessions older
// than ArchivedFoldAfter under; it unfolds in place.
func (r renderer) renderOlderArchived(row treeRow, selected bool, width int, pad, background string) renderedTreeRow {
	style := r.palette.subtle
	if selected {
		style = lipgloss.NewStyle().Foreground(lipgloss.Color(r.ctx.Theme.Bright))
	}
	marker := r.glyphs().GroupOpenGlyph
	if r.model.rowFolded(row) {
		marker = r.glyphs().GroupClosedGlyph
	}
	head := pad + r.palette.subtle.Render(marker) + " " + style.Render(strconv.Itoa(row.older)+" archived over 30 days ago")
	return renderedTreeRow{text: paint(head, width, background), handleX: -1, foldX: len(pad)}
}
