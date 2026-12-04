package ui

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/YoanWai/agent-manager/internal/keybind"
	"github.com/YoanWai/agent-manager/internal/ui/presentation"
	"github.com/YoanWai/agent-manager/internal/ui/runs"
	uianswer "github.com/YoanWai/agent-manager/internal/ui/runs/answer"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

func cursorOverviewRuns() []runs.Record {
	now := time.Now()
	return []runs.Record{
		{Version: 1, ID: "r1", TicketRef: "o/proj#1", Status: runs.StatusNeedsHuman, RepoPath: "/src/proj", Title: "Alpha work", LogPath: "/tmp/o1.log", CreatedAt: now.Add(-5 * time.Minute), UpdatedAt: now, Mode: runs.ModeWork,
			Result: &runs.Result{Outcome: "needs-human", Question: "Which table owns the column?"}},
		{Version: 1, ID: "r2", TicketRef: "o/proj#2", Status: runs.StatusRunning, RepoPath: "/src/proj", Title: "Beta work", LogPath: "/tmp/o2.log", CreatedAt: now.Add(-4 * time.Minute), UpdatedAt: now, Mode: runs.ModeWork},
	}
}

func cursorModel(t *testing.T) *Model {
	t.Helper()
	m := buildModel(t)
	m.applyTestMsg(t, runsLoadedMsg{dir: t.TempDir(), list: cursorOverviewRuns()})
	selectRunsHeader(t, m)
	overviewText(m, 100, 40)
	return m
}

func cursorPress(m *Model, s string) {
	switch s {
	case "enter":
		m.handleKey(tea.KeyMsg{Type: tea.KeyEnter})
	case "esc":
		m.handleKey(tea.KeyMsg{Type: tea.KeyEsc})
	case "space":
		m.handleKey(tea.KeyMsg{Type: tea.KeySpace, Runes: []rune(" ")})
	default:
		m.handleKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)})
	}
	overviewText(m, 100, 40)
}

func cursorKey(m *Model) string {
	stop, _, _ := m.cursorStop()
	return stop.Number
}

func TestEnterMovesIntoTheOverviewAndEscReturnsTheRailSelection(t *testing.T) {
	t.Parallel()
	m := cursorModel(t)
	before, _ := m.rail.Selected()
	cursorPress(m, "enter")
	if !m.overviewInside() {
		t.Fatal("enter on the Runs header did not move into the Overview")
	}
	cursorPress(m, "j")
	if after, _ := m.rail.Selected(); after != before {
		t.Fatalf("j moved the rail from %+v to %+v while inside", before, after)
	}
	cursorPress(m, "esc")
	if m.overviewInside() {
		t.Fatal("esc did not leave the Overview")
	}
	if after, _ := m.rail.Selected(); after != before {
		t.Fatalf("rail selection = %+v, want %+v", after, before)
	}
	cursorPress(m, "j")
	if after, _ := m.rail.Selected(); after == before {
		t.Fatal("j does not reach the rail once the cursor left")
	}
}

func TestOverviewCursorStepsRowsAndTopicsAndFolds(t *testing.T) {
	t.Parallel()
	m := cursorModel(t)
	cursorPress(m, "enter")
	if stop, _, _ := m.cursorStop(); stop.Work {
		t.Fatalf("cursor starts on %+v, want the first topic line", stop)
	}
	cursorPress(m, "j")
	first := cursorKey(m)
	cursorPress(m, "j")
	second := cursorKey(m)
	if first == "" || second == "" || first == second {
		t.Fatalf("j did not step rows: %q then %q", first, second)
	}
	cursorPress(m, "k")
	if cursorKey(m) != first {
		t.Fatalf("k = %q, want %q", cursorKey(m), first)
	}
	cursorPress(m, "[")
	if stop, _, _ := m.cursorStop(); stop.Work {
		t.Fatal("[ did not go to the topic line")
	}
	cursorPress(m, "space")
	m.overviewMotionTick()
	if text := overviewText(m, 100, 40); strings.Contains(text, "Beta work") {
		t.Fatalf("space on a topic did not fold it:\n%s", text)
	}
	cursorPress(m, "enter")
	m.overviewMotionTick()
	if text := overviewText(m, 100, 40); !strings.Contains(text, "Beta work") {
		t.Fatalf("enter on a topic did not unfold it:\n%s", text)
	}
}

