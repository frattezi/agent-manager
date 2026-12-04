# Design system

The design language the TUI is drawn in: the tokens every rendered cell
resolves through, the glyph vocabulary, the views, and the rules a change to
any of them is reviewed against. Product rules live in
[PRODUCT.md](../PRODUCT.md), the package map in
[architecture.md](architecture.md); this file is what the screen looks like and
why.

Nothing here is a second source of truth. The colours are
`internal/ui/theme/palettes.go`, the glyphs are
`internal/ui/presentation/glyphs.go` and `chrome.go`, and the chrome is painted
by `internal/ui/frame`, `statusbar` and each feature package. When this file and
the code disagree, the code is right and this file is a defect.

## Tokens

`theme.Theme` is the full token set. Sixteen colours in four jobs:

| job | tokens |
| --- | --- |
| structure | `Bg`, `Surface`, `Overlay`, `Border` |
| type | `Bright`, `Text`, `Dim`, `Subtle` |
| brand | `Accent`, `Accent2`, `Remote` |
| agent state | `Working`, `Waiting`, `Finished`, `Errored`, `Idle` |

What each one means:

- `Bg` is the backdrop, and the ink on an accent fill. A filled chip is `Accent`
  behind `Bg`, never a second neutral behind a colour.
- `Surface` fills the selected row and a chip; `Overlay` is a raised fill, a
  gauge's unfilled track or a gutter; `Border` is an idle panel's border, and a
  focused card borders in `Accent` instead.
- `Bright` is for a value that must win — the selected row's name. `Text` is
  body, `Dim` secondary facts, `Subtle` rules and separators. `Subtle` sits near
  3:1 on `Bg`, so prose never uses it and no word the reader must act on is
  `Subtle` alone.
- `Accent` means *you can act here*: focus, a key in a footer, the wordmark. A
  key printed in any other token is not clickable. `Accent2` names a container —
  a group, a scope, a section header. `Remote` is only ever an SSH connection
  and what hangs under it.
- The five state tokens are below.

Eighteen palettes ship, the owner picks one in Settings, and auto-detect
switches a theme for its `Counterpart` when the OS flips backdrop. So **no
component names a colour**: it names a token. Every theme hands out the same
seven `Swatches()` in the same order, so a colour index stored once stays
legible after a theme change.

Space is a cell: one column across, one row down. Padding is two cells, a blank
row separates the parts of a card, and there are no fractional steps, because a
terminal has no fractional cells. A card's corners are the rounded box-drawing
glyphs; panels, the rail, the preview box and the footer are square.

## Colour never carries meaning alone

Every state is drawn with a glyph, and in a detail column with the word as well.
That is what keeps the product usable in a limited-colour terminal and for a
colour-blind reader.

| state | advanced | basic | token |
| --- | --- | --- | --- |
| working | `◐` | `*` | `Working` |
| starting | `◌` | `~` | `Working` |
| waiting | `◆` | `?` | `Waiting` |
| finished | `●` | `+` | `Finished` |
| errored | `!` | `!` | `Errored` |
| idle | `○` | `.` | `Idle` |
| dead | `✕` | `x` | `Idle` |

`starting` borrows `Working`; `dead` borrows `Idle`, because a dead session must
not read as an error the owner has to fix.

The other marks: `⠿`/`=` reorder grip, `✉`/`@` unread inbox, `⑂`/`Y` worktree,
`▾ ▸`/`v >` group open and closed, `❯` selection and prompt, `◂ ▸`/`< >` step a
field's value, `[…]` the row menu. One cell each, in both sets, so a row's
columns line up in either — which is the whole reason the basic set exists. The
babysit mark is the one two-cell glyph, and its row is measured against the
rail's width, not the glyph's.

A new glyph means a state or an action, never decorates one; it has a basic
counterpart in the same number of cells; and it is read out of `GlyphsFor` or
`ChromeFor`, never written inline at the call site.

## The drawn parts

- **Row** (`internal/ui/rail`). Selection bar, state mark, grip, name, inbox and
  worktree marks, the trailing facts in `Dim`, `[…]`. Columns 1–3 are fixed and
  the name takes the slack, so a narrow terminal loses the facts, not the state.
  Selection is a `Surface` fill with a `Bright` name, never a gutter mark alone.
  A child row is drawn with `├─` / `╰─`, not by indentation alone.
- **Rail width** (`internal/ui/geometry`). A width the owner set by dragging or
  resizing is stored as a ratio and always wins. Unset, the rail takes 30% of
  the terminal under 140 columns, and from 140 columns 40% of it, capped at 60
  cells, so Run titles and their right-hand fact both fit and the detail column
  gives up the width. The rule is a step at 140, not an interpolation.
