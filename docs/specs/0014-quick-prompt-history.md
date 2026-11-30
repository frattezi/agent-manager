# Spec 0014: Quick prompt history

Status: accepted (2026-11-30). Vocabulary: [GLOSSARY.md](../../GLOSSARY.md).

## Goal

Quick prompt mode is where most prompts are written: a line typed into the bar
and sent at whichever row the cursor is on. Today that line exists once. A click
elsewhere closes the bar and the text is gone; a sent prompt is gone the moment
it is delivered. Retyping a long prompt — a slash command with its arguments, a
paragraph of instructions — is the common case, and nothing in the manager
remembers it.

The owner wants the bar to remember. Open it, press `shift+↑`, and the prompt
that was last typed comes back, whether it was sent or abandoned when the bar
closed. Press it again for the one before. Press `shift+↓` to come back toward
the present, and past the newest entry the draft that was being typed before the
walk started returns untouched. The whole history is also a list: `ctrl+p`, or a
click on the bar's history chip, opens it filterable, so a prompt from this
morning is found by typing a word of it rather than by pressing `shift+↑`
fourteen times.

## Non-goals

- Per-row history. One history serves the workspace, whichever row a prompt was
  aimed at.
- Restoring a recalled prompt's pasted images or saved-prompt chips. History is
  text.
- History for the New Session form's prompt, a focused session's input, or the
  Agent Surface composer. Only the quick bar.
- Editing or deleting individual entries, pinning one, or naming one. A prompt
  worth keeping by name is already a Saved Prompt (`ctrl+o`).
- Syncing history between machines or along an SSH connection. The history is
  the manager's own store on the machine the manager runs on.

## Solution

A **Prompt History** records every quick prompt the owner finishes with: one
that is sent, and one the bar closes on that was never sent. It is one history
for the workspace, kept in `state.db`, so it survives a restart and the CLI and
the MCP server read the same rows as the TUI.

In the bar:

- The facts line carries a history chip at its right end, after the worktree
  fact: `⟲ history 7`. It is clickable. With no history recorded the chip is not
  drawn.
- `shift+↑` recalls the newest entry into the prompt, replacing whatever is
  there, caret at the end. Again walks older; at the oldest entry it stops and
  the bar reports nothing — there is no wrap.
- `shift+↓` walks back toward the newest. One step past the newest entry
  restores the draft that was in the prompt when the walk started, exactly as it
  was.
- While a walk is in progress the chip reads `⟲ history 2/7 · closed 14m ago,
  never sent` — the position, the entry's age, and whether it was sent. At the
  scratch end it reads `⟲ history 7 · your draft`.
- Typing in a recalled entry edits it like any other prompt text and does not
  end the walk: `shift+↑` from there steps on from the same position.
- `ctrl+p`, or a click on the chip, opens the history as a filterable list above
  the prompt, the way `ctrl+o` opens Saved Prompts. Each row is the entry's age
  and origin (`↵ sent`, `✕ closed`) and the prompt on one line with its runs of
  whitespace collapsed. Typing filters over the whole prompt text, `↑↓` picks,
  `↵` recalls the picked entry into the prompt, a click on a row does the same,
  and `esc` goes back to the prompt with the draft untouched.

What is recorded, and what is not:

- The text recorded is the message as it would be delivered: image tokens and
  saved-prompt chips resolved, so an entry is self-contained plain text.
- A prompt identical to the newest entry moves nothing — no duplicate row, no
  reordering.
- An empty prompt records nothing, so closing the bar on nothing is not an
  entry.
- The newest 50 entries are kept. The 51st write drops the oldest.
- A spawn's prompt is recorded the same way a send's is: what the owner typed is
  what is remembered, whether it went to a session or started one.

## Design

