package rail

import (
	"github.com/YoanWai/agent-manager/internal/keybind"
	"github.com/YoanWai/agent-manager/internal/ui/presentation"
)

// ReviewModeHint is the row tier's reminder that an agent can be asked to
// open Review itself.
const ReviewModeHint = `tell your agent "set review mode"`

// Legend is one footer tier Rail decides: its title, its bindings, and
// whether it recedes behind the tier above it. Root paints it with the
// app's legend bar.
type Legend struct {
	Title string
	// Primary is the row's one next action, decided here per row kind and
	// state; the painter only draws it first and bright.
	Primary     [2]string
	OneLine     bool
	Faint       bool
	Pin         [2]string
	Scopes      [][3]string
	Leads       [][2]string
	Alerts      [][2]string
	Hint        string
	Pairs       [][2]string
	Quiet       bool
	ActionPairs []bool
}

// LegendContext carries the root facts a legend reads. Row and Session are
// root's current record of the row under the cursor, set only when RowOK;
// Session is filled for session rows. Unread is the messages alert, empty
// when nothing is unread.
type LegendContext struct {
	GlyphMode      presentation.GlyphMode
	ListKeys       keybind.Table
	EnterFocuses   bool
	MouseDisabled  bool
	ArrowStep      bool
	StepInAttaches bool
	FullLayout     bool
	Row            Selection
	RowOK          bool
	Session        Session
	Widest         bool
	Unread         [2]string
	Messages       [2]string
}

// RowLegend is the tier for the entry under the cursor: what this session or
// this group can be told to do.
func (m Model) RowLegend(ctx LegendContext) Legend {
	legend := m.rowLegend(ctx)
	legend.OneLine = true
	return legend
}

func (m Model) rowLegend(ctx LegendContext) Legend {
	k := ctx.glyph
	enterHint, attachHint := "focus / fold", "attach"
	if !ctx.EnterFocuses {
		enterHint, attachHint = "attach / fold", "focus"
	}
	if !ctx.RowOK {
		return Legend{}
	}
	if ctx.Row.Kind == GroupRow && ctx.Row.Group == "" {
		if m.showArchived {
			return Legend{Title: "Root", Pairs: boundPairs([][2]string{{k(keybind.Editor), "editor"}})}
		}
		return Legend{Title: "Root", Primary: ctx.quickModeLead(), Pairs: boundPairs([][2]string{
			{k(keybind.Editor), "editor"}, ctx.pair(keybind.Kill, "kill", keybind.KillAll, "all"), ctx.pair(keybind.Revive, "revive", keybind.ReviveAll, "all"),
		})}
	}
	if m.showArchived {
		return Legend{Title: "Archived", Pairs: boundPairs([][2]string{
			{k(keybind.Editor), "editor"}, {k(keybind.Rename), "rename"}, {k(keybind.Move), "move"},
			m.archiveRestoreLegend(ctx), {k(keybind.Delete), "delete"},
		})}
	}
	if ctx.Row.Kind == GroupRow {
		foldAction := "fold"
		if m.IsCollapsed(ctx.Row.Group) {
			foldAction = "unfold"
		}
		pairs := [][2]string{{k(keybind.Open), foldAction}}
		if !ctx.MouseDisabled {
			pairs = append(pairs, [2]string{"double click", foldAction})
		}
		if ctx.ArrowStep {
			pairs = append(pairs, ctx.pair(keybind.StepOut, "close", keybind.StepIn, "open"))
		}
		pairs = append(pairs, [][2]string{
			{k(keybind.Editor), "editor"}, {k(keybind.Rename), "rename"}, {k(keybind.Move), "move"},
			ctx.pair(keybind.Kill, "kill", keybind.KillAll, "all"), ctx.pair(keybind.Revive, "revive", keybind.ReviveAll, "all"),
			m.archiveRestoreLegend(ctx), {k(keybind.Delete), "delete"},
		}...)
		return Legend{Title: "Group", Primary: ctx.quickModeLead(), Pairs: boundPairs(pairs)}
	}
	session := ctx.Session
	title := "Session"
	primary := [2]string{k(keybind.Prompt), "prompts it"}
	review := [][2]string{{k(keybind.Review), "review mode"}}
	hint := ""
	if k(keybind.Review) != "" {
		hint = ReviewModeHint
	}
	conversation := [][2]string{{k(keybind.CopyReply), "copy"}, {k(keybind.Fork), "fork"}}
	if session.IsShell {
		// A shell has no conversation, so the keys that would prompt,
		// review or fork one are left off rather than offered and refused.
		title, primary, review, hint, conversation = "Shell", [2]string{k(keybind.Open), "focuses it"}, nil, "", nil
		if !ctx.EnterFocuses {
			primary[1] = "attaches it"
		}
	}
	if session.Asking {
		primary = [2]string{k(keybind.AgentSurface), "opens what it asks"}
	}
	pairs := [][2]string{{k(keybind.Open), enterHint}, {k(keybind.Attach), attachHint}}
	if !ctx.MouseDisabled {
		gesture := "double click"
		if !ctx.FullLayout {
			gesture = "click"
		}
		pairs = append(pairs, [2]string{gesture, "focus"})
	}
	if ctx.ArrowStep {
		stepIn := "focus"
		if ctx.StepInAttaches {
			stepIn = "attach"
		}
		pairs = append(pairs, [2]string{k(keybind.StepIn), stepIn})
	}
	pairs = append(pairs, review...)
	if (session.Status == "finished" || session.Status == "waiting") && !session.Archived {
		pairs = append(pairs, [2]string{k(keybind.MarkIdle), "mark idle"})
	}
	if session.Babysitting {
		pairs = append(pairs, [2]string{presentation.GlyphsFor(ctx.GlyphMode).BabysitGlyph, "babysitting Tickets to merged"})
	}
	if session.AfterTurn != "" {
		pairs = append(pairs, [2]string{k(keybind.CancelEnd), "cancel " + session.AfterTurn})
	}
	pairs = append(pairs, conversation...)
	// o sits outside the conversation keys: a shell's directory is worth
	// opening as much as an agent's.
	pairs = append(pairs, [][2]string{
		{k(keybind.Editor), "editor"}, {k(keybind.Rename), "rename"}, {k(keybind.Move), "move"},
		ctx.pair(keybind.Kill, "kill", keybind.KillAll, "all"), ctx.pair(keybind.Revive, "revive", keybind.ReviveAll, "all"), {k(keybind.Restart), "restart"},
		m.archiveRestoreLegend(ctx), {k(keybind.Delete), "delete"},
	}...)
	if primary[0] == "" {
		primary = [2]string{}
	}
	if session.IsShell {
		pairs = pairs[1:]
	}
	return Legend{Title: title, Primary: primary, Hint: hint, Pairs: boundPairs(pairs)}
}

