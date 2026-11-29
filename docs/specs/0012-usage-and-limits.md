# Spec 0012: Usage and limits in the rail

Status: accepted (2026-11-29). Vocabulary: [GLOSSARY.md](../../GLOSSARY.md). Design:
[usage-and-limits-v1](https://claude.ai/artifact/8DSHa7tSWzKCEyZ4pjSdxo#page-usage-and-limits-v1).
Decision record: [ADR 0010](../adr/0010-claude-session-tokens-read-from-the-transcript.md).

## Goal

When the owner runs a fleet of sessions, work usually stops at a usage limit rather than at a bug.
The manager shows how much of each Claude Login's Usage Windows is used and when each one resets.
The owner can see that in the session list without opening a CLI's `/usage` screen. The owner runs
two Claude Logins, one per environment profile, and the manager counts each one on its own.

Next to the limits, the manager shows what the work costs: tokens and the CLI's own estimated cost
per Claude session, plus totals per Login for Claude and OpenCode. The README's "Not here yet: cost
tracking" then describes something that exists.

## Non-goals

- **Limits for any CLI except Claude.** Codex, Hermes and the 11 other built-in CLIs read
  `not supported` for limits. Only Claude, Codex and Hermes document a machine-readable limits
  interface, and the owner uses Claude and OpenCode, so Claude alone is in scope. OpenCode has no
  documented limits interface. This is the owner's explicit exception under the
  [tool coverage policy](../../REVIEW.md#tool-coverage). Adding Codex (`account/rateLimits/read`)
  or Hermes (`hermes usage --json`) later is one adapter each.
- **Undocumented usage endpoints.** No OAuth usage endpoint, no vendor billing API and no
  credentials read from a CLI's auth file. The one undocumented source is Claude's transcript, for
  session tokens only (ADR 0010).
- **A price table.** Every cost shown is the CLI's own figure, marked `≈`. There is no currency
  conversion and no estimate the manager computes itself.
- **Logging in and switching accounts.** Environment profiles already launch a CLI under its own
  `CLAUDE_CONFIG_DIR`, so they are the switching mechanism. The manager builds no login flow, holds
  no credentials and touches no keychain.
- **Fractory Runs.** They spend the same Logins, but Fractory records no usage on the Run record,
  and the manager never shells out to Fractory on a poll. A follow-up Ticket in `frattezi/fractory`
  records it, and the manager reads it in a later Spec.
- **SSH connections.** Usage on a remote machine is not shown.
- **Per-session figures for OpenCode.** No documented OpenCode command gives one session's tokens
  or cost, so OpenCode rows carry no usage facts. OpenCode appears in the totals only.
- **An MCP tool.** Agents do not read usage in this Spec.

## Solution

**Two foldable sections at the bottom of the rail.** The rail foot holds two sections:

- **AI usage:** the new section.
- **Computer usage:** the existing cpu, mem, swap, disk and net meters.

Each section has a header row. The header shows `▾` while open and `▸` while folded, then its
title. A folded header shows a one-line rollup on the same row:

- AI usage: the Login closest to its limit, such as `claude@work 64% ↻14:20`.
- Computer usage: `cpu 24% · mem 87%`.

`↵` on a header folds or unfolds its section, and so does a click on the header. The footer and the
`?` key map name `↵ fold`. Fold state is remembered across launches, the way a group's is. Folding
frees the rows for the list above.

**AI usage, open.** One block per Login with a Reading:

- **Label:** `claude@work`. A CLI started under no profile shows as `claude`.
- **Windows:** one gauge per Usage Window the CLI reported. Each gauge is the design system's Gauge
  (ten cells, the number beside it, the fill colour as the verdict), labelled with the window's
  length as the CLI gave it, followed by the reset time (`↻14:20`, or `↻Thu` when the reset is more
  than a day away).
- **Today's cost:** `today ≈$9.80`.
- **OpenCode:** shows `limits not supported` and its `today ≈$` total.

Gauge colours:

| Used | Fill |
| --- | --- |
| Under 80% | normal |
| 80% to 99% | the waiting colour |
| 100% | the errored colour |

A Reading taken while no session of that Login is running ages in place. It is drawn muted with its
age (`20% · 40m ago`) and is never refreshed by guessing.

**Rows.** A Claude session row gains two trailing facts:

- Its cost and tokens (`≈$1.24 · 182k`).
- While its Login is at 80% or more in any window, `⚑ 92%` in the waiting colour.

A Login at 100% shows `⚑ 100%` in the errored colour. The row is already errored by the existing
`limit_line` rule. A narrow terminal drops the facts before it drops the state, as the row law says.
OpenCode rows and every other CLI's rows are unchanged.

**The usage card.** `u` in the list, or a click on the AI usage section, opens a card:

- A window stepper: `◂ 24h ▸`, then 7d, 30d and all.
- Every Login, with its Usage Windows, its token total and its `≈$` total.
- A line saying what the totals cover: Claude totals are the sessions this manager ran, OpenCode
  totals are OpenCode's own, and costs are the CLI's estimate.

The foot names its keys, and every control answers the mouse.

**Settings.** One new row, **usage meters**, on by default. Off hides the AI usage section, the row
facts and the `u` card. It works like **computer stats** hides Computer usage. `agent-manager
settings` reads and writes it.

**Shell.** `agent-manager usage` prints every Login's latest Reading and the totals.
`agent-manager usage --json` prints the same data as JSON.

## User stories

1. As the owner, I want each Claude Login's Usage Windows in the rail foot, so that I see which
   Login is near its limit without opening a CLI.
2. As the owner, I want the reset time beside each window, so that I know when a limited Login
   frees up.
3. As the owner with two Claude Logins, I want each counted on its own, so that a busy work Login
   does not hide a free personal one.
4. As the owner, I want a session row marked once its Login passes 80%, so that I can move work
   before it stops.
5. As the owner, I want a Reading from a Login with no running session to show its age, so that
   I never mistake an old number for a live one.
6. As the owner, I want each Claude session's tokens and estimated cost on its row, so that I see
   what a piece of work costs while it runs.
7. As the owner, I want today's cost per Login in the foot, so that the day's spend is always in
   view.
8. As the owner, I want a card that steps through 24h, 7d, 30d and all, so that I can see spend
   over longer periods.
9. As the owner, I want OpenCode's totals beside Claude's, so that one place shows what both CLIs
   cost.
10. As the owner, I want every cost marked as an estimate, so that I never read it as a bill.
11. As the owner, I want CLIs without a documented interface to say `not supported`, so that a
    blank never looks like zero.
12. As the owner, I want to fold AI usage and Computer usage separately, so that I give the rows
    to the list when I do not need the meters.
13. As the owner, I want a folded section to keep a one-line rollup, so that folding never hides a
    Login at its limit.
14. As the owner, I want fold state remembered, so that the rail opens the way I left it.
15. As the owner, I want to turn usage meters off in Settings, so that the feature costs nothing
    when I do not want it.
16. As the owner, I want my own Claude statusline to keep working, so that the manager's wiring is
    invisible to me.
17. As the owner, I want `agent-manager usage --json`, so that a script can read the same numbers.
18. As a mouse user, I want to fold a section, open the card and step its window by clicking, so
    that nothing needs the keyboard.
19. As the owner on a limited-colour terminal or under plain glyphs, I want gauges and marks to
    carry their meaning in text and shape, so that colour is never the only signal.

## Implementation decisions

- **Login.** A Login is identified by the tool plus the session's environment profile name, with
  none for no profile. The manager reads no email or account identity, so two profiles signed in
  as the same account count twice.
- **Claude limits and cost: the statusline.** The settings file the hooks package already generates
  for each Claude launch gains a `statusLine` whose command is the manager's own binary. That
  command:
  1. Reads the documented statusline input.
  2. Records `rate_limits` (every window present, with `used_percentage` and `resets_at`) and
     `cost.total_cost_usd` for that session.
  3. Runs the owner's own `statusLine` command with the same input and prints what it prints. The
     owner's command is resolved from Claude's documented settings files, in Claude's documented
     precedence. With no command of the owner's, it prints nothing.

  The statusline input documents `rate_limits` only for subscription plans and only after the first
  response, so an absent window is simply absent. Windows are never assumed.
- **Claude session tokens: the transcript** (ADR 0010). The parser sums `message.usage` once per
  message id. A transcript that cannot be read leaves tokens unknown, never zero.
- **OpenCode totals.** `opencode stats --json --days N` runs under the Login's environment profile:
  `--days 0` for today, then the card's windows. It runs as a command off the update path, with
  the effect-lane timing the model catalogs already use, and its result is cached. The figures
  used are the documented top-level `tokens` and `cost`.
- **Storage.** A new append-only migration adds Readings: Login, window length, used share, reset
  time and when it was read. It also adds per-session usage: session, Login, tokens, cost and when
  it was read. The manager, the CLI and the MCP server read the same `state.db`.
- **Polling.** Statusline writes land in the store through the existing hooks path, and the rail
  reads them on its normal poll. Nothing blocks `Update`.
- **Capability.** The Claude statusline fields need a minimum Claude release. That release becomes
  Claude's `minimum_version` if it is newer than the current one. A source that fails says why in
  the card (`unavailable (<reason>)`).
- **UI packages.** A new `internal/ui/usage` package owns the card and the AI usage section. The
  foot's two foldable sections live in the rail foot that already draws the meters. The fold state
  is stored like a group's fold. The new package's name is added to
  `tools/architecture/check-file-names`.
- **Keys.** `u` in the list opens the card; `u` is bound today only inside the messages panel and
  Review. `↵` on a foot section header folds it.
- **Settings.** A `usage_meters` key in `ui.SettingSpecs` takes on and off, with on as the default.
- **README and docs.** The README's "Not here yet: cost tracking" line is replaced with a
  description of the feature. `docs/usage.md` gains a Usage section.

## Testing decisions

A good test drives the manager from the outside and reads what the owner would see: a frame, a
footer, `usage --json`. It never asserts on internal structs.

- **Main seam: the frame.** The existing frame integration tests seed the store with Readings and
  session usage, then assert on the rendered rail foot, rows, card and footer. They cover:
  - both sections open and folded;
  - the 80% and 100% marks;
  - an aging Reading;
  - `not supported`;
  - plain glyphs;
  - a narrow width;
  - mouse clicks, through the surface mouse test.
- **Source parsers.** Each source is tested on its own:
  - statusline input, with fixtures copied field for field from Claude's statusline docs, including
    a payload with no `rate_limits`;
  - the transcript, with a fixture shaped like Fractory's `tests/fixtures/tokens/transcript.jsonl`;
  - `opencode stats --json`, with a fixture of the documented top-level shape.
- **Statusline pass-through.** A test runs the manager's statusline command with an owner command
  configured, and checks that the owner's output comes back unchanged and the Reading lands in the
  store.
- **Shell.** `agent-manager usage --json` is tested against a seeded store.
- **Acceptance evidence.** The green suite is not the evidence. The evidence comes from a built
  binary run under a throwaway `HOME` on its own socket, with the owner's two real Claude Logins
  under two environment profiles and a real OpenCode session. The PR shows frames captured from it:
  - both sections open, then folded;
  - a session row's cost and tokens;
  - a Login past 80%, if one is reached, or else the fixture-driven frame test standing in for it;
  - an aging Reading after the session ends;
  - OpenCode's `limits not supported` with its total;
  - the card stepping through its windows;
  - plain glyphs;
  - the same over SSH.

## Assumed decisions

These were taken during grilling without being put to the owner. The owner can veto any of them at
the Spec Gate.

- The 80% and 100% thresholds are defaults in code, not settings.
- Windows are labelled from the CLI's own durations. There is no hardcoded 5h/7d list.
- Claude totals over a window are the sum of the sessions this manager recorded, and the card says
  so.
- `u` opens the card, and `↵` or a click on a header folds a section.
- Fold state is remembered, as a group's is.
- The **usage meters** row is on by default.
- `agent-manager usage [--json]` reads from the shell. There is no MCP tool.
- SSH connections show no usage.
- Every cost is shown in USD as the CLI reports it, prefixed `≈`.

## Open questions

- Whether Claude's 7-day window per model (reported by its `/usage` screen) ever reaches the
  statusline input. If it does, it shows as one more window with no change to this Spec.
- The follow-up `frattezi/fractory` Ticket that records usage on the Run record is written after
  this Spec is accepted.
