package ui

import (
	"strings"
	"time"

	"github.com/YoanWai/agent-manager/internal/keybind"
	uiframe "github.com/YoanWai/agent-manager/internal/ui/frame"
	"github.com/YoanWai/agent-manager/internal/ui/surface"
	uiusage "github.com/YoanWai/agent-manager/internal/ui/usage"
	tea "github.com/charmbracelet/bubbletea"
)

const usageCardMaxWidth = 76

// usageSurface is the usage card: the window stepper over every Login's Usage
// Windows and its totals across the stepped window.
type usageSurface struct {
	m   *Model
	win int
}

// openUsage opens the card and asks OpenCode for its first window. The usage
// meters setting off keeps it closed.
func (m *Model) openUsage() tea.Cmd {
	if m.prefs.hideUsage {
		return nil
	}
	s := &usageSurface{m: m}
	m.push(s)
	return s.ask()
}

func (s *usageSurface) now() time.Time {
	if s.m.services.now != nil {
		return s.m.services.now()
	}
	return time.Now()
}

// ask is the OpenCode totals the stepped window still lacks.
func (s *usageSurface) ask() tea.Cmd { return s.m.opencodeCardCmd(uiusage.Windows[s.win], s.now()) }

func (s *usageSurface) set(win int) tea.Cmd {
	s.win = win
	return s.ask()
}

func (s *usageSurface) Key(h surface.Host, msg tea.KeyMsg) (bool, tea.Cmd) {
	switch key := keybind.Normalize(msg.String()); key {
	case "esc":
		h.Pop()
	case "left", "h":
		return true, s.set(uiusage.Step(s.win, -1))
	case "right", "l", "tab":
		return true, s.set(uiusage.Step(s.win, 1))
	default:
		if action, _ := s.m.services.listKeys.ActionFor(key); action == keybind.Restore {
			h.Pop()
		}
	}
	return true, nil
}

func (s *usageSurface) Click(surface.Host, int) tea.Cmd { return nil }

// ClickAt takes the stepper's arrows and labels; the rest of the card is read.
func (s *usageSurface) ClickAt(_ surface.Host, col, line int) tea.Cmd {
	if line != 0 {
		return nil
	}
	stop, delta := uiusage.DrawStepper(s.win, s.m.prefs.glyphMode).Hit(col)
	switch {
	case stop >= 0:
		return s.set(stop)
	case delta != 0:
		return s.set(uiusage.Step(s.win, delta))
	}
	return nil
}

func (s *usageSurface) Wheel(_ surface.Host, arrow tea.KeyMsg) tea.Cmd {
	if arrow.Type == tea.KeyUp {
		return s.set(uiusage.Step(s.win, -1))
	}
	return s.set(uiusage.Step(s.win, 1))
}

func (s *usageSurface) View(h surface.Host, _ string) string {
	cols, _ := h.Size()
	width := min(max(cols-6, 24), usageCardMaxWidth)
	inner := uiframe.CardInnerWidth(width)
	win := uiusage.Windows[s.win]
	lines := append([]string{uiusage.DrawStepper(s.win, s.m.prefs.glyphMode).Text, ""}, uiusage.Body(s.m.usageCardRows(win, s.now()), inner)...)
	return h.CardSized(width, "AI usage · "+win.Label, strings.Join(lines, "\n"), s.hints())
}

func (s *usageSurface) hints() [][2]string {
	return [][2]string{{"h", "shorter window"}, {"l", "longer window"}, {s.m.listGlyph(keybind.Restore), "close"}, {"esc", "close"}}
}

func (s *usageSurface) Footer() [][2]string  { return nil }
func (s *usageSurface) Owner() surface.Owner { return surface.Manager }
func (s *usageSurface) Dismissible() bool    { return true }
func (s *usageSurface) Leave(surface.Host)   {}

var _ columnClicker = (*usageSurface)(nil)
