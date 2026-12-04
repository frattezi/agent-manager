package ui

import (
	"strconv"
	"strings"
	"time"

	"github.com/YoanWai/agent-manager/internal/keybind"
	uiframe "github.com/YoanWai/agent-manager/internal/ui/frame"
	uioverview "github.com/YoanWai/agent-manager/internal/ui/overview"
	"github.com/YoanWai/agent-manager/internal/ui/surface"
	uitheme "github.com/YoanWai/agent-manager/internal/ui/theme"
	tea "github.com/charmbracelet/bubbletea"
)

const metricsCardMaxWidth = 76

// metricsSurface is the Runs Overview's metrics card: one Project's charts
// and rules, stepped from Project to Project. It reads the Overview live, so
// the window and the Runs it counts are the ones the body uses.
type metricsSurface struct {
	m       *Model
	project int
}

func (m *Model) openMetrics() {
	m.push(&metricsSurface{m: m})
}

func (s *metricsSurface) projects() []uioverview.Project {
	m := s.m
	computed := uioverview.Compute(m.workspace.runs.list, m.workspace.overview.window, time.Now(), m.heldTickets(), m.workspace.runs.solved)
	return uioverview.WithStages(computed, m.stageCounts()).Projects
}

func (s *metricsSurface) step(delta, count int) {
	if count > 0 {
		s.project = (s.project + delta + count) % count
	}
}

func (s *metricsSurface) Key(h surface.Host, msg tea.KeyMsg) (bool, tea.Cmd) {
	switch key := keybind.Normalize(msg.String()); key {
	case "esc":
		h.Pop()
	case "up", "k":
		s.step(-1, len(s.projects()))
	case "down", "j":
		s.step(1, len(s.projects()))
	default:
		if action, _ := s.m.services.listKeys.ActionFor(key); action == keybind.Move {
			h.Pop()
		}
	}
	return true, nil
}

// Click steps to the next Project; the wheel steps either way, and the foot's
// keys close the card.
func (s *metricsSurface) Click(surface.Host, int) tea.Cmd {
	s.step(1, len(s.projects()))
	return nil
}

func (s *metricsSurface) Wheel(_ surface.Host, arrow tea.KeyMsg) tea.Cmd {
	count := len(s.projects())
	if arrow.Type == tea.KeyUp {
		s.step(-1, count)
	} else {
		s.step(1, count)
	}
	return nil
}

func (s *metricsSurface) View(h surface.Host, _ string) string {
	cols, _ := h.Size()
	width := min(max(cols-6, 24), metricsCardMaxWidth)
	inner := uiframe.CardInnerWidth(width)
	projects := s.projects()
	title := "Metrics · " + s.m.workspace.overview.window.Label()
	var body string
	if len(projects) == 0 {
		body = uitheme.MutedStyle().Render("No Runs in this window")
	} else {
		s.project = min(s.project, len(projects)-1)
		title += " · " + strconv.Itoa(s.project+1) + "/" + strconv.Itoa(len(projects))
		body = strings.Join(uioverview.DrawMetrics(projects[s.project], inner, s.m.prefs.glyphMode.Effective(), overviewPalette(uitheme.Current())), "\n")
	}
	return h.CardSized(width, title, body, s.hints())
}

func (s *metricsSurface) hints() [][2]string {
	return [][2]string{{"↑/k", "previous Project"}, {"↓/j", "next Project, or click"}, {s.m.listGlyph(keybind.Move), "close"}, {"esc", "close"}}
}

func (s *metricsSurface) Footer() [][2]string  { return nil }
func (s *metricsSurface) Owner() surface.Owner { return surface.Manager }
func (s *metricsSurface) Dismissible() bool    { return true }
func (s *metricsSurface) Leave(surface.Host)   {}
