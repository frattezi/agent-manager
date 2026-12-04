package help

import (
	"strings"

	"github.com/YoanWai/agent-manager/internal/keybind"
	"github.com/YoanWai/agent-manager/internal/ui/presentation"
	"github.com/YoanWai/agent-manager/internal/ui/pullrequests"
)

// The key map is grouped the way its bindings are learned: by what is under
// the cursor or which screen is up, rather than listed alphabetically.
type helpSection struct {
	id    Focus
	title string
	rows  [][2]string
}

type helpRows struct {
	list keybind.Table
	mode presentation.GlyphMode
	rows [][2]string
}

func (h *helpRows) action(does string, actions ...string) {
	var glyphs []string
	for _, action := range actions {
		if glyph := h.list.Binding(action).Text(" / ", h.mode.Effective() == presentation.GlyphModeAdvanced); glyph != "" {
			glyphs = append(glyphs, glyph)
		}
	}
	if len(glyphs) > 0 {
		h.rows = append(h.rows, [2]string{strings.Join(glyphs, " / "), does})
	}
}

func (h *helpRows) fixed(key, does string) {
	h.rows = append(h.rows, [2]string{key, does})
}

func listHelpRows(list keybind.Table, arrowStep, arrowAttach bool, glyphs Glyphs) [][2]string {
	mode := glyphs.Mode
	h := helpRows{list: list, mode: mode}
	h.fixed("", "Tell your agent to manage sessions and terminals in Agent Manager.")
	h.action("move the cursor up", keybind.Up)
	h.action("move the cursor down", keybind.Down)
	h.fixed("click", "focus from a row or the preview in the split, select otherwise")
	h.fixed("double click", "fold or unfold a group or Runs, focus a session full screen")
	h.fixed("click "+presentation.GlyphsFor(mode).GroupOpenGlyph, "on Runs or a stage heading, fold or unfold it")
	h.fixed(glyphs.RowMenu, "the row's actions, or right click")
	h.fixed("drag "+glyphs.Reorder, presentation.NavigationLabel(mode, "move the row, into another group too, or click it for ↑↓"))
	h.fixed("click a key", "in a footer or a card's foot, run it as if typed")
	if arrowStep {
		stepIn := "step in: focus the session, open the group"
		if arrowAttach {
			stepIn = "step in: attach to the session full screen, open the group"
		}
		h.action(stepIn, keybind.StepIn)
		h.action("step out: close the group", keybind.StepOut)
	}
	h.action("reorder the row up among its siblings", keybind.ReorderUp)
	h.action("reorder the row down among its siblings", keybind.ReorderDown)
	h.action("new session", keybind.NewSession)
	h.action("new terminal tab: a shell under the selected agent, or in the group", keybind.Terminal)
	h.action("new group (name, parent, default path, worktree)", keybind.NewGroup)
	h.action("new SSH connection: another machine's sessions in this list", keybind.NewConnection)
	h.action("rebuild from origin/main and restart; needs rebuild_checkout", keybind.Rebuild)
	h.action("new Automation: work Fractory runs on a schedule", keybind.NewAutomation)
	h.action("search the list by name", keybind.Search)
	h.action("filter to what needs attention (waiting, finished, errored)", keybind.Filter)
	h.action("jump to the next row that needs you, in any section", keybind.NextAttention)
	h.action("archived view", keybind.Archived)
	h.action("hide / show empty groups", keybind.EmptyGroups)
	h.action("Runs: show / hide the finished Tickets (merged, or marked solved)", keybind.FinishedRuns)
	h.action("Runs and Automations Overviews: step the window (click it too)", keybind.OverviewWindow)
	h.action("Runs header: step into the Overview (click a row too)", keybind.Open)
	h.fixed("[ / ]", "Runs Overview cursor: previous / next topic")
	h.fixed("esc", "Runs Overview cursor: give the keyboard back to the rail")
	h.action("Runs Overview worktree row: remove it, after asking", keybind.Delete)
	h.action("Runs Overview: Project metrics card; ↑/↓ step Projects", keybind.Move)
	h.action("Overviews: scroll a page up / down (the wheel too)", keybind.OverviewUp, keybind.OverviewDown)
	h.action("Runs: mark the Ticket solved (hidden as finished) / unmark it", keybind.MarkIdle)
	h.action("answer a needs-human Run; Pull Requests: open an agent", keybind.Prompt)
	h.action("fold / unfold every group, Runs and Overview topic", keybind.FoldAll)
	h.action(resizeHelp(mode), keybind.Resize)
	h.action("settings (also in the root row menu)", keybind.Settings)
	h.action("messages", keybind.Messages)
	h.action("the row's action menu: every action the footer cannot fit", keybind.RowMenu)
	h.action("this key map", keybind.Help)
	h.action("quit (sessions keep running)", keybind.Quit)
	h.fixed("ctrl+c", "quit, except while a session is focused")
	return h.rows
}

