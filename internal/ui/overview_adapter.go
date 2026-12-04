package ui

import (
	"encoding/json"
	"maps"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/YoanWai/agent-manager/internal/keybind"
	uioverview "github.com/YoanWai/agent-manager/internal/ui/overview"
	"github.com/YoanWai/agent-manager/internal/ui/presentation"
	uirail "github.com/YoanWai/agent-manager/internal/ui/rail"
	"github.com/YoanWai/agent-manager/internal/ui/runs"
	uitheme "github.com/YoanWai/agent-manager/internal/ui/theme"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

// overviewWheelStep is the lines one wheel notch scrolls the Overview.
const overviewWheelStep = 3

// overviewState is the Runs Overview's view state. It lives in memory: the
// window starts at all every run of the manager, and the scroll resets when
// the selection leaves the header.
type overviewState struct {
	window uioverview.Window
	scroll int
	// windowRow is the content row the window label was last painted on, -1
	// when it is scrolled out of the pane or the Overview is not showing.
	windowRow int
	// pageRows is the rows a page key scrolls.
	pageRows int
	// shown is the header whose Overview was last painted, so the scroll
	// starts at the top when the selection moves to the other one.
	shown uirail.RowKind
	cache overviewCache
	// folded holds the keys of the topics drawn as one line; it is restored
	// from the store at start and written back on every change.
	folded map[string]bool
	// lanesOpen holds the keys of the Worktrees lanes drawn opened; a lane is
	// folded by default, so it is not stored.
	lanesOpen map[string]bool
	// topicKeys is every topic drawn, for F.
	topicKeys []string
	// cursor is the Overview's own cursor; never stored.
	cursor overviewCursor
	motion overviewMotion
}

// overviewFoldsSetting holds the folded topics, a JSON list of keys.
const overviewFoldsSetting = "overview_folded_topics"

type overviewStore interface {
	Setting(key string) (string, error)
	SetSetting(key, value string) error
}

func loadOverviewFolds(st overviewStore) map[string]bool {
	raw, err := st.Setting(overviewFoldsSetting)
	if err != nil || raw == "" {
		return nil
	}
	var keys []string
	if json.Unmarshal([]byte(raw), &keys) != nil {
		return nil
	}
	folded := map[string]bool{}
	for _, key := range keys {
		folded[key] = true
	}
	return folded
}

// saveOverviewFoldsCmd writes the folds off the update path.
func (m *Model) saveOverviewFoldsCmd() tea.Cmd {
	st := m.services.store
	raw, err := json.Marshal(slices.Sorted(maps.Keys(m.workspace.overview.folded)))
	if st == nil || err != nil {
		return nil
	}
	return func() tea.Msg {
		_ = st.SetSetting(overviewFoldsSetting, string(raw))
		return nil
	}
}

// foldTopics sets the fold of keys, drops the cached drawing and saves.
func (m *Model) foldTopics(fold bool, keys ...string) tea.Cmd {
	state := &m.workspace.overview
	state.folded = maps.Clone(state.folded)
	if state.folded == nil {
		state.folded = map[string]bool{}
	}
	for _, key := range keys {
		if fold {
			state.folded[key] = true
		} else {
			delete(state.folded, key)
		}
	}
	state.cache.valid = false
	if m.prefs.motion.Turns() {
		if state.motion.easing == nil {
			state.motion.easing = map[string]bool{}
		}
		for _, key := range keys {
			state.motion.easing[key] = true
		}
	}
	return tea.Batch(m.saveOverviewFoldsCmd(), m.overviewMotionCmd())
}

// toggleAllTopics folds every topic of every Project, or unfolds them when
// they are all folded already.
func (m *Model) toggleAllTopics() tea.Cmd {
	state := &m.workspace.overview
	if len(state.topicKeys) == 0 {
		return nil
	}
	all := true
	for _, key := range state.topicKeys {
		all = all && state.folded[key]
	}
	return m.foldTopics(!all, state.topicKeys...)
}

type overviewCacheKey struct {
	window uioverview.Window
	width  int
	minute time.Time
	theme  string
	basic  bool
	key    string
	// automations is the header the drawing is for.
	automations bool
	// solved is the Solved marks the drawing was computed with.
	solved string
	// folded is the folded topics the drawing was computed with.
	folded string
	// showFinished is whether finished branches were drawn.
	showFinished bool
	// frame and easing are the motion the drawing was computed with.
	frame  int
	easing string
	// selected is the work row under the cursor, the one that shows its log line.
	selected string
	// worktrees is what the Worktrees lanes were computed from.
	worktrees string
}

type overviewCache struct {
	valid   bool
	key     overviewCacheKey
	drawing uioverview.Drawing
}

func (m *Model) runsHeaderSelected() bool {
	selection, ok := m.rail.Selected()
	return ok && selection.Kind == uirail.RunsRow
}

// overviewHeaderSelected is true on the header of a section whose Overview
// takes the shared window and scroll.
func (m *Model) overviewHeaderSelected() bool {
	selection, ok := m.rail.Selected()
	return ok && (selection.Kind == uirail.RunsRow || selection.Kind == uirail.AutomationsRow)
}

func (m *Model) botsHeaderSelected() bool {
	selection, ok := m.rail.Selected()
	return ok && selection.Kind == uirail.BotsRow
}

// overviewScrollable is true on the header of any section with an Overview:
// the ones that take the window, and Bots, which is live and has none.
func (m *Model) overviewScrollable() bool {
	return m.overviewHeaderSelected() || m.botsHeaderSelected()
}

// botsOverviewLines is the Bots Overview, live state only; nil when no Profile
// is stored, which leaves the header's hint on how to create one.
func (m *Model) botsOverviewLines(width int) []string {
	if len(m.workspace.botProfiles) == 0 {
		return nil
	}
	profiles := make([]uioverview.BotProfile, len(m.workspace.botProfiles))
	for i, profile := range m.workspace.botProfiles {
		profiles[i] = uioverview.BotProfile{Name: profile.Name, Emoji: profile.Emoji, Color: profile.Color, Tool: profile.Tool}
		for _, bot := range m.liveBots(profile.ID) {
			profiles[i].Bots = append(profiles[i].Bots, uioverview.Bot{Name: bot.Name, Status: bot.Status})
		}
	}
	return uioverview.DrawBots(profiles, width, m.prefs.glyphMode.Effective(), overviewPalette(uitheme.Current()))
}

func overviewPalette(theme uitheme.Theme) uioverview.Palette {
	return uioverview.Palette{
		Swatches: theme.Swatches(), Working: theme.Working, Waiting: theme.Waiting, Finished: theme.Finished,
		Errored: theme.Errored, Idle: theme.Idle, Bright: theme.Bright, Text: theme.Text, Dim: theme.Dim, Accent: theme.Accent,
	}
}

// overviewContentLines fills the content column for a section header with an
// Overview: for Runs the held line when the queue is Held, then the Overview,
// scrolled to fit the pane.
func (m *Model) overviewContentLines(width, height int) ([]contentLine, bool) {
	state := &m.workspace.overview
	windowed := m.overviewHeaderSelected()
	var botLines []string
	if m.botsHeaderSelected() {
		botLines = m.botsOverviewLines(width - 4)
	}
	if !windowed && botLines == nil {
		state.scroll, state.windowRow = 0, -1
		state.cursor.stops = nil
		return nil, false
	}
	if state.shown != m.selectedOverview() {
		state.shown, state.scroll = m.selectedOverview(), 0
	}
	const gutter = "  "
	now := time.Now()
	var lines []contentLine
	for _, line := range botLines {
		lines = append(lines, contentLine{Text: gutter + line})
	}
	windowRow := -1
	if windowed {
		drawing := m.overviewDrawing(width-len(gutter)*2, now)
		start := len(lines)
		for i, line := range drawing.Lines {
			lines = append(lines, contentLine{Text: gutter + line})
			// The Held line sits under the pulse, the Overview's first line.
			if held := runs.HeldLine(m.workspace.runs.host, now); i == 0 && held != "" && m.runsHeaderSelected() {
				for _, heldLine := range uitheme.SplitLines(ansi.Wrap(held, max(width-len(gutter)*2, 10), "")) {
					lines = append(lines, contentLine{Text: gutter + uitheme.WarnStyle().Render(heldLine)})
				}
			}
		}
		windowRow = start + drawing.WindowRow
		offset := len(lines) - len(drawing.Lines)
		m.sweepRows(lines, drawing.Rows, offset, width-len(gutter))
		state.topicKeys = state.topicKeys[:0]
		state.cursor.stops = overviewStops(drawing, offset)
		for _, topic := range drawing.Topics {
			state.topicKeys = append(state.topicKeys, topic.Key)
		}
	}

	state.pageRows = max(height-2, 1)
	if state.cursor.reveal && windowed {
		state.cursor.reveal = false
		if stop, _, ok := m.cursorStop(); ok && m.overviewInside() {
			state.scroll = revealRow(state.scroll, stop.Row, len(lines), height)
		}
	}
	if m.overviewInside() {
		if stop, _, ok := m.cursorStop(); ok && stop.Row < len(lines) {
			lines[stop.Row].Text = m.paintCursorRow(lines[stop.Row].Text, width-len(gutter))
		}
	}
	if len(lines) > height {
		state.scroll = min(max(state.scroll, 0), len(lines)-(height-1))
		above, shown := state.scroll, lines[state.scroll:]
		shown = shown[:height-1]
		below := len(lines) - above - len(shown)
		hint := "↑ " + strconv.Itoa(above) + " above · ↓ " + strconv.Itoa(below) + " below"
		lines = append(shown, contentLine{Text: gutter + uitheme.MutedStyle().Render(hint)})
		windowRow -= above
	} else {
		state.scroll = 0
	}
	state.windowRow = windowRow
	if windowRow < 0 || windowRow >= len(lines) {
		state.windowRow = -1
	}
	return lines, true
}

// revealRow is the scroll that shows row in a pane of height lines, the last
// of which the scroll hint takes when the content overflows.
func revealRow(scroll, row, total, height int) int {
	if total <= height {
		return 0
	}
	room := height - 1
	if row < scroll {
		return row
	}
	if row >= scroll+room {
		return row - room + 1
	}
	return scroll
}

func (m *Model) selectedOverview() uirail.RowKind {
	selection, _ := m.rail.Selected()
	return selection.Kind
}

func (m *Model) overviewDrawing(width int, now time.Time) uioverview.Drawing {
	state := &m.workspace.overview
	theme := uitheme.Current()
	basic := m.prefs.glyphMode.Effective() != presentation.GlyphModeAdvanced
	key := overviewCacheKey{window: state.window, width: width, minute: now.Truncate(time.Minute), theme: theme.Name, basic: basic, key: m.listGlyph(keybind.OverviewWindow), automations: !m.runsHeaderSelected(), solved: solvedKey(m.workspace.runs.solved), folded: solvedKey(state.folded), showFinished: m.workspace.runs.showFinished, worktrees: m.worktreesKey(), frame: m.overviewTurnFrame(), easing: solvedKey(state.motion.easing), selected: m.overviewSelectedKey()}
	if state.cache.valid && state.cache.key == key {
		return state.cache.drawing
	}
	palette := overviewPalette(theme)
	var drawing uioverview.Drawing
	if key.automations {
		computed := uioverview.ComputeAutomations(m.workspace.automations.entries, state.window, now)
		drawing = uioverview.DrawAutomations(computed, width, key.key, m.prefs.glyphMode.Effective(), palette)
	} else {
		computed := uioverview.Compute(m.workspace.runs.list, state.window, now, m.heldTickets(), m.workspace.runs.solved)
		computed = uioverview.WithStages(computed, m.stageCounts())
		computed = uioverview.WithBoards(computed, m.workspace.tickets.snapshots, now)
		computed = uioverview.WithWorktrees(computed, m.workspace.runs.list, m.workspace.worktrees.readings, m.worktreeSessions(), now)
		computed.Folded = state.folded
		computed.OpenLanes = state.lanesOpen
		computed.ShowFinished = m.workspace.runs.showFinished
		computed.Selected = key.selected
		computed.Turn, computed.Frame, computed.Easing = m.prefs.motion.Turns(), key.frame, state.motion.easing
		drawing = uioverview.Draw(computed, width, key.key, m.prefs.glyphMode.Effective(), palette)
	}
	state.cache = overviewCache{valid: true, key: key, drawing: drawing}
	return drawing
}

// overviewKey runs the Overview's keys while a header with an Overview is
// selected and the list is not taking text: the window step on the headers
// that take the window, and the page scroll on all of them.
func (m *Model) overviewKey(msg tea.KeyMsg) (tea.Cmd, bool) {
	if !m.overviewScrollable() || m.rail.InputMode() != uirail.BrowseMode {
		return nil, false
	}
	if cmd, ok := m.overviewCursorKey(msg); ok {
		return cmd, true
	}
	action, _ := m.services.listKeys.ActionFor(keybind.Normalize(msg.String()))
	switch action {
	case keybind.Move:
		if !m.runsHeaderSelected() {
			return nil, false
		}
		m.openMetrics()
	case keybind.OverviewWindow:
		if !m.overviewHeaderSelected() {
			return nil, false
		}
		m.stepOverviewWindow()
	case keybind.FoldAll:
		if !m.runsHeaderSelected() {
			return nil, false
		}
		// The Rail folds its groups on the same key, so the key falls through.
		return m.toggleAllTopics(), false
	case keybind.OverviewUp:
		m.scrollOverview(-m.workspace.overview.pageRows)
	case keybind.OverviewDown:
		m.scrollOverview(m.workspace.overview.pageRows)
	default:
		return nil, false
	}
	return nil, true
}

func (m *Model) stepOverviewWindow() {
	m.workspace.overview.window = m.workspace.overview.window.Next()
	m.workspace.overview.scroll = 0
}

// scrollOverview moves the Overview by delta rows; the next paint clamps it.
func (m *Model) scrollOverview(delta int) {
	m.workspace.overview.scroll = max(m.workspace.overview.scroll+delta, 0)
}

// overviewWheel scrolls the Overview for a wheel over the content column.
func (m *Model) overviewWheel(msg tea.MouseMsg) bool {
	if !m.overviewScrollable() || !m.onContentColumn(msg.X, msg.Y) {
		return false
	}
	switch msg.Button {
	case tea.MouseButtonWheelUp:
		m.scrollOverview(-overviewWheelStep)
	case tea.MouseButtonWheelDown:
		m.scrollOverview(overviewWheelStep)
	default:
		return false
	}
	return true
}

// overviewClick steps the window when a press lands on its label, and folds a
// topic when it lands on the topic's line.
func (m *Model) overviewClick(msg tea.MouseMsg) (tea.Cmd, bool) {
	if !m.overviewHeaderSelected() {
		return nil, false
	}
	y0, _ := m.bodyYRange()
	row := msg.Y - y0
	if m.runsHeaderSelected() {
		if cmd, ok := m.overviewCursorClick(row); ok {
			return cmd, true
		}
	}
	if m.workspace.overview.windowRow < 0 || row != m.workspace.overview.windowRow {
		return nil, false
	}
	m.stepOverviewWindow()
	return nil, true
}

func (m *Model) heldTickets() []runs.HeldTicket {
	if m.workspace.runs.host == nil {
		return nil
	}
	return m.workspace.runs.host.HeldTickets
}

func solvedKey(solved map[string]bool) string {
	return strings.Join(slices.Sorted(maps.Keys(solved)), ",")
}
