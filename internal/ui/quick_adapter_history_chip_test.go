package ui

import (
	"strings"
	"testing"

	"github.com/YoanWai/agent-manager/internal/ui/presentation"
	uiquick "github.com/YoanWai/agent-manager/internal/ui/quick"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

func chipFrame(m *Model) string { return ansi.Strip(preparedView(m)) }

func TestQuickHistoryChipStatesAndClicks(t *testing.T) {
	t.Parallel()
	for _, mode := range []presentation.GlyphMode{presentation.GlyphModeAdvanced, presentation.GlyphModeBasic} {
		m := buildModel(t)
		m.prefs.glyphMode = mode
		m.layout.width, m.layout.height = 100, 30
		createSession(t, m, "target", t.TempDir(), "")
		m.selectSessionRow(t, "target")
		glyph := presentation.GlyphsFor(mode).HistoryGlyph

		m.runBatch(t, m.openQuickModeReadingHistory())
		m.prefs.glyphMode = mode
		if frame := chipFrame(m); strings.Contains(frame, glyph+" history") {
			t.Fatalf("%s: a chip drew with nothing recorded:\n%s", mode, frame)
		}
		m.handleQuickKey(tea.KeyMsg{Type: tea.KeyEsc})

		for _, text := range []string{"first", "second", "third"} {
			if err := m.services.store.RecordPrompt(text, text != "second"); err != nil {
				t.Fatal(err)
			}
		}
		m.runBatch(t, m.openQuickModeReadingHistory())
		m.prefs.glyphMode = mode
		if frame := chipFrame(m); !strings.Contains(frame, glyph+" history 3") {
			t.Fatalf("%s: no count chip:\n%s", mode, frame)
		}

		_, load := m.handleQuickKey(tea.KeyMsg{Type: tea.KeyShiftUp})
		m.runBatch(t, load)
		m.handleQuickKey(tea.KeyMsg{Type: tea.KeyShiftUp})
		if frame := chipFrame(m); !strings.Contains(frame, glyph+" history 2/3 · closed") || !strings.Contains(frame, "never sent") {
			t.Fatalf("%s: walking chip wrong:\n%s", mode, frame)
		}
		m.handleQuickKey(tea.KeyMsg{Type: tea.KeyShiftDown})
		m.handleQuickKey(tea.KeyMsg{Type: tea.KeyShiftDown})
		if frame := chipFrame(m); !strings.Contains(frame, glyph+" history 3 · your draft") {
			t.Fatalf("%s: draft chip wrong:\n%s", mode, frame)
		}

		click := func() {
			t.Helper()
			for _, hit := range m.quick().Hits() {
				if hit.Action == uiquick.ClickHistoryChip {
					m = leftClick(m, m.quick().OriginX+hit.X0, m.quick().OriginY+hit.Line)
					return
				}
			}
			t.Fatalf("%s: no chip hit", mode)
		}
		click()
		if !m.quick().Bar.HistoryListOpen() {
			t.Fatalf("%s: click did not open the list", mode)
		}
		m.handleQuickKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("thi")})
		if frame := chipFrame(m); !strings.Contains(frame, "1 of 3 match") {
			t.Fatalf("%s: filter chip wrong:\n%s", mode, frame)
		}
		click()
		if m.quick().Bar.HistoryListOpen() {
			t.Fatalf("%s: second click did not close the list", mode)
		}
	}
}
