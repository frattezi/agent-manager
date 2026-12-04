package ui

import (
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"github.com/YoanWai/agent-manager/internal/keybind"
	"github.com/YoanWai/agent-manager/internal/ui/attention"
	"github.com/YoanWai/agent-manager/internal/ui/presentation"
	uitheme "github.com/YoanWai/agent-manager/internal/ui/theme"
)

// attentionChip is the header's reading of how many rows need the owner
// across the sections, and the hit a click on it presses: the jump key.
// With nothing waiting it is a quiet reading with no key to press.
func (m *Model) attentionChip() (string, keyHits) {
	list := m.rail.Attention()
	fill := uitheme.ChipStyle().GetBackground()
	pad := lipgloss.NewStyle().Background(fill).Render(" ")
	waiting, failed := list.Counts()
	loginText, loginState, near := list.Usage()
	label := m.listGlyph(keybind.NextAttention)
	narrow := presentation.Narrow(m.layout.width)
	if waiting+failed == 0 && !near || label == "" {
		return pad + uitheme.MutedStyle().Background(fill).Render(list.ReadingFor(narrow)) + pad, nil
	}
	style := uitheme.MutedStyle()
	if failed > 0 {
		style = lipgloss.NewStyle().Foreground(uitheme.ColorErrored())
	} else if waiting > 0 {
		style = lipgloss.NewStyle().Foreground(uitheme.ColorWaiting())
	}
	key := uitheme.KeyStyle().Background(fill).Render(label)
	chip := pad + key + pad
	if waiting+failed > 0 {
		chip += style.Background(fill).Render(list.ReadingFor(narrow))
	}
	if near {
		color := uitheme.ColorWorking()
		if loginState == attention.Failed {
			color = uitheme.ColorErrored()
		}
		if waiting+failed > 0 {
			chip += uitheme.MutedStyle().Background(fill).Render(" · ")
		}
		chip += lipgloss.NewStyle().Foreground(color).Background(fill).Render(loginText)
	}
	chip += pad
	return chip, keyHits{}.Add(0, ansi.StringWidth(chip), 0, label)
}