func (m Model) RowLegendInView(ctx LegendContext, archived bool) Legend {
	m.showArchived = archived
	return m.RowLegend(ctx)
}

// ViewLegend is the tier that appears only while the view is not the default:
// each filter or mode the owner must be able to leave, with the key that
// leaves it, and the messages alert. At rest it has nothing to say and the
// footer is the cursor row's tier alone; every other key is one ? away.
func (m Model) ViewLegend(ctx LegendContext) Legend {
	k := ctx.glyph
	var scopes [][3]string
	if m.ShowArchived() || ctx.Widest {
		scopes = append(scopes, [3]string{"ARCHIVED", k(keybind.Archived), "back to active"})
	}
	if (m.ShowHidden() && !m.ShowArchived()) || ctx.Widest {
		scopes = append(scopes, [3]string{"HIDDEN", k(keybind.Archived), "back to followed"})
	}
	if m.FilteringAttention() || ctx.Widest {
		scopes = append(scopes, [3]string{"ATTENTION", k(keybind.Filter), "show all"})
	}
	if (m.HideEmptyGroups() && !m.ShowArchived()) || ctx.Widest {
		scopes = append(scopes, [3]string{"HIDE EMPTY", k(keybind.EmptyGroups), "show empty"})
	}
	var alerts [][2]string
	if ctx.Unread[0] != "" {
		alerts = append(alerts, ctx.Unread)
	}
	var pairs [][2]string
	var actions []bool
	if ctx.Messages[0] != "" {
		pairs, actions = append(pairs, ctx.Messages), append(actions, true)
	}
	return Legend{Title: "View", Quiet: true, Faint: true, OneLine: true, Scopes: scopes, Alerts: alerts, Pairs: pairs, ActionPairs: actions}
}

