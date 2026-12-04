package presentation

import "strings"

type GlyphMode string

const (
	GlyphModeBasic    GlyphMode = "basic"
	GlyphModeAdvanced GlyphMode = "advanced"
	// An unset preference follows this default; explicit choices survive a change.
	DefaultGlyphMode = GlyphModeAdvanced
	GlyphModeSetting = "glyph_mode"
)

// Row marks share a one-cell column. ASCII keeps that geometry without
// relying on font fallback.
const (
	workingGlyph  = "*"
	startingGlyph = "~"
	waitingGlyph  = "?"
	finishedGlyph = "+"
	erroredGlyph  = "!"
	idleGlyph     = "."

	reorderGrip      = "="
	inboxGlyph       = "@"
	branchGlyph      = "Y"
	groupOpenGlyph   = "v"
	groupClosedGlyph = ">"
)

var startupFrames = [...]string{"|", "/", "-", "\\"}

var advancedStartupFrames = [...]string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}

func (g GlyphSet) StatusGlyph(s string) string {
	switch s {
	case "working":
		return g.WorkingGlyph
	case "starting":
		return g.StartingGlyph
	case "waiting":
		return g.WaitingGlyph
	case "finished":
		return g.FinishedGlyph
	case "recovering":
		return g.RecoveringGlyph
	case "errored":
		return erroredGlyph
	case "dead":
		return g.DeadGlyph
	default:
		return g.IdleGlyph
	}
}

type GlyphSet struct {
	PromptGlyph, ReplyGlyph, SearchGlyph, SelectionGlyph                                            string
	SettingsGlyph, NewSessionGlyph, NewGlyph, ArchiveGlyph, RestoreGlyph                            string
	RestartGlyph, DeleteGlyph, MoveGlyph, ResetGlyph, ReviewGlyph, SetupGlyph                       string
	FeedGlyph, UpdateGlyph, DownloadGlyph, RefreshGlyph                                             string
	WarningGlyph, CardErrorGlyph, DiffErrorGlyph, DiffCleanGlyph, DiffDoneGlyph, DiffPendingGlyph   string
	WorktreeGlyph, AfterTurnArchiveGlyph, AfterTurnKillGlyph, AskingGlyph, BabysitGlyph, LimitGlyph string
	WorkingGlyph, StartingGlyph, WaitingGlyph, FinishedGlyph, DeadGlyph, CrossGlyph, IdleGlyph      string
	RecoveringGlyph                                                                                 string
	ReorderGrip, InboxGlyph, BranchGlyph, GroupOpenGlyph, GroupClosedGlyph                          string
	ShellGlyph, LoaderHead, LoaderTail, LoaderRest                                                  string
	HeadsUpGlyph, TipGlyph, FeatureGlyph, FixGlyph, OtherGlyph, StartedGlyph, PeopleGlyph           string
	SectionBarGlyph, UnreadGlyph, HighlightGlyph, HistoryGlyph                                      string
	StartupFrames                                                                                   []string
}