func TestOverviewCursorAnswersANeedsHumanRunAndNamesTheTicketInTheFooter(t *testing.T) {
	t.Parallel()
	m := cursorModel(t)
	cursorPress(m, "enter")
	for cursorKey(m) != "#1" {
		before := cursorKey(m)
		cursorPress(m, "j")
		if cursorKey(m) == before {
			t.Fatal("no row for #1")
		}
	}
	legend := m.footer().Text
	if plain := ansi.Strip(legend); !strings.Contains(plain, "#1") || !strings.Contains(plain, "answer") {
		t.Fatalf("footer = %q; want the Ticket and the answer key", plain)
	}
	section, _ := m.overviewLegend()
	if section.Primary != [2]string{m.listGlyph(keybind.Prompt), "answer"} {
		t.Errorf("primary = %v, want the answer key to lead", section.Primary)
	}
	for _, want := range [][2]string{{m.listGlyph(keybind.Open, keybind.Attach), "open log"}, {m.listGlyph(keybind.Restart), "re-run"}, {m.listGlyph(keybind.MarkIdle), "mark solved"}} {
		if !slices.Contains(section.Pairs, want) {
			t.Errorf("legend lacks %v: %+v", want, section.Pairs)
		}
	}
	cursorPress(m, "space")
	if _, open := surfaceOf[*uianswer.Surface](m); !open {
		t.Fatal("space on a needs-human row did not open the answer field")
	}
}

func TestOverviewCursorClickMovesInAndAFooterClickActs(t *testing.T) {
	t.Parallel()
	m := cursorModel(t)
	y0, _ := m.bodyYRange()
	var target overviewStop
	for _, stop := range m.workspace.overview.cursor.stops {
		if stop.Work && stop.Number == "#2" {
			target = stop
		}
	}
	m.handleMouse(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonLeft, X: m.layout.width - 3, Y: y0 + target.Row})
	if !m.overviewInside() || cursorKey(m) != "#2" {
		t.Fatalf("a click on the row did not put the cursor there: inside=%v at %q", m.overviewInside(), cursorKey(m))
	}
	if section, ok := m.overviewLegend(); !ok || !strings.Contains(section.Title, "#2") {
		t.Fatalf("legend scope = %+v", section)
	}
	cursorPress(m, "esc")
	if m.overviewInside() {
		t.Fatal("esc did not leave")
	}
}

func TestOverviewCursorIsNotStored(t *testing.T) {
	t.Parallel()
	m := cursorModel(t)
	cursorPress(m, "enter")
	fresh := buildModel(t)
	if fresh.workspace.overview.cursor.inside {
		t.Fatal("a new manager starts with the cursor inside")
	}
}

func TestOverviewCursorFooterKeysAreClickable(t *testing.T) {
	t.Parallel()
	m := cursorModel(t)
	m.layout.width, m.layout.height = 120, 40
	cursorPress(m, "enter")
	cursorPress(m, "j")
	preparedView(m)
	for _, want := range []tea.KeyMsg{{Type: tea.KeyEsc}, {Type: tea.KeyRunes, Runes: []rune("]")}, {Type: tea.KeyRunes, Runes: []rune("[")}, {Type: tea.KeyEnter}} {
		if !slices.ContainsFunc(m.layout.keyHits, func(hit keyHit) bool { return hit.Key.String() == want.String() }) {
			t.Errorf("the footer paints no click for %q: %+v", want.String(), m.layout.keyHits)
		}
	}
	for _, hit := range m.layout.keyHits {
		if hit.Key.String() == "esc" {
			m.handleMouse(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonLeft, X: hit.X0, Y: hit.Y})
			m.handleMouse(tea.MouseMsg{Action: tea.MouseActionRelease, Button: tea.MouseButtonLeft, X: hit.X0, Y: hit.Y})
		}
	}
	if m.overviewInside() {
		t.Fatal("a click on esc in the footer did not leave the Overview")
	}
}

func TestOverviewCursorRowCarriesTheSelectionMarkInBothSymbolSets(t *testing.T) {
	t.Parallel()
	for mode, mark := range map[presentation.GlyphMode]string{presentation.GlyphModeAdvanced: "❯", presentation.GlyphModeBasic: ">"} {
		m := cursorModel(t)
		m.prefs.glyphMode = mode
		marked := func() []string {
			var out []string
			for _, line := range strings.Split(overviewText(m, 100, 40), "\n") {
				if strings.HasPrefix(line, mark+" ") {
					out = append(out, line)
				}
			}
			return out
		}
		if got := marked(); len(got) != 0 {
			t.Fatalf("%q: mark drawn outside the Overview: %q", mark, got)
		}
		cursorPress(m, "enter")
		cursorPress(m, "j")
		first := marked()
		cursorPress(m, "j")
		second := marked()
		if len(first) != 1 || len(second) != 1 || first[0] == second[0] {
			t.Fatalf("%q: mark did not move with the cursor: %q then %q", mark, first, second)
		}
	}
}
