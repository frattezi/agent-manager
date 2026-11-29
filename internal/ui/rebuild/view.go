package rebuild

import (
	"fmt"
	"strings"
	"time"

	"github.com/YoanWai/agent-manager/internal/rebuild"
	uiframe "github.com/YoanWai/agent-manager/internal/ui/frame"
	"github.com/YoanWai/agent-manager/internal/ui/presentation"
	"github.com/YoanWai/agent-manager/internal/ui/surface"
	uitheme "github.com/YoanWai/agent-manager/internal/ui/theme"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

// chrome is what a card spends on its frame and padding either side.
const chrome = 8

func (s *Surface) View(h surface.Host, _ string) string {
	cols, _ := h.Size()
	width := uiframe.WideCardWidthFor(cols)
	inner := width - chrome
	var body string
	var hints [][2]string
	switch s.stage {
	case fetching:
		body = uitheme.SubtleStyle().Render("fetching origin/main…")
		hints = [][2]string{{"esc", "close"}}
	case fetchFailed:
		body = wrap(uitheme.ErrStyle(), s.err.Error(), inner) + "\n\n" + wrap(uitheme.MutedStyle(), "w builds "+s.checkout+" as it stands, which needs no network.", inner)
		hints = [][2]string{{"w", "build working tree"}, {"esc", "close"}}
	case ready:
		body = s.confirm(inner)
		hints = [][2]string{{"↵", "rebuild"}, {"w", "build working tree"}, {"esc", "close"}}
		if s.preview.FetchErr != nil {
			hints[0][1] = "rebuild last fetched"
		}
	default:
		body = s.progress(inner)
		switch s.stage {
		case running:
			hints = [][2]string{{"esc", "cancel"}}
			if s.journal.Installing() {
				hints = nil
			}
		case failed:
			hints = [][2]string{{"r", "retry"}}
			if s.journal.LogPath() != "" {
				hints = append(hints, [2]string{"o", "open log"})
			}
			hints = append(hints, [2]string{"esc", "dismiss"})
		}
	}
	return h.CardSized(width, "Rebuild", body, hints)
}

func wrap(style lipgloss.Style, text string, width int) string {
	return style.Width(max(width, 1)).Render(text)
}

func fact(label, value string) string {
	return uitheme.LabelStyle().Render(fmt.Sprintf("%-9s", label)) + uitheme.ValueStyle().Render(value)
}

func (s *Surface) confirm(inner int) string {
	p := s.preview
	fetched := "fetched at an unknown time"
	if !p.Fetched.IsZero() {
		fetched = "fetched " + Ago(time.Since(p.Fetched)) + " ago"
	}
	source := p.Branch
	if p.Origin != "" {
		source += " of " + p.Origin
	}
	var lines []string
	if p.FetchErr != nil {
		lines = append(lines, wrap(uitheme.WarnStyle(), "Fetching origin/main failed ("+p.FetchErr.Error()+"). ↵ builds the last fetched commit below, which may be behind.", inner), "")
	}
	lines = append(lines,
		fact("source", ansi.Truncate(source, inner-9, "…")),
		fact("", fetched),
		fact("commit", ansi.Truncate(p.Commit+"  "+p.Subject, inner-9, "…")),
		fact("stamp", p.Stamp),
		fact("running", s.outgoing+" — archived first, so a rollback restores it"),
	)
	if p.Foreign {
		lines = append(lines, "", wrap(uitheme.WarnStyle(), "This binary was not built from "+s.checkout+": it may have come from a package manager or a release download. The rebuild overwrites it, and the package manager will not know.", inner))
	}
	lines = append(lines, "",
		wrap(uitheme.MutedStyle(), "The build happens in a throwaway export of that commit: "+s.checkout+" and every uncommitted change in it are untouched. Your sessions keep running through the restart. w builds the working tree as it stands instead.", inner))
	return strings.Join(lines, "\n")
}

// Ago is a duration as the card names an age.
func Ago(d time.Duration) string {
	switch {
	case d < time.Minute:
		return "moments"
	case d < time.Hour:
		return fmt.Sprintf("%dm", int(d/time.Minute))
	case d < 48*time.Hour:
		return fmt.Sprintf("%dh", int(d/time.Hour))
	}
	return fmt.Sprintf("%dd", int(d/(24*time.Hour)))
}

func (s *Surface) progress(inner int) string {
	glyphs := presentation.GlyphsFor(s.root.GlyphMode())
	snap := s.journal.Snapshot()
	var lines []string
	switch s.source {
	case WorkingTree:
		lines = append(lines, wrap(uitheme.WarnStyle(), "Building the working tree of "+s.checkout+" as it stands, uncommitted changes included.", inner), "")
	case LastFetched:
		lines = append(lines, wrap(uitheme.WarnStyle(), "Building the last fetched origin/main, "+s.preview.Commit+", without fetching.", inner), "")
	}
	for _, row := range snap.Rows {
		var mark, detail string
		switch {
		case row.Pending:
			mark = uitheme.SubtleStyle().Render(glyphs.IdleGlyph)
			if s.stage == failed {
				detail = uitheme.SubtleStyle().Render(" not reached")
			}
		case row.State == rebuild.Running:
			mark = uitheme.WarnStyle().Render(glyphs.WorkingGlyph)
		case row.State == rebuild.Failed:
			mark = uitheme.ErrStyle().Render(glyphs.CrossGlyph)
		default:
			mark = uitheme.DoneStyle().Render(glyphs.FinishedGlyph)
		}
		if !row.Pending {
			detail = uitheme.SubtleStyle().Render(" " + duration(row.Elapsed))
			if row.Fact != "" {
				detail += "  " + uitheme.ValueStyle().Render(ansi.Truncate(row.Fact, max(inner-24, 8), "…"))
			}
		}
		lines = append(lines, mark+" "+uitheme.LabelStyle().Render(fmt.Sprintf("%-8s", row.Phase))+detail)
	}
	restart := uitheme.SubtleStyle().Render(glyphs.IdleGlyph)
	if s.installed {
		restart = uitheme.DoneStyle().Render(glyphs.WorkingGlyph)
	}
	lines = append(lines, restart+" "+uitheme.LabelStyle().Render("restart"))
	if len(snap.Tail) > 0 {
		lines = append(lines, "")
		for _, line := range snap.Tail {
			lines = append(lines, uitheme.SubtleStyle().Render(ansi.Truncate(line, inner, "…")))
		}
	}
	switch {
	case s.stage == failed && s.err != nil:
		lines = append(lines, "", wrap(uitheme.ErrStyle(), s.err.Error(), inner))
		if path := s.journal.LogPath(); path != "" {
			lines = append(lines, "", uitheme.LabelStyle().Render("log"), wrap(uitheme.ValueStyle(), path, inner))
		}
	case s.stage == cancelling:
		lines = append(lines, "", uitheme.WarnStyle().Render("cancelling…"))
	}
	return strings.Join(lines, "\n")
}

func duration(d time.Duration) string {
	if d < time.Second {
		return fmt.Sprintf("%dms", d.Milliseconds())
	}
	return fmt.Sprintf("%.1fs", d.Seconds())
}