func sessionRowHelpRows(list keybind.Table, mode presentation.GlyphMode) [][2]string {
	h := helpRows{list: list, mode: mode}
	h.action("focus it: keys reach the agent, the list stays on screen", keybind.Open)
	h.action("attach it: the pane takes the whole terminal", keybind.Attach)
	h.fixed("", "settings swap what the two do")
	h.action("mark it idle when it is finished or waiting, without entering it", keybind.MarkIdle)
	h.action("quick prompt mode: answer the session without attaching", keybind.Prompt)
	h.action("open what it asks: the round it published, drawn over the list", keybind.AgentSurface)
	h.action("copy its newest reply to the clipboard", keybind.CopyReply)
	h.action("review its diff", keybind.Review)
	h.action("fork it into a new session in the same group", keybind.Fork)
	h.action("rename it, and re-pick its tool", keybind.Rename)
	h.action("move it to a group, or a terminal into a session", keybind.Move)
	h.action("open its working directory in your editor", keybind.Editor)
	h.action("restart it on an empty context (same name, group, dir, tool)", keybind.Restart)
	h.action("kill it / kill every live session (frees their RAM)", keybind.Kill, keybind.KillAll)
	h.action("revive it, its pane included / revive every dead session", keybind.Revive, keybind.ReviveAll)
	h.action("archive / restore (archive kills, restore revives)", keybind.Archive, keybind.Restore)
	h.action("keep it once its turn ends: cancel the archive or kill it asked for", keybind.CancelEnd)
	h.action("delete it", keybind.Delete)
	return h.rows
}

func markHelpRows(list keybind.Table, glyphs Glyphs) [][2]string {
	mode := glyphs.Mode
	g := presentation.GlyphsFor(mode)
	rows := [][2]string{
		{g.WorkingGlyph + " working", "the agent is busy on a turn"},
		{g.WaitingGlyph + " waiting", "blocked on you: a dialog, a permission ask, a question"},
		{g.FinishedGlyph + " finished", "the turn ended; entering the session clears it to idle"},
		{g.IdleGlyph + " idle", "nothing running"},
		{g.StatusGlyph("errored") + " errored", "the tool reported an error"},
		{g.StatusGlyph("dead") + " dead", "the tmux session is gone"},
		{g.StartingGlyph + " starting", "the pane is still launching; its row mark spins"},
		{g.InboxGlyph + "N", "messages from another agent, held until this one is at rest"},
		{g.ReorderGrip, "drag handle; click, then use arrows to move, enter to drop"},
		{g.BranchGlyph, "worktree branch or conversation fork"},
		{g.GroupClosedGlyph + " / " + g.GroupOpenGlyph, "collapsed / expanded group"},
		{glyphs.AfterTurnArchive + " / " + glyphs.AfterTurnKill, "the agent asked to be archived / killed once this turn ends"},
		{g.AskingGlyph, "asking you something: a round it published waits for your answer"},
		{g.BabysitGlyph, "babysitting: `fractory babysit` drives its Tickets to merged"},
	}

	if filter := list.Binding(keybind.Filter).Text(" / ", mode.Effective() == presentation.GlyphModeAdvanced); filter != "" {
		rows = append(rows, [2]string{"", filter + " filters the list down to the marks that need you"})
	}
	return rows
}

