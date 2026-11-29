package rail

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

// ComputerFold is the Computer usage section's fold, saved the way RunsFold is.
var ComputerFold = HostFold{Path: "computer"}

// ComputerFolded is whether the foot's meters are folded into the header.
func (m Model) ComputerFolded() bool { return m.hostFolds[ComputerFold] }

// computerHeader is the foot's header row: the fold mark, the title and,
// while folded, the rollup on the same row.
func (r renderer) computerHeader(selected bool, rollup string) Line {
	pad := strings.Repeat(" ", railInset)
	style := r.palette.subtle.Bold(true)
	tone := r.palette.panel()
	if selected {
		style = lipgloss.NewStyle().Foreground(lipgloss.Color(r.ctx.Theme.Bright)).Bold(true)
		tone = r.palette.selected()
	}
	marker := r.glyphs().GroupOpenGlyph
	folded := r.model.ComputerFolded()
	if folded {
		marker = r.glyphs().GroupClosedGlyph
	}
	head := pad + r.palette.subtle.Render(marker) + " " + style.Render("Computer usage")
	if folded && rollup != "" {
		room := r.ctx.Width - ansi.StringWidth(head) - 3
		if room > 0 {
			head += "  " + r.palette.subtle.Render(ansi.Truncate(rollup, room, "…"))
		}
	}
	return Line{Text: paint(head, r.ctx.Width, tone), Tone: tone, Hit: Selection{Kind: ComputerRow}, HitOK: true}
}

// footLines is what the foot holds: the full layout's single line as the
// root drew it, otherwise the Computer usage header over its meters while
// they are open.
func (r *renderer) footLines() []Line {
	if !r.model.snapshot.Computer {
		return append([]Line(nil), r.ctx.Foot...)
	}
	selected := len(r.model.rows) > 0 && r.model.cursor == len(r.model.rows)-1 && r.model.rows[r.model.cursor].kind == ComputerRow
	lines := []Line{r.computerHeader(selected, r.ctx.FootRollup)}
	r.frame.visible[Selection{Kind: ComputerRow}.key()] = true
	if !r.ctx.MouseDisabled {
		r.frame.Folds[Selection{Kind: ComputerRow}.key()] = 1 + len(strings.Repeat(" ", railInset))
	}
	if !r.model.ComputerFolded() {
		lines = append(lines, r.ctx.Foot...)
	}
	return lines
}
