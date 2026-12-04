package rail

import (
	"time"

	"github.com/YoanWai/agent-manager/internal/keybind"
)

type dropKind uint8

const (
	dropInto dropKind = iota + 1
	dropUnder
	dropBefore
)

type dropTarget struct {
	kind  dropKind
	key   string
	group string
	id    string
	label string
}

type autoscrollState struct {
	edge     int
	running  bool
	x, y     int
	anchor   int
	anchored bool
}

type reorderState struct {
	active     bool
	lift       int
	key        string
	dragging   bool
	moved      bool
	offset     int
	drop       *dropTarget
	autoscroll autoscrollState
}

type menuItem struct {
	label  string
	action ActionKind
	danger bool
}

type rowMenu struct {
	active bool
	// held is the press that opened the menu, still down, which runs the
	// entry it is let go over. pressed is the entry a later press landed
	// on, or -1, which runs only if the release lands on it too.
	held             bool
	pressed          int
	key              string
	title            string
	items            []menuItem
	index            int
	anchorX, anchorY int
}

type ActionKind uint8

const (
	NoAction ActionKind = iota
	Quit
	Focus
	Attach
	NewSession
	NewGroup
	Fork
	Revive
	MarkIdle
	ReviveAll
	Restart
	Kill
	KillAll
	Archive
	Restore
	Delete
	Prompt
	CopyReply
	OpenSettings
	Resize
	NewTerminal
	OpenEditor
	RenameAction
	MoveToGroup
	OpenMessages
	OpenHelp
	OpenReview
	CancelEnd
	NewConnection
	// ToggleFinishedRuns shows or hides the Runs whose Tickets are finished.
	ToggleFinishedRuns
	// OpenRunLog follows the selected Run's log in a terminal tab.
	OpenRunLog
	// ToggleFold folds or unfolds the row; the rail carries it out itself.
	ToggleFold
	NewAutomation
	// ToggleEnabled enables a disabled Automation and disables an enabled one.
	ToggleEnabled
	RunNow
	// DebugSession opens a Debug Session on a finished Automation firing.
	DebugSession
	// SpawnBot starts a Bot from the Bot Profile under the cursor.
	SpawnBot
	// Rebuild opens the card that rebuilds the manager from origin/main.
	Rebuild
	// OpenSurface opens the Agent Surface an asking session published.
	OpenSurface
	// OpenUsage opens the usage card from the AI usage section.
	OpenUsage
	// ToggleHidden steps between the Pull Requests section's followed and
	// hidden views; the rail carries it out itself.
	ToggleHidden
	// ToggleAuthor hides every pull request by the selected one's author in
	// its Project, or shows them again when they are hidden.
	ToggleAuthor
)

type Intent struct {
	Kind   ActionKind
	Target Selection
}

type MutationKind uint8

const (
	SaveCollapsed MutationKind = iota + 1
	SwapSession
	SwapGroup
	PlaceSession
	PlaceSessionBefore
	MoveGroup
)

// Mutation is a caller-shaped persistence request. Root executes it with
// captured concrete services off-loop and calls ApplyMutation on completion.
type Mutation struct {
	Kind          MutationKind
	SessionID     string
	TargetID      string
	Group         string
	ParentID      string
	Path          string
	TargetPath    string
	GroupSiblings []string
	Collapsed     []string
	HostCollapsed []HostFold
	OffsetDelta   int
	Refresh       bool
	FinishReorder bool
}

type AutoScrollRequest struct {
	Lift  int
	After time.Duration
}

type AutoScrollTick struct {
	Lift int
}

type KeyContext struct {
	// BodyOriginY places a menu opened by key beside the cursor row.
	BodyOriginY    int
	ListKeys       keybind.Table
	ArrowStep      bool
	StepInAttaches bool
	EnterFocuses   bool
}

type MouseContext struct {
	BodyOriginY int
	DividerX    int
	FullWidth   bool
	FullLayout  bool
	Now         time.Time
}