// pullRequestMarkHelpRows lists the marks a pull request row can carry, most
// urgent first, since the row shows only the first that holds.
func pullRequestMarkHelpRows(mode presentation.GlyphMode) [][2]string {
	rows := make([][2]string, 0, len(pullrequests.Marks)+2)
	for _, mark := range pullrequests.Marks {
		rows = append(rows, [2]string{mark.Glyph(mode.Effective() == presentation.GlyphModeAdvanced) + " " + mark.Label(), mark.Meaning()})
	}
	return append(rows, [2]string{"", "a row shows the first mark that holds, in this order"})
}

func pullRequestRowHelpRows(list keybind.Table, mode presentation.GlyphMode) [][2]string {
	h := helpRows{list: list, mode: mode}
	h.action("open its URL in the browser", keybind.Editor)
	h.action("copy its URL to the clipboard", keybind.CopyReply)
	h.action("hide the pull request, on this machine only", keybind.Archive)
	h.action("show a hidden pull request again", keybind.Restore)
	h.action("step between the followed and the hidden pull requests", keybind.Archived)
	h.fixed("", "each is in the row menu and on right-click")
	return h.rows
}

func groupRowHelpRows(list keybind.Table, mode presentation.GlyphMode) [][2]string {
	h := helpRows{list: list, mode: mode}
	h.action("fold / unfold", keybind.Open)
	h.action("quick prompt mode: spawn a new agent in the group", keybind.Prompt)
	h.action("edit it: name, default path, worktree", keybind.Rename)
	h.action("move it, with its whole subtree, under another group", keybind.Move)
	h.action("open its default path in your editor", keybind.Editor)
	h.action("kill every live session in it / everywhere", keybind.Kill, keybind.KillAll)
	h.action("revive every dead session in it / everywhere", keybind.Revive, keybind.ReviveAll)
	h.action("archive / restore the subtree (archive kills, restore revives)", keybind.Archive, keybind.Restore)
	h.action("delete the group and its subtree", keybind.Delete)
	return h.rows
}

func sharedVerbHelpRows(list keybind.Table, mode presentation.GlyphMode) [][2]string {
	h := helpRows{list: list, mode: mode}
	h.action("dealt with", keybind.MarkIdle)
	h.action("run again", keybind.Restart)
	h.action("act on the row", keybind.Prompt)
	h.action("put away", keybind.Archive)
	return h.rows
}

func runRowHelpRows(list keybind.Table, mode presentation.GlyphMode) [][2]string {
	h := helpRows{list: list, mode: mode}
	h.action("open the Run's log in a terminal tab (↵ only selects it)", keybind.RunLog)
	h.action("answer a needs-human Run", keybind.Prompt)
	h.action("mark the Ticket solved (hidden as finished) / unmark it", keybind.MarkIdle)
	h.action("show / hide the finished Tickets (merged, or marked solved)", keybind.FinishedRuns)
	h.action("Runs header: step into the Overview", keybind.Open)
	h.action("open the Project metrics card", keybind.Move)
	return h.rows
}

func connectionRowHelpRows(list keybind.Table, mode presentation.GlyphMode) [][2]string {
	h := helpRows{list: list, mode: mode}
	h.action("fold / unfold", keybind.Open)
	h.action("edit its name and SSH destination", keybind.Rename)
	h.action("remove it; its sessions keep running on that host", keybind.Delete)
	h.action("new session or terminal on that host", keybind.NewSession, keybind.Terminal)
	h.action("move one of its agents to another group there", keybind.Move)
	h.fixed("", "its agents: attach, prompt, kill, revive, archive, restore, delete")
	h.fixed("", "its groups: delete there, with their subgroups and sessions")
	h.fixed("", "its agents, terminals and groups: rename")
	h.fixed("", "attach opens an SSH attach in this terminal")
	return h.rows
}