- **Card** (`internal/ui/surface` and each feature package). Rounded border,
  `Accent` while it has the keyboard; a title that reads as one (`⚙ Settings`,
  `◆ New Session`); one field per line as cursor column, label column, value;
  a foot that names its keys. A stepped value shows `◂ value ▸`, a row that
  opens something shows `↵`, and a value with nothing to offer says why
  (`unavailable (not a git repo)`) instead of vanishing.
- **Footer** (`internal/ui/frame`, `internal/ui/statusbar`). At rest it is one
  line: the cursor row's tier, then `? keys` pinned at the right edge. The
  tier leads with the row's one primary action as a bright bold phrase, its key
  in `Accent` bold, with no background tint; its other keys follow dim. When
  the line is too narrow the last keys are cut and the tier ends in a clickable
  `… more` that presses `,`, the row menu key, so a cut action keeps a mouse
  path; `… more` sits before the pinned `? keys`, which survives at every
  width. A second line appears only while the view is not the default
  (`ATTENTION`, `ARCHIVED`, `HIDDEN`, `HIDE EMPTY`, unread messages): the state
  name in the alert tone and the key that leaves it. It is a state signal, so
  it is absent at rest. The footer is read off the surface stack's top, so it
  cannot drift out of step with what the keyboard does.
- **Gauge** (`internal/ui/theme/gauge.go`, read in the rail's foot). Ten cells,
  the filled part in a state token and the rest in `Overlay`, with the number
  always beside the bar. The fill colour is the verdict, not the metric.
- **Toast** (`internal/ui/statusbar`). One line: the fact, then the fix. No
  cause, no identifier, no stack. If it cannot be said in one line it is a card.

## Views

Two base screens — the list and Review — plus the agent's own pane when a
session is focused. Everything else is a section inside the rail or a surface
over one of them.

| view | what it owes the owner |
| --- | --- |
| Sessions (the list) | the state of every session at a glance, and the attention filter that strips it to waiting, finished and errored |
| Group | a table of the agents it holds, a chip that rolls its children up, and `space` to spawn into it — a group has no pane of its own |
| Runs (Fractory's Overview) | whether the factory is moving, and which Ticket holds the stack up |
| Automations | what fires next, what fired before and how it ended, with the firing's log one key away |
| Bots | which Profiles exist and what is live from each; a Bot is an ordinary session row, so every session key already works on it |
| SSH connections | another machine's sessions in this same rail, drawn in `Remote` under a name the owner gave |
| Review | the session's diff wide enough to read, and comments that go back as one round |
| Focus (the conversation) | the CLI's own screen, with the manager keeping only the three facts above it and the strip that says how to get back |
| Cards | one decision each, with the list still visible under them |
| Agent Surfaces and the Run answer | the place an agent asks something richer than prose, rendered by us from A2UI the agent wrote, and the field a needs-human Run is answered in |
| States of the list | search, archived, the attention filter, the quick prompt bar and resize — each a surface that prints its own exit key |

## Laws

1. **Keyboard and mouse, both.** Every action a key performs is reachable with
   the mouse, every clickable surface has a key, and the footer and the `?` map
   name it. `TestEverySurfaceAnswersTheMouse` fails a keyboard-only screen.
2. **One surface stack decides who takes input.** Base screen below, cards and
   focus above; keys walk from the top, the frame paints from the bottom. No
   mode enum, nothing to restore on the way out.
3. **Shape and text beside colour.** A limited-colour terminal is a supported
   terminal.
4. **Dynamic over hardcoded.** Models, efforts and capabilities are discovered
   at runtime. A maintained list of values an upstream release can change is a
   defect.
5. **Configurable in the UI, or not configurable.** A value the owner can change
   is a Settings row in `state.db`, reachable from the shell too. A new per-user
   file or environment variable is the wrong shape.
6. **Nothing blocks the paint.** Store, tmux, git and network work runs off the
   update path on ordered lanes.
7. **Agent-authored only where there is no right answer.** A view computed from
   files on disk stays plain Go; a model describes a surface only when it is
   asking the owner something.

## Canvases

The same system is drawn out as two pages on claude.ai, built from frames
captured off a real build. They are the owner's private artifacts: the links
work only for accounts they have been shared with.

- Design canvas — the palette, the row anatomy, and each view as an artboard:
  <https://claude.ai/artifact/8DSHa7tSWzKCEyZ4pjSdxo>
- Design system — the tokens, the brand book, and the six drawn parts with live
  previews: <https://claude.ai/artifact/HeJ3qoQ9ugV6yW5z6QLgKJ>