func GlyphsFor(mode GlyphMode) GlyphSet {
	if mode.Effective() == GlyphModeAdvanced {
		return GlyphSet{
			WorkingGlyph: "◐", StartingGlyph: "◌", WaitingGlyph: "◆", FinishedGlyph: "●", DeadGlyph: "✕", CrossGlyph: "✕", IdleGlyph: "○", RecoveringGlyph: "↻",
			ReorderGrip: "⠿", InboxGlyph: "✉", BranchGlyph: "⑂", GroupOpenGlyph: "▾", GroupClosedGlyph: "▸",
			ShellGlyph: "❯", LoaderHead: "●", LoaderTail: "•", LoaderRest: "·",
			PromptGlyph: "❯", ReplyGlyph: "↳", SearchGlyph: "⌕", SelectionGlyph: "❯",
			SettingsGlyph: "⚙", NewSessionGlyph: "◆", NewGlyph: "✦", ArchiveGlyph: "◇", RestoreGlyph: "◆",
			RestartGlyph: "↻", DeleteGlyph: "⚠", MoveGlyph: "⇄", ResetGlyph: "↺", ReviewGlyph: "⌥", SetupGlyph: "◈",
			FeedGlyph: "◆", UpdateGlyph: "↑", DownloadGlyph: "↓", RefreshGlyph: "↻",
			WarningGlyph: "▲", CardErrorGlyph: "⚠", DiffErrorGlyph: "✖", DiffCleanGlyph: "✓", DiffDoneGlyph: "✔", DiffPendingGlyph: "○",
			WorktreeGlyph: "⎇", AfterTurnArchiveGlyph: "↓", AfterTurnKillGlyph: "■", AskingGlyph: "?", BabysitGlyph: "🍼", LimitGlyph: "⚑",
			HeadsUpGlyph: "▲", TipGlyph: "✧", FeatureGlyph: "✚", FixGlyph: "●", OtherGlyph: "◌", StartedGlyph: "◇", PeopleGlyph: "♥",
			SectionBarGlyph: "▍", UnreadGlyph: "●", HighlightGlyph: "◆", HistoryGlyph: "⟲",
			StartupFrames: advancedStartupFrames[:],
		}
	}
	return GlyphSet{
		WorkingGlyph: workingGlyph, StartingGlyph: startingGlyph, WaitingGlyph: waitingGlyph,
		FinishedGlyph: finishedGlyph, DeadGlyph: "x", CrossGlyph: "x", IdleGlyph: idleGlyph, RecoveringGlyph: "r",
		ReorderGrip: reorderGrip, InboxGlyph: inboxGlyph, BranchGlyph: branchGlyph,
		GroupOpenGlyph: groupOpenGlyph, GroupClosedGlyph: groupClosedGlyph,
		PromptGlyph: ">", ReplyGlyph: "<", SearchGlyph: "/", SelectionGlyph: ">",
		SettingsGlyph: "#", NewSessionGlyph: "+", NewGlyph: "+", ArchiveGlyph: "A", RestoreGlyph: "R",
		RestartGlyph: "R", DeleteGlyph: "!", MoveGlyph: "M", ResetGlyph: "R", ReviewGlyph: "D", SetupGlyph: "!",
		FeedGlyph: "i", UpdateGlyph: "^", DownloadGlyph: "v", RefreshGlyph: "R",
		WarningGlyph: "!", CardErrorGlyph: "x", DiffErrorGlyph: "x", DiffCleanGlyph: "+", DiffDoneGlyph: "+", DiffPendingGlyph: ".",
		WorktreeGlyph: branchGlyph, AfterTurnArchiveGlyph: "A", AfterTurnKillGlyph: "K", AskingGlyph: "?", BabysitGlyph: "b", LimitGlyph: "!",
		ShellGlyph: ">", LoaderHead: "*", LoaderTail: ":", LoaderRest: ".", StartupFrames: startupFrames[:],
		HeadsUpGlyph: "!", TipGlyph: "?", FeatureGlyph: "+", FixGlyph: "*", OtherGlyph: "-", StartedGlyph: "o", PeopleGlyph: "&",
		SectionBarGlyph: "|", UnreadGlyph: "*", HighlightGlyph: ">", HistoryGlyph: "~",
	}
}

func (mode GlyphMode) Effective() GlyphMode {
	if mode == "" {
		return DefaultGlyphMode
	}
	return mode
}

func (g GlyphSet) StartupFrame(phase int) string {
	return g.StartupFrames[phase%len(g.StartupFrames)]
}

// StepTrack is one pip per step, the steps up to and including the current one
// filled: ▰▰▱▱, or ##-- on a basic-glyph terminal.
func StepTrack(step, steps int, basic bool) string {
	on, off := "▰", "▱"
	if basic {
		on, off = "#", "-"
	}
	step = min(max(step, 0), max(steps-1, 0))
	return strings.Repeat(on, step+1) + strings.Repeat(off, steps-step-1)
}