func automationRowHelpRows(list keybind.Table, mode presentation.GlyphMode) [][2]string {
	h := helpRows{list: list, mode: mode}
	h.action("fold the header, show an Automation's firings, open a firing's log", keybind.Open)
	h.action("open the firing's log, on an Automation its newest firing's", keybind.Attach)
	h.fixed("", "a log tab follows a running firing and stays readable after")
	h.fixed("click "+presentation.GlyphsFor(mode).GroupOpenGlyph, "on the header or an Automation, fold or unfold it")
	h.fixed("double click", "on a firing, open its log")
	h.action("edit it: the dialog opens on what is stored", keybind.Rename)
	h.action("enable / disable it; a disabled Automation keeps its setup", keybind.EnableToggle)
	h.action("run it now for the current instant; its schedule is untouched", keybind.RunNow)
	h.action("delete it, after a confirmation", keybind.Delete)
	h.action("on a finished firing, open a Debug Session on it", keybind.DebugSession)
	h.fixed("", "each is in the row menu too")
	return h.rows
}

func computerRowHelpRows(list keybind.Table, mode presentation.GlyphMode) [][2]string {
	h := helpRows{list: list, mode: mode}
	h.action("fold or unfold the Computer usage header at the rail's foot", keybind.Open)
	h.fixed("click "+presentation.GlyphsFor(mode).GroupOpenGlyph, "on the header, fold or unfold it; folded it shows cpu and mem")
	h.fixed("", "the computer stats setting hides the section")
	return h.rows
}

func usageRowHelpRows(list keybind.Table, mode presentation.GlyphMode) [][2]string {
	h := helpRows{list: list, mode: mode}
	h.action("fold or unfold the AI usage header at the rail's foot", keybind.Open)
	h.fixed("click "+presentation.GlyphsFor(mode).GroupOpenGlyph, "on the header, fold or unfold it; folded it names the fullest Login")
	h.action("open the usage card: 24h, 7d, 30d, all", keybind.Restore)
	h.fixed("click a Login", "opens the usage card; h and l or its arrows step the window")
	h.fixed("", "the usage meters setting hides the section and the card")
	return h.rows
}

func botRowHelpRows(list keybind.Table, mode presentation.GlyphMode) [][2]string {
	h := helpRows{list: list, mode: mode}
	h.action("fold the Bots header, show or hide a Profile's live Bots", keybind.Open)
	h.fixed("click "+presentation.GlyphsFor(mode).GroupOpenGlyph, "on the header or a Profile, fold or unfold it")
	h.action("on a Profile, spawn a Bot from it; several may run at once", keybind.SpawnBot)
	h.fixed("", "a live Bot is a session row: every session key works on it")
	h.fixed("", "Profiles are made and edited from a shell: agent-manager bots")
	h.fixed("", "each is in the row menu too")
	return h.rows
}