// ReorderLegend is the tier a lifted row shows while it moves.
func (m Model) ReorderLegend(mode presentation.GlyphMode) Legend {
	info := m.ReorderInfo()
	if info.DropLabel != "" {
		return Legend{Title: "Move", Pairs: [][2]string{
			{"release", "move " + info.DropLabel}, {"esc", "put back"},
		}}
	}
	return Legend{Title: "Reorder", Pairs: [][2]string{
		{presentation.NavigationLabel(mode, "drag / ↑↓ / wheel"), "move"}, {"↵ / release", "drop"}, {"esc", "put back"},
	}}
}

func (ctx LegendContext) quickModeLead() [2]string {
	return [2]string{ctx.glyph(keybind.Prompt), "quick prompt mode"}
}

// archiveRestoreLegend leaves out the key of the pair that no-ops in this view.
func (m Model) archiveRestoreLegend(ctx LegendContext) [2]string {
	if m.ShowArchived() {
		return [2]string{ctx.glyph(keybind.Restore), "restore"}
	}
	return [2]string{ctx.glyph(keybind.Archive), "archive"}
}

func (ctx LegendContext) pair(first, firstLabel, second, secondLabel string) [2]string {
	switch {
	case ctx.glyph(first) == "":
		return [2]string{ctx.glyph(second), secondLabel}
	case ctx.glyph(second) == "":
		return [2]string{ctx.glyph(first), firstLabel}
	}
	return [2]string{ctx.glyph(first, second), firstLabel + " / " + secondLabel}
}

func boundPairs(pairs [][2]string) [][2]string {
	kept := pairs[:0]
	for _, pair := range pairs {
		if pair[0] != "" {
			kept = append(kept, pair)
		}
	}
	return kept
}

func (ctx LegendContext) glyph(actions ...string) string {
	joined := ""
	for _, action := range actions {
		glyph := ctx.ListKeys.Binding(action).Text("/", ctx.GlyphMode.Effective() == presentation.GlyphModeAdvanced)
		if glyph == "" {
			continue
		}
		if joined != "" {
			joined += "/"
		}
		joined += glyph
	}
	return joined
}

// RemoteRow is what the footer needs to know about a row behind an SSH
// connection.
type RemoteRow struct {
	Kind     RowKind
	Host     string
	Terminal bool
	Dead     bool
}

// RemoteLegend is the tier for a connection's rows: only the keys the
// connection carries out.
func (m Model) RemoteLegend(ctx LegendContext, row RemoteRow, collapsed bool) Legend {
	legend := m.remoteLegend(ctx, row, collapsed)
	legend.OneLine = true
	return legend
}

func (m Model) remoteLegend(ctx LegendContext, row RemoteRow, collapsed bool) Legend {
	k := ctx.glyph
	fold := "fold"
	if collapsed {
		fold = "unfold"
	}
	primary := ctx.quickModeLead()
	switch row.Kind {
	case ConnectionRow:
		return Legend{Title: "SSH connection", Primary: primary, Pairs: boundPairs([][2]string{
			{k(keybind.Open), fold}, {k(keybind.Terminal), "terminal"}, {k(keybind.NewGroup), "group"}, {k(keybind.Rename), "edit"}, {k(keybind.Delete), "remove"},
		})}
	case GroupRow:
		pairs := [][2]string{{k(keybind.Open), fold}, {k(keybind.Terminal), "terminal"}, {k(keybind.NewGroup), "group"}, {k(keybind.Rename), "rename"}}
		if !m.showArchived {
			pairs = append(pairs, [2]string{k(keybind.Delete), "delete"})
		}
		return Legend{Title: "Group", Primary: primary, Pairs: boundPairs(pairs)}
	}
	title, kill := "Session", "kill"
	if row.Terminal {
		title, kill, primary = "Shell", "close", [2]string{}
	}
	pairs := [][2]string{{k(keybind.Open, keybind.Attach), "attach over SSH"}, {k(keybind.Kill), kill}, {k(keybind.Rename), "rename"}}
	if !row.Terminal {
		pairs = append(pairs, [2]string{k(keybind.Delete), "delete"})
	}
	if row.Dead {
		pairs = append(pairs, [2]string{k(keybind.Revive), "revive"})
	}
	if !row.Terminal {
		pairs = append(pairs, [2]string{k(keybind.Move), "move"})
	}
	pairs = append(pairs, m.archiveRestoreLegend(ctx))
	return Legend{Title: title + " on " + row.Host, Primary: primary, Pairs: boundPairs(pairs)}
}

func (m Model) RemoteLegendInView(ctx LegendContext, row RemoteRow, collapsed, archived bool) Legend {
	m.showArchived = archived
	return m.RemoteLegend(ctx, row, collapsed)
}
