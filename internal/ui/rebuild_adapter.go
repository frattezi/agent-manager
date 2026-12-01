package ui

import (
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/YoanWai/agent-manager/internal/keybind"
	"github.com/YoanWai/agent-manager/internal/rebuild"
	uipresentation "github.com/YoanWai/agent-manager/internal/ui/presentation"
	uirebuild "github.com/YoanWai/agent-manager/internal/ui/rebuild"
	uitheme "github.com/YoanWai/agent-manager/internal/ui/theme"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// openRebuild opens the Rebuild card over the list and asks for the
// origin/main it will build. With no checkout set it does nothing, so an
// install that cannot rebuild is never offered one.
func (m *Model) openRebuild() tea.Cmd {
	if m.workspace.rebuildCheckout == "" {
		return nil
	}
	if _, open := surfaceOf[*uirebuild.Surface](m); open {
		return nil
	}
	paths, err := m.rebuildInstallPaths()
	if err != nil {
		// The setting is the owner's; a refused entry is said once, and the
		// Rebuild goes ahead with the paths that are usable.
		m.reportErr(err.Error())
	}
	m.gens.rebuild++
	m.push(uirebuild.New(rebuildRoot{m}, m.gens.rebuild, m.workspace.rebuildCheckout, m.release.Version, len(paths)))
	m.enqueueEffect(uirebuild.PrepareRequest{Gen: m.gens.rebuild, Checkout: m.workspace.rebuildCheckout, Outgoing: m.release.Version}, 0, false)
	return m.nextEffectCmd()
}

// rebuildChip is the header's Rebuild chip and the key label a click on it
// presses; empty with no checkout set or no key bound.
func (m *Model) rebuildChip() (chip, label string) {
	label = m.listGlyph(keybind.Rebuild)
	if m.workspace.rebuildCheckout == "" || label == "" {
		return "", ""
	}
	fill := uitheme.ChipStyle().GetBackground()
	pad := lipgloss.NewStyle().Background(fill).Render(" ")
	key := uitheme.KeyStyle().Background(fill).Render(label)
	text := " rebuild"
	if m.workspace.behind > 0 {
		text += fmt.Sprintf(" · %d behind", m.workspace.behind)
	}
	word := uitheme.MutedStyle().Background(fill).Render(text)
	return pad + key + word + pad, label
}

// rebuildRoot is the root as the Rebuild card reaches it.
type rebuildRoot struct{ *Model }

func (r rebuildRoot) GlyphMode() uipresentation.GlyphMode { return r.prefs.glyphMode }

func (r rebuildRoot) Start(request uirebuild.RunRequest) tea.Cmd {
	r.enqueueEffect(request, 0, false)
	return r.nextEffectCmd()
}

func (r rebuildRoot) OpenLog(path string) tea.Cmd {
	slashed := filepath.ToSlash(path)
	if !strings.HasPrefix(slashed, "/") {
		slashed = "/" + slashed
	}
	return openLinkCmd((&url.URL{Scheme: "file", Path: slashed}).String())
}

func (r rebuildRoot) Notify(text string) { r.reportErr(text) }

// rebuildServices captures what a Rebuild runs against: the real git and
// toolchain, and the binary this process is running from.
func (m *Model) rebuildServices() uirebuild.Services {
	steps := rebuild.Default()
	if m.services.rebuildSteps != nil {
		steps = m.services.rebuildSteps()
	}
	target := os.Executable
	if m.services.rebuildTarget != nil {
		target = m.services.rebuildTarget
	}
	path, err := target()
	if err != nil {
		// Run reports the binary it cannot find as its own failure.
		path = ""
	}
	installs, _ := m.rebuildInstallPaths()
	return uirebuild.Services{Steps: steps, Target: path, Installs: installs, Outgoing: m.release.Version, VersionsDir: rebuild.VersionsDir(m.services.configDir), LogsDir: rebuild.LogsDir(m.services.configDir)}
}

// rebuildInstallPaths is the rebuild_install_paths setting parsed: the
// executables a Rebuild installs to besides the one running, and why an
// entry was refused.
func (m *Model) rebuildInstallPaths() ([]string, error) {
	return rebuild.InstallPaths(m.workspace.rebuildInstalls)
}

func (m *Model) applyRebuildPrepare(request uirebuild.PrepareRequest, preview uirebuild.Preview, err error) tea.Cmd {
	if s, open := surfaceOf[*uirebuild.Surface](m); open && s.Gen() == request.Gen {
		s.Prepared(preview, err)
	}
	return nil
}

// applyRebuildRun ends a Rebuild. One that installed sets the restart path
// the self-update uses and quits, so main execs the new binary after the
// program exits; the sessions live on their own tmux socket and are not
// touched. A cancel closes the card and a failure stays on it.
func (m *Model) applyRebuildRun(request uirebuild.RunRequest, result rebuild.Result, err error) tea.Cmd {
	s, open := surfaceOf[*uirebuild.Surface](m)
	open = open && s.Gen() == request.Gen
	if err == nil {
		if open {
			s.Installed()
		}
		m.recordRebuildHandover(request.Source, result)
		m.release.RestartPath = result.Target
		_, cmd := m.requestQuit()
		return cmd
	}
	if open {
		if s.Finished(err) {
			m.Pop()
			m.reportDone("rebuild cancelled; nothing was installed")
		}
		return nil
	}
	m.reportErr("rebuild failed: " + err.Error())
	return nil
}

func (m *Model) routeRebuildMsg(msg tea.Msg) (tea.Model, tea.Cmd, bool) {
	tick, ok := msg.(uirebuild.TickMsg)
	if !ok {
		return nil, nil, false
	}
	if s, open := surfaceOf[*uirebuild.Surface](m); open && s.Gen() == tick.Gen && s.Running() {
		return routed(m, uirebuild.Tick(tick.Gen))
	}
	return routed(m, nil)
}

// behindMsg carries how far the fetched origin/main of a checkout is ahead
// of this build.
type behindMsg struct {
	checkout string
	count    int
}

// behindCmd reads the count on the poll, from refs already in the checkout.
func (m *Model) behindCmd() tea.Cmd {
	checkout := m.workspace.rebuildCheckout
	if checkout == "" {
		m.workspace.behind = 0
		return nil
	}
	steps := m.rebuildServices().Steps
	if m.workspace.behindReading || steps.Behind == nil {
		return nil
	}
	m.workspace.behindReading = true
	version := m.release.Version
	return func() tea.Msg {
		n, _ := steps.Behind(checkout, version)
		return behindMsg{checkout: checkout, count: n}
	}
}

func (m *Model) routeBehindMsg(msg tea.Msg) (tea.Model, tea.Cmd, bool) {
	got, ok := msg.(behindMsg)
	if !ok {
		return nil, nil, false
	}
	m.workspace.behindReading = false
	if got.checkout == m.workspace.rebuildCheckout {
		m.workspace.behind = got.count
	}
	return routed(m, nil)
}
