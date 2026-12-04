package ui

import (
	"errors"
	uihelp "github.com/YoanWai/agent-manager/internal/ui/help"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/YoanWai/agent-manager/internal/keybind"
	"github.com/YoanWai/agent-manager/internal/rebuild"
	uirebuild "github.com/YoanWai/agent-manager/internal/ui/rebuild"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

func frameText(m *Model) string { return ansi.Strip(preparedView(m)) }

func TestRebuildKeyDoesNothingWithoutACheckout(t *testing.T) {
	m, stubs, _ := rebuildModel(t, "")
	m.handleKey(key("b"))
	if _, open := surfaceOf[*uirebuild.Surface](m); open {
		t.Fatal("the key opened a card with no checkout set")
	}
	m.drainEffects(t)
	if len(stubs.calls) != 0 {
		t.Fatalf("steps ran: %v", stubs.calls)
	}
	if strings.Contains(strings.SplitN(frameText(m), "\n", 2)[0], "rebuild") {
		t.Fatal("the header carries a chip with no checkout set")
	}
}

func TestRebuildChipShowsOnlyWithACheckoutAndIsClickable(t *testing.T) {
	m, _, _ := rebuildModel(t, t.TempDir())
	header := strings.SplitN(frameText(m), "\n", 2)[0]
	if !strings.Contains(header, "b rebuild") {
		t.Fatalf("header = %q", header)
	}
	x := strings.Index(header, "b rebuild")
	hit, ok := m.layout.keyHits.At(x, 0)
	if !ok || hit.Key.String() != "b" {
		t.Fatalf("the chip is not a painted key: %+v %v", hit, ok)
	}
	m.Update(tea.MouseMsg{X: x, Y: 0, Button: tea.MouseButtonLeft, Action: tea.MouseActionPress})
	m.Update(tea.MouseMsg{X: x, Y: 0, Button: tea.MouseButtonLeft, Action: tea.MouseActionRelease})
	if _, open := surfaceOf[*uirebuild.Surface](m); !open {
		t.Fatal("clicking the chip did not open the card")
	}
}

func TestRebuildChipDropsOnANarrowHeaderAndTheKeyStillWorks(t *testing.T) {
	m, _, _ := rebuildModel(t, t.TempDir())
	m.layout.width = 40
	header := strings.SplitN(frameText(m), "\n", 2)[0]
	if strings.Contains(header, "rebuild") {
		t.Fatalf("header = %q", header)
	}
	m.handleKey(key("b"))
	if _, open := surfaceOf[*uirebuild.Surface](m); !open {
		t.Fatal("the key does nothing on a narrow terminal")
	}
}

func TestRebuildKeyIsRebindableAndNamedInTheKeyMap(t *testing.T) {
	m, _, _ := rebuildModel(t, t.TempDir())
	table, err := keybind.ListTable(map[string]keybind.Binding{keybind.Rebuild: bindingOf(t, "ctrl+b")})
	if err != nil {
		t.Fatal(err)
	}
	m.services.listKeys = table
	if header := strings.SplitN(frameText(m), "\n", 2)[0]; !strings.Contains(header, "ctrl+b rebuild") {
		t.Fatalf("header = %q", header)
	}
	m.push(uihelp.NewSurface(helpHost{m}, uihelp.Global, ""))
	if help := frameText(m); !strings.Contains(help, "rebuild from origin/main") {
		t.Fatalf("the key map does not name the Rebuild:\n%s", help)
	}
}

func TestRebuildConfirmStatesWhatItWillBuildAndEscChangesNothing(t *testing.T) {
	checkout := t.TempDir()
	m, stubs, target := rebuildModel(t, checkout)
	m.handleKey(key("b"))
	m.drainEffects(t)
	card := frameText(m)
	for _, want := range []string{"origin/main of git@example.com:owner/fork.git", "fetched 5m ago", "def5678  fix the thing", "0.40.0-3-gdef5678", "0.39.0", "archived first", "throwaway export", checkout, "untouched"} {
		if !strings.Contains(card, want) {
			t.Errorf("the card lacks %q:\n%s", want, card)
		}
	}
	m.handleKey(tea.KeyMsg{Type: tea.KeyEsc})
	if _, open := surfaceOf[*uirebuild.Surface](m); open {
		t.Fatal("esc left the card open")
	}
	m.drainEffects(t)
	if got := strings.Join(stubs.calls, ","); got != "fetch" {
		t.Fatalf("steps ran as %s", got)
	}
	if data, _ := os.ReadFile(target); string(data) != "old build" || m.RestartPath() != "" {
		t.Fatalf("esc changed something: %q, restart %q", data, m.RestartPath())
	}
}

func TestRebuildEnterInstallsSetsTheRestartPathAndQuits(t *testing.T) {
	m, stubs, target := rebuildModel(t, t.TempDir())
	m.handleKey(key("b"))
	m.drainEffects(t)
	_, cmd := m.handleKey(tea.KeyMsg{Type: tea.KeyEnter})
	if cmd == nil {
		t.Fatal("enter queued nothing")
	}
	m.drainEffects(t)
	if got := strings.Join(stubs.calls, ","); got != "fetch,fetch,export,build,version,install" {
		t.Fatalf("steps ran as %s", got)
	}
	if data, _ := os.ReadFile(target); string(data) != "new build 0.40.0-3-gdef5678" {
		t.Fatalf("target holds %q", data)
	}
	if m.RestartPath() == "" || !m.effects.Quitting {
		t.Fatalf("restart %q, quitting %v", m.RestartPath(), m.effects.Quitting)
	}
}

func TestRebuildCardDrawsEveryPhaseFromTheReport(t *testing.T) {
	m, stubs, _ := rebuildModel(t, t.TempDir())
	stubs.buildErr = errBuild
	m.handleKey(key("b"))
	m.drainEffects(t)
	m.handleKey(tea.KeyMsg{Type: tea.KeyEnter})
	m.drainEffects(t)
	card := frameText(m)
	for _, want := range []string{"fetch", "export", "build", "check", "archive", "install", "restart", "def5678", "compiling the world", "the build failed: exit status 1"} {
		if !strings.Contains(card, want) {
			t.Errorf("the card lacks %q:\n%s", want, card)
		}
	}
	if m.RestartPath() != "" {
		t.Fatal("a failed build set the restart path")
	}
	m.handleKey(tea.KeyMsg{Type: tea.KeyEsc})
	if _, open := surfaceOf[*uirebuild.Surface](m); open {
		t.Fatal("esc did not close the failure")
	}
}

func TestRebuildKeepsPaintingWhileTheBuildRuns(t *testing.T) {
	m, stubs, target := rebuildModel(t, t.TempDir())
	stubs.building, stubs.release = make(chan struct{}), make(chan struct{})
	m.handleKey(key("b"))
	m.drainEffects(t)
	_, cmd := m.handleKey(tea.KeyMsg{Type: tea.KeyEnter})
	m.nextEffectCmd()
	job := m.effects.Build.Active
	if job == nil {
		t.Fatal("the build is not on its own lane")
	}
	done := make(chan tea.Msg)
	go func() { done <- job.Command() }()
	<-stubs.building
	// The main lane is free while the build holds the Build lane.
	if m.effects.Main.Active != nil {
		t.Fatal("the build holds the main lane")
	}
	_, tick := m.Update(uirebuild.TickMsg{Gen: m.gens.rebuild})
	if tick == nil {
		t.Fatal("a running card stopped repainting")
	}
	if card := frameText(m); !strings.Contains(card, "compiling the world") {
		t.Fatalf("the output is not on the card:\n%s", card)
	}
	// esc cancels before the install.
	m.handleKey(tea.KeyMsg{Type: tea.KeyEsc})
	msg := <-done
	m.applyTestMsg(t, msg)
	if _, open := surfaceOf[*uirebuild.Surface](m); open {
		t.Fatal("a cancel left the card open")
	}
	if data, _ := os.ReadFile(target); string(data) != "old build" || m.RestartPath() != "" {
		t.Fatalf("a cancel changed something: %q", data)
	}
	_ = cmd
}

func failedRebuild(t *testing.T) (*Model, *rebuildStubs, string) {
	t.Helper()
	m, stubs, target := rebuildModel(t, t.TempDir())
	stubs.buildErr = errBuild
	m.handleKey(key("b"))
	m.drainEffects(t)
	m.handleKey(tea.KeyMsg{Type: tea.KeyEnter})
	m.drainEffects(t)
	return m, stubs, target
}

func TestRebuildFailureCardNamesPhasesLogAndKeys(t *testing.T) {
	m, stubs, target := failedRebuild(t)
	card := frameText(m)
	logs, _ := filepath.Glob(filepath.Join(rebuild.LogsDir(m.services.configDir), "rebuild-*.log"))
	if len(logs) != 1 {
		t.Fatalf("logs: %v", logs)
	}
	for _, want := range []string{"not reached", "r retry", "o open log", "esc dismiss"} {
		if !strings.Contains(card, want) {
			t.Errorf("the card lacks %q:\n%s", want, card)
		}
	}
	// The card wraps a path wider than it is, as a macOS temp directory is.
	if joined := strings.NewReplacer("│", "", " ", "", "\n", "").Replace(card); !strings.Contains(joined, logs[0]) {
		t.Errorf("the card lacks the log path %q:\n%s", logs[0], card)
	}
	if data, _ := os.ReadFile(logs[0]); !strings.Contains(string(data), "compiling the world") {
		t.Fatalf("the log lacks the build output: %q", data)
	}
	if data, _ := os.ReadFile(target); string(data) != "old build" || strings.Contains(strings.Join(stubs.calls, ","), "install") {
		t.Fatal("a failed build touched the install")
	}
	if _, err := os.Stat(rebuild.VersionsDir(m.services.configDir)); err == nil {
		t.Fatal("a failed build wrote the archive")
	}
}

func TestRebuildFailureRetryRunsAgain(t *testing.T) {
	m, stubs, _ := failedRebuild(t)
	stubs.buildErr = nil
	m.handleKey(key("r"))
	m.drainEffects(t)
	if m.RestartPath() == "" {
		t.Fatalf("the retry did not install: %v", stubs.calls)
	}
}

func TestRebuildFailureDismissLeavesANotice(t *testing.T) {
	m, _, _ := failedRebuild(t)
	m.handleKey(tea.KeyMsg{Type: tea.KeyEsc})
	if _, open := surfaceOf[*uirebuild.Surface](m); open {
		t.Fatal("esc left the card")
	}
	if !strings.Contains(m.errBar.text, "rebuild failed at build") || !strings.Contains(m.errBar.text, "rebuild-") {
		t.Fatalf("notice %q", m.errBar.text)
	}
}

func TestRebuildOfflineOffersTheLastFetchedCommitAndBuildsIt(t *testing.T) {
	m, stubs, target := rebuildModel(t, t.TempDir())
	stubs.fetchErr = errors.New("could not resolve host")
	m.handleKey(key("b"))
	m.drainEffects(t)
	card := frameText(m)
	for _, want := range []string{"Fetching origin/main failed", "could not resolve host", "fetched 5m ago", "def5678", "↵ rebuild last fetched", "w build working tree"} {
		if !strings.Contains(card, want) {
			t.Errorf("the card lacks %q:\n%s", want, card)
		}
	}
	m.handleKey(tea.KeyMsg{Type: tea.KeyEnter})
	m.drainEffects(t)
	if got := strings.Join(stubs.calls, ","); got != "fetch,export,build,version,install" {
		t.Fatalf("steps ran as %s", got)
	}
	if data, _ := os.ReadFile(target); string(data) != "new build 0.40.0-3-gdef5678" {
		t.Fatalf("target holds %q", data)
	}
}

func TestRebuildOfflineWithNothingFetchedOffersOnlyTheWorkingTree(t *testing.T) {
	m, stubs, _ := rebuildModel(t, t.TempDir())
	stubs.fetchErr, stubs.noRemote = errors.New("could not resolve host"), true
	m.handleKey(key("b"))
	m.drainEffects(t)
	card := frameText(m)
	if !strings.Contains(card, "no origin/main has been fetched") || strings.Contains(card, "↵") {
		t.Fatalf("the card:\n%s", card)
	}
	m.handleKey(tea.KeyMsg{Type: tea.KeyEnter})
	m.drainEffects(t)
	if strings.Contains(strings.Join(stubs.calls, ","), "build") {
		t.Fatalf("enter built with nothing to build: %v", stubs.calls)
	}
}

func TestRebuildNamesABinaryItDidNotBuildAndStillProceeds(t *testing.T) {
	m, stubs, _ := rebuildModel(t, t.TempDir())
	stubs.foreign = true
	m.handleKey(key("b"))
	m.drainEffects(t)
	if card := frameText(m); !strings.Contains(card, "not built from") || !strings.Contains(card, "overwrites it") {
		t.Fatalf("the card:\n%s", card)
	}
	m.handleKey(tea.KeyMsg{Type: tea.KeyEnter})
	m.drainEffects(t)
	if m.RestartPath() == "" {
		t.Fatalf("enter did not install: %v", stubs.calls)
	}
	m, stubs, _ = rebuildModel(t, t.TempDir())
	m.handleKey(key("b"))
	m.drainEffects(t)
	if strings.Contains(frameText(m), "not built from") {
		t.Fatal("a binary built from the checkout was called foreign")
	}
}

func TestRebuildWBuildsTheWorkingTreeAndSaysSo(t *testing.T) {
	m, stubs, target := rebuildModel(t, t.TempDir())
	m.handleKey(key("b"))
	m.drainEffects(t)
	x, y := -1, -1
	for row, line := range strings.Split(frameText(m), "\n") {
		if i := strings.Index(line, "w build working tree"); i >= 0 {
			x, y = i, row
		}
	}
	if x < 0 {
		t.Fatalf("the footer does not name w:\n%s", frameText(m))
	}
	if hit, ok := m.layout.keyHits.At(x, y); !ok || hit.Key.String() != "w" {
		t.Fatalf("w is not a painted key: %+v %v", hit, ok)
	}
	m.handleKey(key("w"))
	if card := frameText(m); !strings.Contains(card, "working tree of") || strings.Contains(card, "fetch ") || strings.Contains(card, "export") {
		t.Fatalf("the card:\n%s", card)
	}
	m.drainEffects(t)
	if got := strings.Join(stubs.calls, ","); got != "fetch,inspect,build,version,install" {
		t.Fatalf("steps ran as %s", got)
	}
	if data, _ := os.ReadFile(target); string(data) != "new build 0.40.0-2-gabc1234-dirty" {
		t.Fatalf("target holds %q", data)
	}
}

func TestRebuildChipFollowsTheVersionAndOutlastsIt(t *testing.T) {
	m, _, _ := rebuildModel(t, t.TempDir())
	header := strings.SplitN(frameText(m), "\n", 2)[0]
	version, chip := strings.Index(header, "v0.39.0"), strings.Index(header, " b rebuild ")
	if version < 0 || chip < version || chip > strings.Index(header, "agents") {
		t.Fatalf("the chip does not follow the version on the left: %q", header)
	}
	for width := 120; width >= 30; width-- {
		m.layout.width = width
		row := strings.SplitN(frameText(m), "\n", 2)[0]
		if !strings.Contains(row, "rebuild") && strings.Contains(row, displayVersion(m.release.Version)) {
			t.Fatalf("at %d the chip went before the version: %q", width, row)
		}
	}
}

func TestRebuildChipCarriesTheBehindCountFromTheLocalRead(t *testing.T) {
	m, stubs, _ := rebuildModel(t, t.TempDir())
	stubs.behind = 3
	cmd := m.behindCmd()
	if cmd == nil {
		t.Fatal("the poll did not read the count")
	}
	m.Update(cmd())
	if header := strings.SplitN(frameText(m), "\n", 2)[0]; !strings.Contains(header, "b rebuild · 3 behind") {
		t.Fatalf("the chip lacks the count: %q", header)
	}
	if len(stubs.calls) != 0 {
		t.Fatalf("the count touched git: %v", stubs.calls)
	}
	stubs.behind = 0
	m.Update(m.behindCmd()())
	if header := strings.SplitN(frameText(m), "\n", 2)[0]; strings.Contains(header, "behind") {
		t.Fatalf("a level checkout shows a count: %q", header)
	}
}

func TestHeaderShowsTheReleaseAlone(t *testing.T) {
	for version, want := range map[string]string{"0.50.0-12-g2d1d5a4e": "v0.50.0", "0.50.0-12-g2d1d5a4e-dirty": "v0.50.0", "0.50.0": "v0.50.0", "dev": "dev"} {
		if got := displayVersion(version); got != want {
			t.Fatalf("%s shows as %q, want %q", version, got, want)
		}
	}
}

func TestRebuildInstallsOverTheConfiguredPathsAndDrawsTheCopiesPhase(t *testing.T) {
	m, stubs, target := rebuildModel(t, t.TempDir())
	extra := filepath.Join(t.TempDir(), "fractory-manager")
	// The second path has no directory, so its copy fails and the Rebuild
	// still installs and restarts.
	m.workspace.rebuildInstalls = extra + ",\n" + filepath.Join(t.TempDir(), "missing", "agent-manager")
	m.handleKey(key("b"))
	m.drainEffects(t)
	m.handleKey(tea.KeyMsg{Type: tea.KeyEnter})
	m.drainEffects(t)
	if card := frameText(m); !strings.Contains(card, "copies") {
		t.Fatalf("the card lacks the copies phase:\n%s", card)
	}

	if got := strings.Join(stubs.calls, ","); got != "fetch,fetch,export,build,version,install,install,install" {
		t.Fatalf("steps ran as %s", got)
	}
	for _, path := range []string{target, extra} {
		if data, _ := os.ReadFile(path); string(data) != "new build 0.40.0-3-gdef5678" {
			t.Fatalf("%s holds %q", path, data)
		}
	}
	if m.RestartPath() == "" {
		t.Fatal("a Rebuild with install paths did not set the restart path")
	}
}

func TestAPollCarriesTheInstallPathsToTheRebuild(t *testing.T) {
	m, _, _ := rebuildModel(t, t.TempDir())
	extra := filepath.Join(t.TempDir(), "fractory-manager")
	m.Update(refreshMsg{listedAt: m.freshListingAt(), rebuildCheckout: m.workspace.rebuildCheckout, rebuildInstalls: extra})
	paths, err := m.rebuildInstallPaths()
	if err != nil || len(paths) != 1 || paths[0] != extra {
		t.Fatalf("paths %v, err %v", paths, err)
	}
	if got := m.rebuildServices().Installs; len(got) != 1 || got[0] != extra {
		t.Fatalf("the services carry %v", got)
	}
}

func TestRebuildSaysSoWhenAnInstallPathIsNotAbsolute(t *testing.T) {
	m, _, _ := rebuildModel(t, t.TempDir())
	m.workspace.rebuildInstalls = "bin/fractory-manager"
	m.handleKey(key("b"))
	m.drainEffects(t)
	if _, open := surfaceOf[*uirebuild.Surface](m); !open {
		t.Fatal("a refused install path closed the card")
	}
	if paths, err := m.rebuildInstallPaths(); err == nil || len(paths) != 0 {
		t.Fatalf("paths %v, err %v", paths, err)
	}
}