[quick-prompt-history-v1](https://claude.ai/artifact/8DSHa7tSWzKCEyZ4pjSdxo#page-quick-prompt-history-v1)
on the design canvas. Six full-screen frames read left to right — the bar as it
opens, `shift+↑` once, `shift+↑` onto a prompt that was never sent, `shift+↓`
back to the owner's own draft, the list open on the whole history, and the list
filtered — with one close-up below them for the chip's states, the recalled
prompt and a list row.

## User stories

1. As the owner, I want `shift+↑` in the quick bar to bring back the prompt I
   last typed, so that I can send it again without retyping it.
2. As the owner, I want `shift+↑` pressed repeatedly to walk further back
   through my earlier prompts, so that I can reach one from an hour ago.
3. As the owner, I want a prompt I abandoned when the bar closed to be in that
   history, so that a stray click does not cost me the line I was writing.
4. As the owner, I want a prompt I already sent to be in that history, so that I
   can send a variation of it to another session.
5. As the owner, I want `shift+↓` to walk back toward the present, so that
   over-stepping is not a dead end.
6. As the owner, I want the draft I was typing to come back when I step past the
   newest entry, so that browsing the history never destroys unsent work.
7. As the owner, I want the history to survive quitting and reopening the
   manager, so that yesterday's prompt is still there this morning.
8. As the owner, I want one history across every row, so that a prompt I wrote
   for one session can be recalled while another is selected.
9. As the owner, I want to know where in the history I am, so that I can tell a
   long walk from a short one.
10. As the owner, I want to see whether a recalled entry was sent or abandoned,
    so that I do not send something twice by accident.
11. As the owner, I want `ctrl+p` to open the whole history as a list, so that I
    can reach an old prompt without pressing `shift+↑` repeatedly.
12. As the owner, I want to filter that list by typing a word of the prompt, so
    that I can find a prompt by what it says.
13. As the owner, I want a click on the history chip to open the same list, and a
    click on a row to recall it, so that the feature is reachable with the mouse.
14. As the owner, I want the footer and the `?` key map to name the history keys,
    so that I can discover them without reading the source.
15. As the owner, I want consecutive identical prompts collapsed, so that sending
    the same line twice does not fill the history with it.
16. As the owner, I want a recalled entry to be plain text, so that nothing
    references an image file that no longer exists.
17. As the owner running a basic-glyph or limited-colour terminal, I want the
    origin of an entry spelled as a word as well as a glyph, so that I can read
    the list.
18. As the owner, I want the history bounded, so that `state.db` does not grow
    without limit.
19. As a shell user, I want `agent-manager` to read the same history the TUI
    does, so that the store stays one source of truth.

## Implementation decisions

**Store.** A new `prompt_history` table: a monotonic id, the prompt text, the
origin (sent or closed), and the moment it was recorded. The migration is a new
append-only entry in `internal/store`'s migrations slice. Two operations:

- Record one entry. The newest-row comparison, the insert and the trim to 50 are
  one statement batch in the store, not logic in the UI, so a concurrent writer
  cannot produce a duplicate or a 51st row.
- Read the history, newest first.

The quick bar is not the only writer this table will ever have, so the API names
a prompt history, not a quick-bar history.

**The walk.** A `History` value in `internal/ui/quick` holds the loaded rows, the
walk position and the scratch draft. It is pure: a step takes a delta and returns
the text to put in the prompt and the chip's label, with no store and no tea
dependency. The position is `-1` for "on the scratch draft" and `0..n-1` for an
entry, so stepping is arithmetic with clamped ends.

**Loading.** The rows are read off the update path the way the Saved Prompts
catalog is: the bar's first `shift+↑` (or `ctrl+p`, or a chip click) returns a
`Request` asking the root for the read, the root issues a command through
`internal/ui/settings/persist`, and the answer reaches the bar that asked by its
composer generation. A read still in flight shows the chip as loading and the
step applies when the rows land.

**Recording.** `spawn.Prompt` gains two methods: one to read the message as the
history records it, and one to replace the prompt's whole text with a recalled
entry (clearing the saved-prompt chips, since the recalled text already carries
their words). The write itself is a request on the ordered effect lane, like
every other store write here, raised from two places: the send and spawn path
that already records a quick send, and the bar's close path, which today only
releases the prompt's images.

**The list.** A `HistoryList` in `internal/ui/quick`, modelled on
`spawn.SavedList` and reusing `spawn.Styles`, `presentation.Lines` and the same
hint shape, but filtering over the whole prompt text and recalling the picked
entry rather than inserting a chip. If it turns out line-for-line identical to
`SavedList` apart from those two behaviours, the shared part is lifted into one
type rather than copied.

**Keys and hits.** `shift+↑`/`shift+↓` and `ctrl+p` join the bar's key switch
ahead of the fall-through to typing, and `ctrl+p` is free on every table. A new
hit action covers the chip, and the list's rows reuse the existing entry-hit
shape. The bar's legend gains the history keys, and the help catalog gains the
same rows, so the `?` card and the footer agree.

**Not configurable.** The cap of 50 and the collapse of consecutive duplicates
are constants in code, not Settings rows: neither is a value the owner was asked
to choose, and a maintained value a user can set is a value that stops receiving
fixes.

## Testing decisions

The behaviour to test is external: what the bar shows and what the store holds
after a sequence of keys. Three seams, highest first:

- **The root, driven by keys** — `internal/ui/quick_adapter_history_test.go`,
  alongside the existing `quick_adapter_test.go`, which already builds a `Model`
  with a temp store and sends `tea.KeyMsg`s into the open bar. This is where the
  flow is proved: open, `shift+↑`, `shift+↑`, `shift+↓` twice, the draft back;
  `ctrl+p`, filter, `↵`; a close recording an unsent draft; a send recording the
  sent one; the chip's label at each stop; and the mouse path, a click on the
  chip and a click on a row, through the existing hit-testing helper.
- **The store** — `internal/store/prompt_history_test.go`, on a real temp
  SQLite store like its neighbours: order, the consecutive-duplicate collapse,
  the trim at 50, and a migration applied over a database created before it.
- **The walk** — `internal/ui/quick/history_test.go`, a table over step
  sequences including both ends and the scratch slot. Pure, no tmux, no store.

The view is covered where the bar's view already is (`internal/ui/quick/bar_test.go`
and its saved-list sibling): the chip's presence, its label per state, and the
list's rows at a narrow width and in basic glyphs.

Beyond the suite, the flow is verified against a real session the way
[AGENTS.md](../../AGENTS.md) requires — a built binary under a throwaway `HOME`
on its own socket, driven with `send-keys` and raw SGR mouse bytes, and the
frames read back.

## Open questions

- Whether the Saved Prompts list and the history list end up as one type. The
  Ticket that writes the second one decides, from what the code looks like then.
- Whether a prompt sent to a remote group over an SSH connection should be
  recorded in the local history. It is, under this Spec, because the history is
  what the owner typed on this machine; if that turns out to be noise, dropping
  it is a one-line change.
