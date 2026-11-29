# Spec 0013: Pull Requests in the rail

Status: accepted (2026-11-29). Vocabulary: [GLOSSARY.md](../../GLOSSARY.md).

## Goal

The owner's open pull requests, and the ones waiting on their review, exist only on GitHub.
To learn whether a check failed, whether a reviewer asked for changes, or whether a review is
waiting on them, the owner leaves the manager, and then copies a link into a Session by hand to
get an agent working on it. That chore multiplies by every Project and every running Session.

The owner wants their Followed Pull Requests where they already are: a **Pull Requests** section
in the rail, a first-class section beside Sessions, Runs, Automations and Bots, listing each
Project's Followed Pull Requests as a tree with their status at a glance. From any of them, one
key opens an agent on that pull request with one of the owner's own Saved Prompts, such as one
that addresses review comments or one that reviews someone else's change. The view itself is
plain Go computed from files on disk; agents only do the work the owner starts from it.

Design: [`pull-requests-v1`](https://claude.ai/artifact/8DSHa7tSWzKCEyZ4pjSdxo#page-pull-requests-v1)
on the design canvas. The frames are the agreed views; this Spec does not restate them.

## Non-goals

- **The manager calling the forge.** Refused by
  [ADR 0005](../adr/0005-run-titles-recovered-from-branch-slugs.md) and Spec 0006: no network
  call behind a row. The manager reads the Pull Request Snapshot.
- **The writer of the Pull Request Snapshot.** Fractory fetches and writes it; that is a sibling
  Spec in `frattezi/fractory`, whose zod schema merges first. This Spec states what the manager
  needs from it and behaves without it.
- **Sending CI logs or review comments into a running Session.** The Goal this Spec replaces.
  Addressing feedback is the job of the Saved Prompt the owner starts from a row.
- **Fractory's own follow-up loop for Runs.** Its gaps (inline review threads unseen, the review
  comment fetch passing a GraphQL id to a REST endpoint, CI and comments never in one prompt) are
  Tickets in `frattezi/fractory`.
- **Acting on GitHub.** No merge, approve, comment, resolve or close from the manager. Hiding a
  pull request is local and never reaches the forge.
- **Following a pull request by hand.** The followed set is automatic; the owner can only hide.
- **Forges other than GitHub**, and pull requests of Sessions on an SSH connection host.
- **An Overview for the section header.** A later Spec, following Spec 0009.
- **Built-in agent actions naming a skill.** No skill name is written into the code.

## Solution

**Where.** A top-level rail section, **Pull Requests**, between Runs and Automations, at the same
level and in the same header style as every other section. Under it, one fold per Project; under
each Project, its Followed Pull Requests; under each pull request, the Sessions and Runs whose
branch is that pull request's head branch. Those Sessions and Runs also stay in their own
sections. The section is hidden when no Project has a snapshot or a Followed Pull Request.

