package rail

import (
	"strings"
	"testing"

	"github.com/YoanWai/agent-manager/internal/keybind"
	"github.com/YoanWai/agent-manager/internal/ui/presentation"
	"github.com/YoanWai/agent-manager/internal/ui/theme"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

var usageLogins = []UsageLogin{
	{Label: "claude@work", Windows: []UsageWindow{{Label: "5h", Percent: 64, Reset: "14:20"}, {Label: "7d", Percent: 92, Reset: "Thu"}}},
	{Label: "claude", Aged: true, Age: "40m ago", Windows: []UsageWindow{{Label: "5h", Percent: 20, Reset: "09:00"}}},
}

func usageRail(width int, mode presentation.GlyphMode, logins []UsageLogin) (Model, Frame) {
	m := New(nil)
	m.Reconcile(Snapshot{Computer: true, Usage: logins, Sessions: []Session{{ID: "a", Name: "alpha", Status: "idle"}}})
	return m, renderUsage(m, width, mode)
}

func renderUsage(m Model, width int, mode presentation.GlyphMode) Frame {
	return m.Render(RenderContext{
		GlyphMode: mode, Width: width, Height: 24, Theme: theme.Palettes[0],
		ListKeys: keybind.DefaultList(), Foot: []Line{{Text: "  cpu   42%"}, {}}, FootRollup: "cpu 24% · mem 87%",
	}, Frame{})
}

func TestUsageSectionOpenShowsGaugesAgeAndSitsAboveComputer(t *testing.T) {
	_, frame := usageRail(48, presentation.GlyphModeAdvanced, usageLogins)
	text := plain(frame)
	for _, want := range []string{"AI usage", "claude@work", "5h", " 64%", "↻14:20", " 92%", "↻Thu", " 20% · 40m ago"} {
		if !strings.Contains(text, want) {
			t.Fatalf("missing %q:\n%s", want, text)
		}
	}
	if strings.Index(text, "AI usage") > strings.Index(text, "Computer usage") {
		t.Fatalf("AI usage is not above Computer usage:\n%s", text)
	}
	if strings.Contains(text, "↻09:00") {
		t.Fatalf("an aged Reading shows a reset as if it were live:\n%s", text)
	}
}

func TestUsageGaugeFillStates(t *testing.T) {
	cases := map[float64]string{79: theme.Palettes[0].Finished, 80: theme.Palettes[0].Waiting, 99: theme.Palettes[0].Waiting, 100: theme.Palettes[0].Errored}
	for percent, color := range cases {
		m, _ := usageRail(48, presentation.GlyphModeAdvanced, []UsageLogin{{Label: "claude", Windows: []UsageWindow{{Label: "5h", Percent: percent, Reset: "14:20"}}}})
		r := renderer{model: m, ctx: RenderContext{Width: 48, Theme: theme.Palettes[0]}, palette: newPalette(theme.Palettes[0])}
		bar := r.usageGauge(percent, 10, color)
		want := lipglossFg(color, strings.Repeat(presentation.ChromeFor(presentation.GlyphModeAdvanced).RuleGlyph, int(percent/10+0.5)))
		if !strings.Contains(bar, want) {
			t.Fatalf("%v%%: fill is not in %s", percent, color)
		}
	}
}

func TestUsageRollupNamesTheLoginClosestToItsLimit(t *testing.T) {
	m, _ := usageRail(48, presentation.GlyphModeAdvanced, usageLogins)
	m.hostFolds[UsageFold] = true
	g := presentation.GlyphsFor(presentation.GlyphModeAdvanced)
	text := plain(renderUsage(m, 60, presentation.GlyphModeAdvanced))
	if !strings.Contains(text, g.GroupClosedGlyph+" AI usage  claude@work 92% ↻Thu") || strings.Contains(text, "↻14:20") {
		t.Fatalf("folded rollup:\n%s", text)
	}
}

func TestUsageSectionAbsentWithoutReadings(t *testing.T) {
	_, frame := usageRail(48, presentation.GlyphModeAdvanced, nil)
	if strings.Contains(plain(frame), "AI usage") {
		t.Fatal("section shown with no Readings")
	}
}

func TestUsageNarrowAndPlainGlyphs(t *testing.T) {
	for _, mode := range []presentation.GlyphMode{presentation.GlyphModeBasic, presentation.GlyphModeAdvanced} {
		for _, width := range []int{12, 20, 30, 80} {
			_, frame := usageRail(width, mode, usageLogins)
			for _, line := range frame.Lines {
				if w := ansi.StringWidth(line.Text); w > width {
					t.Fatalf("%s width %d: %d wide: %q", mode, width, w, ansi.Strip(line.Text))
				}
			}
		}
	}
}

func TestUsageFoldsByKeyAndMouseAndSurvivesRestart(t *testing.T) {
	m, frame := usageRail(48, presentation.GlyphModeAdvanced, usageLogins)
	usageIndex := len(m.rows) - 2
	m.cursor = usageIndex
	if _, ok := m.Update(tea.KeyMsg{Type: tea.KeyEnter}, frame, keyCtx()); !ok || !m.UsageFolded() {
		t.Fatal("enter did not fold the section")
	}
	next := New(nil)
	next.RestoreHostFolds(m.HostCollapsed())
	if !next.UsageFolded() {
		t.Fatal("fold did not restore")
	}
	frame = renderUsage(m, 48, presentation.GlyphModeAdvanced)
	m.cursor = 0
	press := tea.MouseMsg{X: 20, Y: frame.FootStart, Action: tea.MouseActionPress, Button: tea.MouseButtonLeft}
	if d := m.Mouse(press, frame, MouseContext{DividerX: 60}); !d.Consumed || m.UsageFolded() {
		t.Fatalf("click on the header did not unfold it (folded=%v)", m.UsageFolded())
	}
}

func lipglossFg(color, text string) string {
	return lipgloss.NewStyle().Foreground(lipgloss.Color(color)).Render(text)
}

func TestUsageCardOpensByKeyOnTheHeaderAndByClickOnABlock(t *testing.T) {
	m, frame := usageRail(48, presentation.GlyphModeAdvanced, usageLogins)
	header := frame.FootStart
	m.cursor = m.rowIndex(Selection{Kind: UsageRow}.key())
	d, ok := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("u")}, frame, keyCtx())
	if !ok || d.Intent.Kind != OpenUsage {
		t.Fatalf("u on the AI usage header = %+v, want OpenUsage", d.Intent)
	}
	m.cursor = 0
	click := func(y int) Decision {
		return m.Mouse(tea.MouseMsg{X: 8, Y: y, Action: tea.MouseActionPress, Button: tea.MouseButtonLeft}, frame, MouseContext{DividerX: 60})
	}
	if d := click(header + 1); d.Intent.Kind != OpenUsage || m.UsageFolded() {
		t.Fatalf("click on a Login block = %+v folded=%v, want the card", d.Intent, m.UsageFolded())
	}
	if d := click(header); d.Intent.Kind == OpenUsage || !m.UsageFolded() {
		t.Fatalf("click on the header must fold, not open the card (folded=%v)", m.UsageFolded())
	}
}
