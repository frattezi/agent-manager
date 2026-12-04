package frame

import (
	"slices"

	"github.com/YoanWai/agent-manager/internal/ui/presentation"
	"github.com/charmbracelet/lipgloss"
)

type FocusKeys struct {
	Detach      string
	Resize      string
	Review      string
	Editor      string
	SavedPrompt string
	// AgentSurface is the key that opens what the session asks, and is empty
	// while the session asks nothing.
	AgentSurface string
}

// Focus is a focused session's footer: whether its pane pages scrollback and
// draws its own mouse UI, and the pairs the surface over it adds ahead of the
// manager's keys. Bare is a surface whose own keys replace the manager's.
type Focus struct {
	Keys            FocusKeys
	PagesScrollback bool
	Mouse           bool
	Surface         [][2]string
	Bare            bool
}

// Footer is the footer's height rule: the base screen's tiers are what a
// transient tier pads to, and the full screen layout has no preview box to
// hold still.
type Footer struct {
	Mode        presentation.GlyphMode
	List        []Section
	Measurement Measurement
	Width       int
	// ListHeight is lazy: resting and full-layout footers need no padding.
	ListHeight func() int
	FullLayout bool
	ArrowStep  bool
}

func (f Footer) Layout() (LegendMode, int) { return f.Measurement.Mode, f.Measurement.Rows }

// ListLegend is the cursor row's tier alone while the view is the default.
// The tiers after it are signals of a view that is not: each one that has
// something to say takes the rows it needs below the first, and the first
// keeps the height the reference footers measured, so the screen only moves
// by the rows a signal occupies.
func (f Footer) ListLegend() Legend {
	mode, rows := f.Layout()
	badge, quiet := TitleStyles()
	cap := LiveCap(f.Mode)
	if len(f.List) == 0 {
		return Legend{}
	}
	paint := func(tiers []Section, rows int) Legend {
		if mode == Titled {
			bar, _ := PaintTitledLegend(tiers, f.Width, cap, badge, quiet, Separator())
			return bar
		}
		return PaintUntitledLegend(tiers, f.Width, cap, mode, rows)
	}
	first := paint(f.List[:1], rows)
	if mode != Titled {
		first.Text = presentation.PadToHeight(first.Text, rows)
	}
	var signals []Section
	for _, tier := range f.List[1:] {
		if len(tier.Parts(cap)) > 0 {
			signals = append(signals, tier)
		}
	}
	if len(signals) == 0 {
		return first
	}
	var rest Legend
	if mode == Titled {
		rest = paint(signals, rows)
	} else {
		need := untitledRows(signals, f.Width, cap, mode)
		if need < 0 {
			need = untitledRows(signals, f.Width, cap, Bare)
		}
		rest = PaintNarrowLegend(signals, f.Width, cap, mode, need)
	}
	first.Hits = append(first.Hits, rest.Hits.Moved(0, lipgloss.Height(first.Text))...)
	first.Text += "\n" + rest.Text
	return first
}

// Transient paints one tier at the list footer's height: the footer sets the
// preview box, and a box that moves resizes every session's pane, which costs
// an agent drawing on the normal screen a full transcript redraw. The full
// screen layout has no preview box to hold still, so a tier there takes the
// one row it needs and hands the rest to the body.
func (f Footer) Transient(tier Section) Legend {
	var painted Legend
	mode, rows := f.Layout()
	badge, quiet := TitleStyles()
	listHeight := 0
	if !f.FullLayout {
		listHeight = f.ListHeight()
	}
	// A footer at rest is one row, and a tier that took a second would move
	// the preview box under every session's pane, so it is cut and marked.
	if listHeight == 1 {
		tier.OneLine = true
	}
	if mode == Titled {
		painted, _ = PaintTitledLegend([]Section{tier}, f.Width, LiveCap(f.Mode), badge, quiet, Separator())
	} else {
		painted = PaintNarrowLegend([]Section{tier}, f.Width, LiveCap(f.Mode), mode, rows)
	}
	if f.FullLayout {
		return painted
	}
	painted.Text = presentation.PadToHeight(painted.Text, listHeight)
	return painted
}

// Focused is the tier the manager keeps while the agent has the rest. A click
// on the list only leaves focus where the list is painted, so the full screen
// layout names the button and the key alone; the app's own tiers drop out,
// since they would name keys the agent receives.
func (f Footer) Focused(focus Focus) Section {
	back := focus.Keys.Detach
	if !f.FullLayout {
		back += " / click the list"
	}
	back += " / mouse back"
	pairs := [][2]string{{back, "back"}}
	if focus.Keys.AgentSurface != "" {
		pairs = append(pairs, [2]string{focus.Keys.AgentSurface, "open what it asks"})
	}
	if f.ArrowStep {
		label := "prompt start: back"
		if f.FullLayout && focus.PagesScrollback {
			label = "back"
		}
		pairs = append(pairs, [2]string{presentation.NavigationLabel(f.Mode, "←"), label})
	}
	if focus.Keys.Review != "" {
		pairs = append(pairs, [2]string{focus.Keys.Review, "review"})
	}
	if focus.Keys.Editor != "" {
		pairs = append(pairs, [2]string{focus.Keys.Editor, "editor"})
	}
	// Full screen has no divider to move, and its footer keeps one row.
	if focus.Keys.Resize != "" && !f.FullLayout {
		pairs = append(pairs, [2]string{focus.Keys.Resize, "resize"})
	}
	saved := focus.Keys.SavedPrompt
	if !focus.Bare {
		pairs = append(focus.Surface, pairs...)
		saved = ""
	}
	savedAt := len(pairs)
	if focus.PagesScrollback {
		pairs = append(pairs, [2]string{"pgup/pgdn", "scroll"})
	}
	if focus.Mouse {
		pairs = append(pairs, [2]string{"click / alt+drag", "agent UI"})
	}
	tier := Section{Title: "Focused", Pairs: pairs}
	if saved == "" {
		return tier
	}
	// Full layout keeps a one-row footer; the key map still names this key.
	withSaved := Section{Title: "Focused", Pairs: slices.Insert(slices.Clone(pairs), savedAt, [2]string{saved, "saved prompts"})}
	if f.FullLayout && lipgloss.Height(f.Transient(withSaved).Text) > lipgloss.Height(f.Transient(tier).Text) {
		return tier
	}
	return withSaved
}