// helpSections is the catalog for one setting of the arrow-step pair: off,
// the rows that pair would answer are left out rather than named as dead.
func helpSections(ctx Context) []helpSection {
	mode := ctx.Glyphs.Mode
	list := ctx.ListKeys
	sections := []helpSection{
		{title: "list", rows: listHelpRows(list, ctx.ArrowStep, ctx.ArrowAttach, ctx.Glyphs)},
		{title: "the four verbs every row shares", rows: sharedVerbHelpRows(list, mode)},
		{id: FocusSession, title: "session under the cursor", rows: sessionRowHelpRows(list, mode)},
		{title: "the mark on a session row", rows: markHelpRows(list, ctx.Glyphs)},
		{title: "the mark on a Pull Requests row", rows: pullRequestMarkHelpRows(mode)},
		{id: FocusPullRequest, title: "Pull Request under the cursor", rows: pullRequestRowHelpRows(list, mode)},
		{id: FocusGroup, title: "group under the cursor", rows: groupRowHelpRows(list, mode)},
		{id: FocusConnection, title: "SSH connection under the cursor", rows: connectionRowHelpRows(list, mode)},
		{id: FocusAutomation, title: "Automation under the cursor", rows: automationRowHelpRows(list, mode)},
		{id: FocusRun, title: "Run under the cursor", rows: runRowHelpRows(list, mode)},
		{id: FocusBot, title: "Bot Profile under the cursor", rows: botRowHelpRows(list, mode)},
		{title: "AI usage under the cursor", rows: usageRowHelpRows(list, mode)},
		{title: "Computer usage under the cursor", rows: computerRowHelpRows(list, mode)},
		{title: titledWith("quick prompt mode", list, mode, keybind.Prompt), rows: [][2]string{
			{"↵", "send"},
			{"alt+↵", "send and keep the text, to send it again"},
			{presentation.NavigationLabel(mode, "↑↓"), "switch the target session, or step the caret in a taller prompt"},
			{"tab", "step the tool a spawn uses forward (alt+m too)"},
			{"shift+tab", "step the tool a spawn uses back one"},
			{ctx.QuickKeys.Model, "pick the spawn's model from the ones the tool lists; type to filter"},
			{ctx.QuickKeys.Effort, "step the spawn's reasoning effort through the model's levels"},
			{ctx.QuickKeys.Profile, "step the spawn's profile, for a tool that has them"},
			{ctx.QuickKeys.Env, "step the spawn's environment profile; a group's own starts it"},
			{"ctrl+p", "open the prompt history as a filterable list; ↵ recalls the pick"},
			{presentation.NavigationLabel(mode, "shift+↑"), "bring back an earlier prompt, again for the one before"},
			{presentation.NavigationLabel(mode, "shift+↓"), "walk toward the newest; past it, your own draft returns"},
			{"click", "step a spawn choice the way its key does, or pick a listed model"},
			{"ctrl+t", "toggle worktree for the spawned agent (alt+w too)"},
			{"ctrl+v", "paste an image as a chip at the cursor"},
			{"⌫", "next to a chip, delete the whole chip"},
			{presentation.NavigationLabel(mode, "←→"), "step over a chip as one token"},
			{"esc", "close"},
		}},
		{title: "inside a session (attached or focused)", rows: sessionHelpRows(ctx.SessionKeys, ctx.ArrowStep, ctx.AttachedBack, [][2]string{
			{"wheel", "focused: scroll the pane's history, type to catch up"},
			{"drag", "focused: select pane text and copy it"},
			{"click the list", "focused: back to the manager (mouse back too)"},
			{"double click", "focused: copy the word"},
			{"triple click", "focused: copy the line"},
			{"click", "focused: open the link under it, else a tracking agent gets it"},
			{"alt+drag", "focused: pass a whole drag to that agent UI"},
		}, mode)},
		reviewHelpSection(list, ctx.ReviewRows, mode),
		{title: titledWith("messages", list, mode, keybind.Messages), rows: [][2]string{
			{"click the chip", "unread or messages in the key legend: opens the messages"},
			{"click", "select a title, click it again to open its link"},
			{"click a tab", "on a release: show that tab, or a Changes filter"},
			{presentation.NavigationLabel(mode, "↑↓"), "pick a message"},
			{presentation.NavigationLabel(mode, "←→ / tab"), "on a release: Overview, Changes, Thanks"},
			{"f", "on Changes: all, features, fixes, under the hood"},
			{"pgup / pgdn", "scroll its body"},
			{"wheel", "scroll its body"},
			{"home / end", "jump to its top or bottom"},
			{"↵", "open its link in the browser"},
			{"u", "on an update message: update and restart"},
			{"r", "refresh releases and messages"},
			{"x", "dismiss it for good"},
			{"esc", "close"},
		}},
		{title: titledWith("settings", list, mode, keybind.Settings), rows: [][2]string{
			{presentation.NavigationLabel(mode, "↑↓ / wheel"), "pick a field"},
			{presentation.NavigationLabel(mode, "←→"), "change the value, including Compatible / Advanced symbols"},
			{"click", "pick a field, click it again to change or run it"},
			{"click once", "the docs, saved prompts and the symbols preview"},
			{"tab / shift+tab", "step between groups"},
			{"space", "fold or unfold a group; so do ↵ and a click on its heading"},
			{"↵", "run the field's action, like saved prompts or the docs"},
			{"esc", "save and close"},
		}},
		{title: "saved prompts", rows: [][2]string{
			{"n / ↵ / d", "new, edit, delete"},
			{"ctrl+s", "save"},
			{presentation.NavigationLabel(mode, "←→"), "on a new session, pick one"},
			{"ctrl+o", "open the list"},
		}},
		{title: titledWith("dialogs", list, mode, keybind.NewSession, keybind.NewGroup, keybind.Rename, keybind.Fork, keybind.Move), rows: [][2]string{
			{"tab", "next field"},
			{presentation.NavigationLabel(mode, "↑↓"), "next field, or step the caret in a taller New Session prompt"},
			{"ctrl+v", "in a prompt field, paste an image as a chip"},
			{presentation.NavigationLabel(mode, "←→"), "change a picker's value"},
			{"type", "in the model field, filter what the tool lists; tab fills one in"},
			{"ctrl+o", "in the model field, open or close the whole list"},
			{"click", "focus a field, click it again to change it, or pick a listed entry"},
			{"click outside", "close the card as esc does, unless it holds a draft"},
			{"↵", "confirm"},
			{"esc", "cancel"},
		}},
		{title: titledWith("what a session asks", list, mode, keybind.AgentSurface), rows: [][2]string{
			{"tab / " + presentation.NavigationLabel(mode, "↓"), "next question"},
			{"shift+tab / " + presentation.NavigationLabel(mode, "↑"), "previous question"},
			{presentation.NavigationLabel(mode, "←→"), "step a choice; on several choices, move the cursor"},
			{"space", "toggle a check box, or the choice under the cursor"},
			{"type / ⌫", "in a field, write the answer the choices do not cover"},
			{"↵", "send the round; it is typed in once the session is at rest"},
			{"click", "focus a question, pick a choice, flip a check box"},
			{"click ↵ send", "on the card's foot, send the round"},
			{"wheel", "scroll a round taller than the card"},
			{"esc", "close; the round stays unanswered and the row keeps its mark"},
		}},
		{title: "setup step", rows: [][2]string{
			{"i", "run the installer, or update a CLI that is too old"},
			{"c", "copy that command"},
			{"click command", "copy it, the same as c"},
			{"esc", "close"},
		}},
	}
	return formatSections(sections, ctx.Glyphs.Mode)
}

