package rail

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"github.com/YoanWai/agent-manager/internal/ui/presentation"
)

// UsageFold is the AI usage section's fold, saved the way ComputerFold is.
var UsageFold = HostFold{Path: "usage"}

// UsageFolded is whether the AI usage section is folded into its header.
func (m Model) UsageFolded() bool { return m.hostFolds[UsageFold] }

// UsageLogin is one Login's Usage Windows: claude@work, or claude under no
// profile. Aged marks a Reading taken while none of its sessions runs; Age
// then says how long ago.
type UsageLogin struct {
	Label string
	Aged  bool
	Age   string
	// Today is the Login's cost recorded today, already formatted.
	Today string
	// Limits says why the block has no windows: a CLI with no documented
	// limits interface reads "limits not supported".
	Limits string
	// Unavailable is why the Login's source failed; its last Today stays,
	// aged by TodayAge.
	Unavailable string
	TodayAge    string
	Windows     []UsageWindow
}

// UsageWindow is one Usage Window, labelled by its own length, with the
// reset time already formatted.
type UsageWindow struct {
	Label   string
	Percent float64
	Reset   string
}

const (
	UsageWaitingFrom = 80
	UsageErroredAt   = 100
	usageBarCells    = 10
	// usageFixedCells is what a gauge line spends besides its bar and tail.
	usageFixedCells = 16
)

// usageRollup names the Login closest to its limit: its fullest window.
func usageRollup(logins []UsageLogin) string {
	best, bestWindow, found := UsageLogin{}, UsageWindow{}, false
	for _, login := range logins {
		for _, w := range login.Windows {
			if !found || w.Percent > bestWindow.Percent {
				best, bestWindow, found = login, w, true
			}
		}
	}
	if !found {
		return ""
	}
	rollup := fmt.Sprintf("%s %.0f%%", best.Label, bestWindow.Percent)
	if best.Aged {
		return rollup + " · " + best.Age
	}
	return rollup + " ↻" + bestWindow.Reset
}

// usageBlocks is one block per Login: its label over one gauge per window.
func (r renderer) usageBlocks() []Line {
	card := Selection{Kind: UsageRow, Card: true}
	pad := strings.Repeat(" ", railInset)
	theme := r.palette.theme
	var lines []Line
	for _, login := range r.model.snapshot.Usage {
		label := r.palette.value
		if login.Aged {
			label = r.palette.muted
		}
		lines = append(lines, Line{Text: ansi.Truncate(pad+"  "+label.Render(login.Label), r.ctx.Width, "…")})
		for _, w := range login.Windows {
			color := theme.Finished
			switch {
			case login.Aged:
				color = theme.Dim
			case w.Percent >= UsageErroredAt:
				color = theme.Errored
			case w.Percent >= UsageWaitingFrom:
				color = theme.Waiting
			}
			// The bar gives up cells before the age or reset it sits beside is cut.
			tail := r.palette.subtle.Render(" ↻" + w.Reset)
			if login.Aged {
				tail = r.palette.muted.Render(" · " + login.Age)
			}
			cells := min(usageBarCells, max(r.ctx.Width-usageFixedCells-ansi.StringWidth(tail), 3))
			text := pad + "    " + r.palette.subtle.Render(fmt.Sprintf("%-3s", w.Label)) + " " +
				r.usageGauge(w.Percent, cells, color) + " " + lipgloss.NewStyle().Foreground(lipgloss.Color(color)).Render(fmt.Sprintf("%3.0f%%", w.Percent)) + tail
			lines = append(lines, Line{Text: ansi.Truncate(text, r.ctx.Width, "…")})
		}
		if login.Limits != "" {
			lines = append(lines, Line{Text: ansi.Truncate(pad+"    "+r.palette.muted.Render(login.Limits), r.ctx.Width, "…")})
		}
		if login.Today != "" {
			today := "today " + login.Today
			if login.TodayAge != "" {
				today += " · " + login.TodayAge
			}
			lines = append(lines, Line{Text: ansi.Truncate(pad+"    "+r.palette.subtle.Render(today), r.ctx.Width, "…")})
		}
		if login.Unavailable != "" {
			lines = append(lines, Line{Text: ansi.Truncate(pad+"    "+r.palette.muted.Render("unavailable ("+login.Unavailable+")"), r.ctx.Width, "…")})
		}
	}
	for i := range lines {
		lines[i].Hit, lines[i].HitOK = card, true
	}
	return append(lines, Line{})
}

func (r renderer) usageGauge(percent float64, cells int, color string) string {
	filled := int(min(max(percent, 0), 100)/100*float64(cells) + 0.5)
	glyph := presentation.ChromeFor(r.ctx.GlyphMode).RuleGlyph
	return lipgloss.NewStyle().Foreground(lipgloss.Color(color)).Render(strings.Repeat(glyph, filled)) +
		lipgloss.NewStyle().Foreground(lipgloss.Color(r.palette.theme.Overlay)).Render(strings.Repeat(glyph, cells-filled))
}
