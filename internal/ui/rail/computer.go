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

// footHeader is a foot section's header row: the fold mark, the title and,
// while folded, the rollup on the same row.
func (r renderer) footHeader(kind RowKind, title string, folded, selected bool, rollup string) Line {
	pad := strings.Repeat(" ", railInset)
	style := r.palette.subtle.Bold(true)
	tone := r.palette.panel()
	if selected {
		style = lipgloss.NewStyle().Foreground(lipgloss.Color(r.ctx.Theme.Bright)).Bold(true)
		tone = r.palette.selected()
	}
	marker := r.glyphs().GroupOpenGlyph
	if folded {
		marker = r.glyphs().GroupClosedGlyph
	}
	head := pad + r.palette.subtle.Render(marker) + " " + style.Render(title)
	if folded && rollup != "" {
		room := r.ctx.Width - ansi.StringWidth(head) - 3
		if room > 0 {
			head += "  " + r.palette.subtle.Render(ansi.Truncate(rollup, room, "…"))
		}
	}
	return Line{Text: paint(head, r.ctx.Width, tone), Tone: tone, Hit: Selection{Kind: kind}, HitOK: true}
}

// foldedHeader adds a header to the foot, remembering where a click folds it.
func (r *renderer) foldedHeader(lines []Line, kind RowKind, title string, folded bool, rollup string) []Line {
	selected := r.model.cursor < len(r.model.rows) && r.model.rows[r.model.cursor].kind == kind
	r.frame.visible[Selection{Kind: kind}.key()] = true
	if !r.ctx.MouseDisabled {
		r.frame.Folds[Selection{Kind: kind}.key()] = 1 + railInset
	}
	return append(lines, r.footHeader(kind, title, folded, selected, rollup))
}

// footLines is what the foot holds: the full layout's single line as the
// root drew it, otherwise the AI usage section over the Computer usage
// header and its meters, each folding under its header.
func (r *renderer) footLines() []Line {
	var lines []Line
	if len(r.model.snapshot.Usage) > 0 {
		folded := r.model.UsageFolded()
		lines = r.foldedHeader(lines, UsageRow, "AI usage", folded, usageRollup(r.model.snapshot.Usage))
		if !folded {
			lines = append(lines, r.usageBlocks()...)
		}
	}
	if !r.model.snapshot.Computer {
		return append(lines, r.ctx.Foot...)
	}
	folded := r.model.ComputerFolded()
	lines = r.foldedHeader(lines, ComputerRow, "Computer usage", folded, r.ctx.FootRollup)
	if !folded {
		lines = append(lines, r.ctx.Foot...)
	}
	return lines
}