func formatSections(sections []helpSection, mode presentation.GlyphMode) []helpSection {
	for i := range sections {
		sections[i].title = presentation.KeyLabel(mode, sections[i].title)
		for j := range sections[i].rows {
			for col := range sections[i].rows[j] {
				sections[i].rows[j][col] = presentation.KeyLabel(mode, sections[i].rows[j][col])
			}
		}
	}
	return sections
}

func sessionHelpRows(keys keybind.Table, arrowStep, attachedBack bool, mouseRows [][2]string, mode presentation.GlyphMode) [][2]string {
	rows := [][2]string{
		{"typing", "goes straight to the agent, q included"},
		{"ctrl+c", "goes to the agent"},
	}
	detach := keys.Binding(keybind.Detach).Keys()
	back := "back to the manager"
	if len(detach) > 1 {
		back += " (" + keybind.Keys(detach[1:]...).Label() + " too)"
	}
	rows = append(rows, [2]string{detach[0].Tea(), back})
	if arrowStep {
		where := "focused"
		if attachedBack {
			where = "focused or attached"
		}
		rows = append(rows, [2]string{presentation.NavigationLabel(mode, "←"), where + ": back to the manager, at the prompt's start"})
	}
	if label := keys.Binding(keybind.Review).Label(); label != "" {
		rows = append(rows, [2]string{label, "review the session's diff, esc returns"})
	}
	if label := keys.Binding(keybind.Editor).Label(); label != "" {
		rows = append(rows, [2]string{label, "open its directory in an editor"})
	}
	if label := keys.Binding(keybind.Resize).Label(); label != "" {
		// The section covers an attach too, where no resize binding is
		// installed, so the row names the screen that keeps it.
		rows = append(rows, [2]string{label, "focused: " + resizeHelp(mode)})
	}
	if label := keys.Binding(keybind.SavedPrompt).Label(); label != "" {
		rows = append(rows, [2]string{label, "focused: open saved prompts and paste the pick"})
	}
	if label := keys.Binding(keybind.AgentSurface).Label(); label != "" {
		rows = append(rows, [2]string{label, "focused: open what the session asks, over the conversation"})
	}
	if label := keys.Binding(keybind.TmuxPrefix).Label(); label != "" {
		rows = append(rows, [2]string{label, "attached: tmux's prefix, in place of yours"})
	}
	rows = append(rows, [2]string{"pgup/pgdn", "focused: scroll the pane's history on its normal screen"})
	return append(rows, mouseRows...)
}

