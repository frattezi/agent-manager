package ui

import (
	"fmt"
	"github.com/YoanWai/agent-manager/internal/keybind"
	uiframe "github.com/YoanWai/agent-manager/internal/ui/frame"
	uihelp "github.com/YoanWai/agent-manager/internal/ui/help"
	uinotices "github.com/YoanWai/agent-manager/internal/ui/notices"
	"github.com/YoanWai/agent-manager/internal/ui/presentation"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"testing"
)

func narrowFooterModel(t *testing.T) *Model {
	t.Helper()
	m := buildModel(t)
	if err := m.services.store.CreateGroup("narrow-group", ""); err != nil {
		t.Fatal(err)
	}
	m.applyCmd(t, m.refreshCmd())
	createSession(t, m, "narrow", t.TempDir(), "")
	return m
}
func TestListFooterLayoutAcrossViewStates(t *testing.T) {
	m := narrowFooterModel(t)
	m.selectSessionRow(t, "narrow")
	for _, glyph := range []presentation.GlyphMode{presentation.GlyphModeAdvanced, presentation.GlyphModeBasic} {
		m.prefs.glyphMode = glyph
		for _, width := range []int{10, 12, 15, 20, 28, 30, 35, 40, 60, 80, 100} {
			m.layout.width, m.layout.height = width, 40
			m.rail.SetArchived(false)
			m.rail.SetCollapsed("narrow-group", false)
			m.rail.SetFilteringAttention(false)
			m.rail.SetHideEmptyGroups(false)
			m.rebuildRows()
			m.selectSessionRow(t, "narrow")
			wantMode, wantRows := m.footerOf().Layout()
			states := []func(){func() { m.selectGroupRow(t, "narrow-group") }, func() { m.release.FeedPending = true }, func() { m.rail.SetCollapsed("narrow-group", true) }, func() { m.rail.SetArchived(true) }, func() { m.rail.SetArchived(false) }, func() { m.rail.SetFilteringAttention(true) }, func() { m.rail.SetHideEmptyGroups(true) }, func() { m.release.FeedPending = false }, func() { resetRailModel(m) }}
			for i, change := range states {
				change()
				gotMode, gotRows := m.footerOf().Layout()
				if gotMode != wantMode || gotRows != wantRows {
					t.Fatalf("%s/%d/state%d layout=%d,%d want %d,%d", glyph, width, i, gotMode, gotRows, wantMode, wantRows)
				}
				// The row tier alone is the footer at rest. A titled one with no row under the cursor is shorter, never taller;
				// a scope line adds the rows it needs, never more than the widest tier measured.
				rowOnly := m.footerOf()
				rowOnly.List = rowOnly.List[:1]
				resting := lipgloss.Height(rowOnly.ListLegend().Text)
				if resting > wantRows || (wantMode != uiframe.Titled && resting != wantRows) {
					t.Fatalf("%s/%d/state%d mode=%d resting footer height=%d want %d\n%s", glyph, width, i, wantMode, resting, wantRows, rowOnly.ListLegend().Text)
				}
				if got := lipgloss.Height(m.listFooter()); got < resting || got > resting+wantRows {
					t.Fatalf("%s/%d/state%d mode=%d footer height=%d, resting %d, scope rows at most %d\n%s", glyph, width, i, wantMode, got, resting, wantRows, m.listFooter())
				}
				for _, tier := range []legendSection{{Title: "Resize", Pairs: [][2]string{{"←→", "nudge"}, {"enter", "set"}, {"esc", "cancel"}}}, {Title: "Rename", Pairs: [][2]string{{"enter", "save"}, {"esc", "cancel"}}}, {Title: "Focused", Pairs: [][2]string{{"ctrl+q", "back"}}}} {
					if got := lipgloss.Height(m.transientFooter(tier).Text); got < lipgloss.Height(m.listFooter()) || got > max(lipgloss.Height(m.listFooter()), wantRows) {
						t.Fatalf("%s footer height=%d want %d to %d", tier.Title, got, lipgloss.Height(m.listFooter()), max(lipgloss.Height(m.listFooter()), wantRows))
					}
				}
			}
		}
	}
}
func TestNarrowFooterKeepsTheBodyAtShortHeights(t *testing.T) {
	m := narrowFooterModel(t)
	m.selectSessionRow(t, "narrow")
	for _, height := range []int{8, 12, 16} {
		for _, width := range []int{10, 15, 30} {
			m.layout.width, m.layout.height = width, height
			if got := lipgloss.Height(m.listFooter()); got > max(uiframe.MaxRows, (height-m.listChromeRows()-1)/2) {
				t.Fatalf("%dx%d footer too tall: %d", width, height, got)
			}
			if body := m.listBodyHeight(); body < 3 {
				t.Fatalf("%dx%d body=%d", width, height, body)
			}
		}
	}
}
func TestNarrowListFooterKeepsConfiguredActionKeys(t *testing.T) {
	for _, glyph := range []presentation.GlyphMode{presentation.GlyphModeAdvanced, presentation.GlyphModeBasic} {
		for _, width := range []int{12, 20, 28} {
			for _, binding := range []struct{ action, key string }{{keybind.Messages, "pgup"}, {keybind.Help, "up"}} {
				t.Run(fmt.Sprintf("%s/%d/%s", glyph, width, binding.action), func(t *testing.T) {
					m := narrowFooterModel(t)
					m.prefs.glyphMode = glyph
					m.layout.width, m.layout.height = width, 60
					if binding.key == "up" {
						m.services.listKeys = m.services.listKeys.With(keybind.Up, keybind.Keys())
					}
					m.services.listKeys = m.services.listKeys.With(binding.action, bindingOf(t, binding.key))
					m.release.FeedPending = binding.action == keybind.Messages
					m.selectSessionRow(t, "narrow")
					preparedView(m)
					var hit keyHit
					found := false
					for _, candidate := range m.layout.keyHits {
						if candidate.Key.String() == binding.key {
							hit = candidate
							found = true
							break
						}
					}
					if !found {
						t.Fatalf("no hit for %s=%s: %s", binding.action, binding.key, m.listFooter())
					}
					check := func() {
						var ok bool
						switch binding.action {
						case keybind.Messages:
							_, ok = surfaceOf[*uinotices.Surface](m)
						case keybind.Help:
							_, ok = surfaceOf[*uihelp.Surface](m)
						}
						if !ok {
							t.Fatalf("%s surface did not open", binding.action)
						}
					}
					m = leftClick(m, hit.X0, hit.Y)
					check()
					m.handleKey(tea.KeyMsg{Type: tea.KeyEsc})
					key := tea.KeyMsg{Type: tea.KeyPgUp}
					if binding.key == "up" {
						key.Type = tea.KeyUp
					}
					m.handleKey(key)
					check()
				})
			}
		}
	}
}
