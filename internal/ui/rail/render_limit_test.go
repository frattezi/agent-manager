package rail

import (
	"strings"
	"testing"
	"time"

	"github.com/YoanWai/agent-manager/internal/keybind"
	"github.com/YoanWai/agent-manager/internal/ui/presentation"
	"github.com/YoanWai/agent-manager/internal/ui/theme"
)

func limitFrame(width int, mode presentation.GlyphMode, percent float64) string {
	g := presentation.GlyphsFor(mode)
	m := New(nil)
	m.Reconcile(Snapshot{Sessions: []Session{{ID: "a", Name: "alpha", Tool: "claude", Status: "idle", CreatedAt: time.Now(), LimitPercent: percent, LimitGlyph: g.LimitGlyph}}})
	frame := m.Render(RenderContext{GlyphMode: mode, Width: width, Height: 10, Theme: theme.Palettes[0], ListKeys: keybind.DefaultList()}, Frame{})
	return plain(frame)
}

func TestLimitMarkThresholds(t *testing.T) {
	for _, tc := range []struct {
		percent float64
		want    string
	}{{0, ""}, {79, ""}, {80, "⚑ 80%"}, {92, "⚑ 92%"}, {100, "⚑ 100%"}} {
		text := limitFrame(60, presentation.GlyphModeAdvanced, tc.percent)
		if tc.want == "" && strings.Contains(text, "⚑") || tc.want != "" && !strings.Contains(text, tc.want) {
			t.Fatalf("%v%%: want %q:\n%s", tc.percent, tc.want, text)
		}
	}
}

func TestLimitMarkPlainGlyphsAndNarrowWidth(t *testing.T) {
	if text := limitFrame(60, presentation.GlyphModeBasic, 92); !strings.Contains(text, "! 92%") {
		t.Fatalf("plain glyphs lost the mark:\n%s", text)
	}
	text := limitFrame(24, presentation.GlyphModeAdvanced, 92)
	if strings.Contains(text, "92%") || !strings.Contains(text, "idle") {
		t.Fatalf("a narrow row keeps the fact over the state:\n%s", text)
	}
}