// resizeHelp is the one wording the list's and a focused session's key map
// share for the divider, so the two never drift apart.
func resizeHelp(mode presentation.GlyphMode) string {
	if mode.Effective() == presentation.GlyphModeBasic {
		return "resize split: left/right, h/l, drag; enter sets, esc cancels"
	}
	return "resize the split (←→ or hl, drag; ↵ commits, esc cancels)"
}

func titledWith(name string, list keybind.Table, mode presentation.GlyphMode, actions ...string) string {
	var glyphs []string
	for _, action := range actions {
		if glyph := list.Binding(action).Text(" / ", mode.Effective() == presentation.GlyphModeAdvanced); glyph != "" {
			glyphs = append(glyphs, glyph)
		}
	}
	if len(glyphs) == 0 {
		return name
	}
	return name + " (" + strings.Join(glyphs, ", ") + ")"
}

func reviewHelpSection(list keybind.Table, keys [][2]string, mode presentation.GlyphMode) helpSection {
	rows := [][2]string{
		{"", "Tell your agent what to review in Agent Manager; they set it up."},
		{"click", "open a file, move to a code line, or run a header key"},
	}
	return helpSection{title: titledWith("review", list, mode, keybind.Review), rows: append(rows, keys...)}
}

func (s State) visibleSections(ctx Context) []helpSection {
	if s.scope == Review {
		return formatSections([]helpSection{reviewHelpSection(ctx.ListKeys, ctx.ReviewRows, ctx.Glyphs.Mode)}, ctx.Glyphs.Mode)
	}
	sections := helpSections(ctx)
	for i, section := range sections {
		if s.focus != "" && section.id == s.focus {
			// The row's own section leads and the others follow in catalog order.
			start := (i + s.shift) % len(sections)
			return append(append([]helpSection(nil), sections[start:]...), sections[:start]...)
		}
	}
	return sections
}

// matchHelp narrows the catalog to rows whose key or description contains
// the query. A matching section title keeps all of that section's rows.
func matchHelp(sections []helpSection, query string) []helpSection {
	query = strings.ToLower(strings.TrimSpace(query))
	if query == "" {
		return sections
	}
	var kept []helpSection
	for _, section := range sections {
		if strings.Contains(strings.ToLower(section.title), query) {
			kept = append(kept, section)
			continue
		}
		var rows [][2]string
		for _, row := range section.rows {
			if strings.Contains(strings.ToLower(row[0]), query) ||
				strings.Contains(strings.ToLower(row[1]), query) {
				rows = append(rows, row)
			}
		}
		if len(rows) > 0 {
			kept = append(kept, helpSection{title: section.title, rows: rows})
		}
	}
	return kept
}

func helpRowCount(sections []helpSection) int {
	count := 0
	for _, section := range sections {
		for _, row := range section.rows {
			if row[0] != "" {
				count++
			}
		}
	}
	return count
}
