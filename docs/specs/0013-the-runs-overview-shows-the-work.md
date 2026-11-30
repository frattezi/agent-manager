# Spec 0013: The Runs Overview shows the work

Status: accepted (2026-11-29). Vocabulary: [GLOSSARY.md](../../GLOSSARY.md).

## Goal

The Runs Overview answers the wrong question. It opens with a window label and then stacks
seven labelled metric blocks per Project — an in-flight strip, the Blocker Tree, a
finished-per-day bar chart, a pull-request funnel counted in Tickets, a Run-time sparkline and
the last three finished Runs with their summaries. Six of the seven look backwards. On the
owner's own factory, one Project with four in-flight Runs draws 206 lines below the fold, so
the live work is the part that scrolls away.

The owner wants it to answer what is being worked right now: which topics the factory is
moving, how far each Ticket has got, what is in its way, and which worktrees are open. The
aggregates stay, one key away, because they are worth reading occasionally and worth nothing
continuously.

## Non-goals

- **Calling a tracker or a forge.** Topics and stages come from the Ticket Snapshot Fractory
  writes, as [ADR 0005](../adr/0005-run-titles-recovered-from-branch-slugs.md) requires.
- **Writing anything the factory owns.** The Overview still reads. A Run answer, a re-run and
  the solved mark are the openings that already exist; no new write path to a Ticket.
- **The rail's Tickets section.** [Spec 0006](0006-tickets-visible-before-their-first-run.md)
  renames and rebuilds that section. This Spec lands the snapshot decoding 0006 specified and
  leaves its rail work untouched.
- **A dependency graph engine.** The Blocker Tree stays a tree of box-drawing branches. Lanes
  of a left-to-right DAG read better on paper and wrap badly in cells.
- **Charts that are new.** The metrics card carries the charts that exist today, moved, not a
  redesigned set.
- **Dropping a Project's rules.** Mode, base, the Gates and auto-merge stay readable; they move
  off the Project's second line into the metrics card and the Project's own facts.

## Solution

### What the body is

The Overview opens with one **pulse** line — the window, what is in flight, and what the window
finished — and the Held line under it when the queue is Held. Then, per Project, a header naming
the Project, its Mode and its facts, a line of **stage counts**, and the work itself. Nothing is
drawn in a box: Projects are separated by space and told apart by their header, not by a
full-width border in a colour hashed from the Project's name.

### Topics, stages and the work row

Work is grouped into **topics**. A topic is a Ticket's `parent`, read from the Ticket Snapshot.
A Project whose snapshot has never been written, or whose Tickets have no parent, puts them all
in one **Ungrouped** lane and says the topic is not recorded rather than inventing one.

The Project's stage counts are Fractory's own five Ticket statuses — backlog, ready, in
progress, in review, done — in that order, because they are the words the factory already uses
and the screen must not invent a second set.

Each Ticket is one **work row**: the spine and its connector, the state glyph and colour of its
latest Run, the Run Title, a five-pip **stage track** showing how far that Ticket has got
through those same five statuses, what it is doing, and its Ticket number. The tree keeps the
left of the row and takes the slack; the stage track, the detail and the number are three fixed
columns down the whole screen, so values line up vertically rather than ending flush right at a
ragged left edge.

A running Ticket keeps its elapsed time against the Project's usual Run time and the last line
of its log. A needs-human Ticket's question is the row's own line, with the key that answers it
at the end. A Ticket held on a blocker the tree already draws says its status; `held by` is kept
for the blocker the tree cannot show — a Ticket's second and later blockers, drawn once under
the first.

### The dependencies

The Blocker Tree stays, with three additions. The **critical path** — the chain holding the most
unfinished Tickets — is drawn in the heavy box-drawing set and in `Accent`, and the topic line
says `critical path` in words, because the plain glyph set has no heavy counterpart and colour
never carries meaning alone. Each node says how many Tickets it **blocks**. A branch whose
Tickets are all finished is folded away, with `H` showing it as it does today.

### Folding, the cursor and the mouse

A topic folds to one line carrying its counts. `F` folds every topic of every Project.

The Overview gains a cursor of its own. `↵` or a click moves the keyboard from the rail into the
Overview; `esc` gives it back. With the cursor inside, `↑`/`k` and `↓`/`j` step work rows, `[`
and `]` step topics, `space` folds the topic under the cursor, and `↵` opens the Run the row
names. On a work row the footer's scope names the Ticket and its stage, and the keys that act on
it — answer, log, worktree, re-run — are the ones the Runs rows already carry. On a worktree row
they are the worktree's own. Every one of them has a click, every clickable surface has a key,
and both appear in the footer and under `?`.

### Worktrees

Each Project carries a **Worktrees** lane, folded by default, saying how many are open and how
many are dirty. Opened, it lists each worktree: its branch, its Ticket, its age, the session
attached to it if there is one, and whether it is clean. Open worktrees start from Runs that
carry a worktree path and no cleanup, and are confirmed against the repository itself, so a
worktree Fractory has already removed is never listed.

