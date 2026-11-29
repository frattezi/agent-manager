package overview

import (
	"strings"

	"github.com/YoanWai/agent-manager/internal/ui/presentation"
)

// DrawMetrics renders one Project's metrics card body at width: the header, the
// finished-per-period chart, the pull-request funnel, the Run-time
// distribution and the Project's rules. Every line is at most width cells wide.
func DrawMetrics(project Project, width int, mode presentation.GlyphMode, palette Palette) []string {
	p := painter{palette: palette, basic: mode == presentation.GlyphModeBasic, glyphs: presentation.GlyphsFor(mode)}
	color := palette.Bright
	if len(palette.Swatches) > 0 {
		color = palette.Swatches[ColorIndex(project.Name, len(palette.Swatches))]
	}
	rows := wrap(p.fg(color).Bold(true).Render(project.Name)+"  "+p.badge(project.Mode), width)
	rows = append(rows, "")
	rows = append(rows, p.throughput(project, width)...)
	rows = append(rows, "")
	rows = append(rows, p.funnel(project.Funnel, width)...)
	rows = append(rows, "", p.durations(project.Durations, width), "")
	rows = append(rows, p.label("Rules"))
	var facts []string
	if project.Base != "" {
		facts = append(facts, "base "+project.Base)
	}
	facts = append(facts, "Ticket Gate "+project.TicketGate, gate(project.Merge))
	for _, fact := range facts {
		rows = append(rows, wrap(fact, width)...)
	}
	return strings.Split(strings.Join(rows, "\n"), "\n")
}