**What is followed.** Every open pull request in a Project the factory manages that the owner
authored (a Run's pull request included) or whose review was requested from the owner. The
snapshot decides membership; the manager never widens or narrows it except by hiding.

**A row.** One mark, the pull request number, the title, and the author when it is not the
owner. The mark is the most urgent state, in this order: failing checks, merge conflict, needs
you, checks running, ready, quiet. **Needs you** is a review requested from the owner, changes
requested on the owner's pull request, or the owner's own draft review still pending. Each mark
has an advanced and a basic glyph and reuses the existing state colours; the key map lists them.

**A collapsed Project** carries a count per mark, as a collapsed group does. A Project whose
snapshot was never written says its pull requests are unknown, never that there are none. A
snapshot older than three of Fractory's ticks is stale: the Project row says how old, and its rows
dim.

**Detail.** Selecting a pull request fills the content pane with its Project, head and base
branches, URL, every failing check by name, review decision, unresolved and outdated thread
counts, merge and draft state, the Sessions and Runs on its branch, and the snapshot's age.
Selecting a Project shows a table of its pull requests.

**Opening an agent.** On a pull request row, `space` (or the row's menu, or a click) opens a card:
the Saved Prompts that contain `{pr}`, with the tool, place, group and name, and the prompt the
agent will start on with `{pr}` replaced by the pull request URL. Sending it spawns a Session:
for the owner's own pull request, in a worktree on its head branch; for someone else's, in the
Project's directory with no worktree. The name defaults to `pr-<number>-<prompt name>`. The new
Session appears under the pull request at once. With no Saved Prompt containing `{pr}`, the card
says so and names where to add one.

**Other keys on a pull request row.** `o` opens the URL in the browser, `y` copies it, `a` hides
the pull request, `u` shows a hidden one again, and `t` toggles the hidden view with a badge the
way the archived view does. Each is also on the row's menu and right-click; the footer and `?`
name them. `↵`, a click on the fold and `←→` fold and step as on any group.

## User stories

1. As the owner, I want a Pull Requests section in the rail at the same level as Runs, so that pull requests read as their own kind of work and not as part of a Run.
2. As the owner, I want my Followed Pull Requests grouped by Project, so that I see where each Project stands.
3. As the owner, I want my own open pull requests followed without configuring anything, so that nothing I opened goes unseen.
4. As the owner, I want pull requests that request my review followed too, so that reviews waiting on me surface where I work.
5. As the owner, I want a Run's pull request to appear like any other of mine, so that factory work and my own work are in one place.
6. As the owner, I want one mark per pull request showing its most urgent state, so that a glance down the rail tells me which needs me.
7. As the owner, I want failing checks to win over every other state, so that a red pull request is never shown as merely waiting.
8. As the owner, I want a collapsed Project to count its pull requests per mark, so that a fold still tells me whether anything needs me.
9. As the owner, I want a selected pull request's detail to name every failing check, so that I know what broke before I open anything.
10. As the owner, I want the detail to show unresolved and outdated thread counts and the review decision, so that I know whether feedback is waiting.
11. As the owner, I want the snapshot's age shown, so that I never mistake an old reading for the truth.
12. As the owner, I want a Project with no snapshot to say its pull requests are unknown, so that I never read "none" when the factory simply has not looked.
13. As the owner, I want a stale snapshot dimmed and labelled, so that I trust what is fresh and doubt what is not.
14. As the owner, I want the Sessions and Runs working on a pull request's branch shown under it, so that I see who is already on it before starting another.
15. As the owner, I want one key to open an agent on a pull request with a Saved Prompt, so that I stop pasting links into Sessions.
16. As the owner, I want only Saved Prompts containing `{pr}` offered, with the URL filled in and shown before I send, so that I know exactly what the agent starts on.
17. As the owner, I want my own pull request's agent in a worktree on its head branch, so that it can change code without touching another checkout.
18. As the owner, I want a review agent on someone else's pull request to start in the Project's directory with no worktree, so that reading a change creates nothing to clean up.
19. As the owner, I want the new Session named after the pull request and the prompt, so that I can find it later.
20. As the owner, I want the new Session to appear under its pull request at once, so that I see the start took.
21. As the owner, I want to open a pull request in my browser and copy its URL from the row, so that GitHub is one key away when I need it.
22. As the owner, I want to hide a pull request and see hidden ones in their own view, so that one I do not care about stops taking rows without being lost.
23. As the owner, I want hiding to stay on my machine, so that nothing reaches GitHub from a tidy-up.
24. As the owner, I want every action reachable by key and by mouse, and named in the footer and `?`, so that the section works however I drive the manager.
25. As the owner, I want the section to work with every CLI the manager supports, so that the agent I open is my choice and not the feature's.
26. As the owner, I want the section to keep working offline, so that the rail never waits on the network.

## Implementation decisions

- **A new rail section, its own child package.** The Pull Requests section follows the Runs
  section's shape: a reader of files under `$FRACTORY_HOME`, a pure merge into the rows the rail
  draws, and an adapter in the root that binds it. The package adds its name to the architecture
  file-name check. It never imports the root.
- **The Pull Request Snapshot is read, never written.** Its path and shape are those of the zod
  schema merged in `frattezi/fractory`; the manager's decoder and its fixtures copy that schema's
  field names. The frames' `$FRACTORY_HOME/prs/<project>.json` is a placeholder until the schema
  names the path. Optional fields stay optional. The manager needs, per Project: the instant taken
  and the tick interval (for staleness), and per pull request: URL, number, title, author, whether
  the owner is the author or a requested reviewer, head and base branch, draft, mergeable state,
  check rollup with the failing checks' names, review decision, unresolved and outdated thread
  counts, and whether the owner has a pending draft review. A field the schema lacks becomes a
  Ticket in `frattezi/fractory`, merged first.
- **The mark is one pure function** from a pull request's fields to the most urgent state, in the
  order the Solution gives, with a table test.
- **Children under a pull request** are matched by branch: a Session whose resolved worktree
  branch, or a Run whose record `branch`, equals the head branch in that Project.
- **Hidden pull requests** are stored in `state.db` by URL, through a new entry at the end of the
  migrations slice, written so re-running it is harmless. A hidden pull request that is no longer
  in any snapshot is dropped from the store on load.
- **Saved Prompts gain one placeholder.** `{pr}` in a Saved Prompt's text is replaced by the pull
  request URL when the prompt is started from a pull request row. Every other path that uses a
  Saved Prompt is unchanged, and the literal text stays as written there.
- **Spawning reuses the existing spawn path**, worktree flag and base resolution included; a
  worktree on an existing head branch checks that branch out rather than creating `am/<name>`.
  It goes through the effect lane; `Update` never blocks.
- **Keys are row-scoped**, as Automation rows reuse keys: `space`, `o`, `y`, `a`, `u`, `t` act
  on Pull Requests rows only and take no key from the global list. Opening a URL and copying use
  the manager's existing browser and clipboard paths, which cover every platform, WSL2 and SSH.
- **No ADR.** The data source applies ADR 0005; the Saved Prompt actions are reversible.

## Testing decisions

A good test drives the manager's external behaviour: files on disk in, rows, detail, cards and
spawn requests out. Never the decoder's own struct shape.

- **The highest seam, and the main one:** the root model, as `runs_adapter_test` does it. A temp
  `$FRACTORY_HOME` holding snapshot fixtures copied from the zod schema, a store, and key and
  mouse input; assert the section's rows and marks, the detail pane, the card's prompt with `{pr}`
  expanded, the spawn request (worktree on the head branch for an owned pull request, none for a
  review), hiding and the hidden view, and the unknown and stale states.
- **Pure functions with table tests:** the mark order and the staleness rule.
- **The migration:** a test that runs it twice on an upgraded database.
- **Real sessions, required before the PR says it works:** a throwaway private repository under
  `frattezi`, added to Fractory, with an open pull request carrying a failing check and an
  unresolved review thread, and a second pull request requesting the owner's review. Build the
  binary, run it under a throwaway `HOME` on its own socket, read the frames back for each design
  frame, start a Claude Code and a Codex session from the rows with the two Saved Prompts, and
  confirm each pane received the expanded prompt. Delete the repository afterwards.

## Assumed decisions

Taken during grilling without escalation; the owner accepted them by leaving them unvetoed.

- The section sits between Runs and Automations, at the same level as every section.
- The tree is Project, then pull request, then the Sessions and Runs on its branch, shown in both places.
- The row shows mark, number, title, and author when not the owner.
- Mark order: failing, conflict, needs you, running, ready, quiet; basic failing glyph is `X`.
- "Needs you" means review requested, changes requested on the owner's pull request, or a pending draft review of the owner's.
- A snapshot is stale past three ticks; a missing one reads as unknown.
- The card lists only Saved Prompts containing `{pr}`; the name defaults to `pr-<number>-<prompt name>`; the CLI comes from the picker default.
- Hiding is stored in `state.db`, local only, with `t` for the hidden view.
- GitHub only; no SSH connection hosts; no Overview in v1.
- The previous Goal (sending CI and comments into a Session) is dropped; Fractory's loop gaps become Fractory Tickets.

## Open questions

- The snapshot's path and the exact field names wait on the sibling Spec in `frattezi/fractory`.
- Whether the snapshot's review-requested set should agree with what the separate `reviewer` CLI
  tracks is Fractory's call in that sibling Spec.