### The metrics

`m` opens a Project's **metrics** card over the list: the finished-per-period chart, the pull
request funnel, the Run-time distribution and the Project's rules. It steps Projects with
`↑`/`↓` and closes with `m` or `esc`. Nothing in it is new; all of it leaves the body.

### Motion

Motion answers a change or a keypress and never idles. Three cases, and no others: a running
row turns its own working glyph; a row whose state changed takes one sweep of `Surface` across
it, once; a fold takes two frames. Nothing redraws while nothing has changed, and the rate is
capped so a terminal reached over SSH is not asked to repaint continuously.

A Settings row, **motion**, takes `full`, `subtle` — the state-change sweep alone — or `off`,
and is read from the store by every process the way the glyph mode is.

## Design

[runs-overview-v1](https://claude.ai/artifact/8DSHa7tSWzKCEyZ4pjSdxo#page-runs-overview-v1) on
the project's design canvas: eight full screens left to right — today's screen, the work body, a
row selected, folded to topics, the worktrees lane, the metrics card, a Run asking, and the
empty state with no topic recorded — then two close-ups, the row's anatomy with the stage track,
the spine's two weights and the three motion cases, and the same screen at 100 cells in plain
glyphs. The page is point-in-time: `consolidate-design` folds it into the main views and deletes
it once this ships.

## User stories

1. As the owner, I want the Overview to open with what is in flight, so that I see the factory's
   state without scrolling.
2. As the owner, I want the work to be the body of the Overview, so that four in-flight Runs do
   not sit 200 lines below six charts.
3. As the owner, I want Tickets grouped under their topic, so that I read the feature rather
   than a list of numbers.
4. As the owner, I want each Project's five stage counts, so that I see the shape of its board
   at a glance.
5. As the owner, I want each Ticket's own stage on its row, so that I can tell a Ticket waiting
   in the backlog from one in review.
6. As the owner, I want the values on each row to line up in columns, so that I can read down
   one of them instead of reading every row.
7. As the owner, I want the critical path drawn and named, so that I know which chain is holding
   the rest of the work up.
8. As the owner, I want each node to say how many Tickets it blocks, so that I know what
   unsticking it would release.
9. As the owner, I want finished branches folded away, so that the tree shows what is left.
10. As the owner, I want to fold a topic to one line, so that a Project I am not working on
    takes one screenful less.
11. As the owner, I want a cursor in the Overview, so that I can open the Run, the log or the
    worktree a row names without finding it again in the rail.
12. As the owner, I want every one of those actions on a click too, so that the mouse reaches
    what the keyboard reaches.
13. As the owner, I want a Run's question on its row, so that I can answer it from the Overview.
14. As the owner, I want the worktrees a Project has open, with their branch, age and whether a
    session is attached, so that I know what is still checked out.
15. As the owner, I want a worktree that has already been removed to be absent, so that the lane
    is not a list of paths that no longer exist.
16. As the owner, I want the charts one key away, so that I can read throughput when I want it
    and never while I am working.
17. As the owner, I want a Project whose Ticket Snapshot has never been written to say its
    topics are unknown, so that I am not shown an empty board as though there were no work.
18. As the owner, I want motion only where something changed, so that a session over SSH is not
    repainting for decoration.
19. As the owner, I want motion configurable in Settings, so that I can turn it down without
    editing a file.
20. As the owner, I want the whole screen to work in plain glyphs and at 100 cells, so that a
    narrow terminal loses the detail and never the state.

## Implementation decisions

**`internal/ui/tickets` lands here.** Spec 0006 specified the package, the Ticket Snapshot
contract pinned to version 1, and the pure board function; none of it is built. This Spec builds
the snapshot decoding and the parent, status and staleness it carries, because the Overview
cannot group or stage anything without them. 0006 keeps its rail section, its row kinds and its
detail column. The package stays boundary-restricted the way `internal/ui/runs` is, reaching
nothing but the file system and `internal/atomicfile`, and `tickets` goes in
`tools/architecture/check-file-names`. The Go side mirrors Fractory's schema pinned to the
version it reads; the writer is
[frattezi/fractory#198](https://github.com/frattezi/fractory/issues/198). A Project with no
snapshot still draws, from Run records alone, with its topics unknown.

**`overview.Compute` gains topics, stages and worktrees, and stays pure.** Run records, snapshot
documents, host state, the worktree readings and `now` go in; the ordered Projects, their topics,
their stage counts, their Blocker Trees and their worktrees come out. It reads no files and no
clock of its own, which is what makes the Solution testable as data. `Draw` stays a pure
function of that value, the width, the glyph mode, the motion setting and the palette.

**The critical path is computed, not drawn.** For each root, the longest chain of unfinished
Tickets by blocker depth, with the count of Tickets each node blocks transitively. Ties go to
the chain holding more Tickets, then to the lower Ticket number, so the mark never flickers
between two equal chains.

**The work row is a shared part, not a layout per caller.** The three right-hand columns — stage
track, detail, Ticket number — are one fixed-width block measured in cells, and the title takes
the slack. The narrow rule drops the detail column first and the stage track second; the state
glyph and the Ticket number never go. Widths are measured by display width, so a CJK or emoji
Run Title cannot shift a column.

**The Overview's cursor is a region of the base screen, not a surface.** There is still one
surface stack and no mode enum: `overviewState` carries whether the keyboard is in the Overview
and which row it is on, `keys.go` routes to it while it is, and the footer is read off the same
state, so it cannot drift out of step with what the keyboard does. Leaving the Overview restores
the rail's selection; it is never saved across a restart.

**Worktree readings come off the ordered effect lane.** One `git worktree list --porcelain` per
Project per poll, on the Git lane, never on the update path. The reading carries its instant;
the lane shows a path only while both the Run record and the reading agree it exists. A
repository that cannot be read keeps its previous reading and the lane says the reading is old.

**Motion is a capped tick, started only when something is moving.** A `tea.Tick` is scheduled
only while at least one row is running or a sweep is outstanding and the motion setting is not
`off`, and it stops when neither holds. `Update` never blocks, and a frame with nothing changed
is not repainted. The state-change sweep is state in `overviewState`, so an unchanged redraw
does not restart it.

**`motion` is a Settings row.** A new key in `ui.SettingSpecs` taking `full`, `subtle` or `off`,
stored in `state.db` and readable by `agent-manager settings`, with a new append-only migration.
Default `full`.

**The metrics card is a card.** It joins the surface stack like Settings and the keys card:
rounded border, `Accent` while focused, a title that reads as one, and a foot naming its keys.
The charts move unchanged, so `ntcharts` stays where it already is and goes nowhere else.

## Testing decisions

A good test drives the manager from the outside and reads what the owner would see: a frame, a
footer, the `?` map. It never asserts on internal structs.

- **Main seam: the frame.** `internal/ui`'s frame integration tests seed the Run registry, a
  Ticket Snapshot, host state and worktree readings, then assert on the rendered Overview. They
  cover: the work body with two Projects; a topic folded and `F`; the cursor entering with `↵`,
  stepping rows and topics, and leaving with `esc`; a needs-human row and its answer key; the
  worktrees lane open; the metrics card open and closed; a Project with no snapshot; the empty
  Overview; plain glyphs; a narrow width; and the mouse, through the surface mouse test, which
  already fails a keyboard-only screen.
- **`internal/ui/tickets`.** The snapshot decoder against fixtures whose field names are copied
  from Fractory's schema, never from the Go struct tags — the held-Tickets decoder was written
  that way once and read nothing. Cases: version 1, an unknown version, a missing `repoPath` or
  `updatedAt`, a Ticket with no `parent`, a `parent` outside the snapshot, unknown fields, and an
  unreadable directory.
- **`internal/ui/overview`.** `Compute` as data: topics and Ungrouped, the five stage counts, the
  critical path including two equal chains, the blocks count, a finished branch folded, a join,
  a cycle, and worktrees agreeing and disagreeing with their Run records. `Draw` at the narrow,
  nominal and wide width, with a CJK and an emoji Run Title pinning the columns.
- **Motion.** A test that the tick is not scheduled with nothing running, is scheduled with a
  running row, stops when it finishes, and is never scheduled with `motion` `off`.
- **Settings.** The `motion` row steps its three values in the modal and round-trips through
  `agent-manager settings`.
- **Acceptance evidence.** The green suite is not the evidence. The evidence comes from a built
  binary run under a throwaway `HOME` on its own socket against the owner's real
  `$FRACTORY_HOME`, with real Runs in flight. The pull request shows frames captured from it:
  the work body, a topic folded, the cursor on a row with the footer, the worktrees lane, the
  metrics card, plain glyphs, a narrow width, and the same over SSH.

## Assumed decisions

Taken while writing the Spec rather than put to the owner. Any of them can be vetoed.

- Stage counts are drawn as counts, not as a proportional bar: a bar of five segments at these
  widths reads as decoration.
- The stage track is `▰`/`▱`, plain `#`/`-`. `●`/`○` would collide with the state glyphs.
- The pulse line replaces the window label and keeps `W` as the key that steps the window.
- A Project's Mode chip stays on its header; its Gates and auto-merge move to the metrics card.
- Topics are ordered by their newest activity, and Tickets inside a topic by blocker order then
  Ticket number.
- `[` and `]` step topics. `m` opens the metrics. Both are free today.
- The Overview's fold state is remembered the way a group's is; the cursor is not.
- The worktree poll runs at the Run poll's interval, not one of its own.
- `H` keeps its meaning and now also unfolds finished branches of the tree.

## Open questions

- Whether a topic should also be openable as its own screen, with the Spec it came from beside
  it. Nothing in this Spec depends on the answer.
- Whether the metrics card should offer the window per Project rather than sharing one window
  with the rest of the Overview.
