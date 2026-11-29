# Spec 0011: Rebuild the manager from inside the app

Status: accepted (2026-11-29). Vocabulary: [GLOSSARY.md](../../GLOSSARY.md).

## Goal

The owner develops this fork while running it. Today, taking a merged change into the manager they
are using means leaving it: quit, run `fractory-manager rebuild` in a shell, start the manager
again. Quitting is cheap — the Sessions keep running on their own tmux socket — but it is three
steps and a lost screen, repeated several times a day, and the command has to be typed somewhere
that is not the manager.

The owner wants a Rebuild from inside the app: one keystroke that builds the fork's main branch,
installs it over the running binary and hands over to it, with the progress on screen while it
happens and the manager back on the new build when it is done. See
[ADR 0009](../adr/0009-a-rebuild-builds-an-export-of-origin-main.md) for why it builds a commit
rather than the checkout, and the artboards `RebuildOptions`, `RebuildConfirm`, `RebuildProgress`
and `RebuildFailed` on the
[design canvas](https://claude.ai/artifact/8DSHa7tSWzKCEyZ4pjSdxo) for the frames.

## Non-goals

- **Rollback from the UI.** `agent-manager rollback` keeps the archive; no row and no key is added
  for it here.
- **Restoring the screen.** The new process is a plain launch. Which Session was focused, the
  scroll position and open surfaces are not carried across — no more than the Update restart
  carries them today.
- **Building anything but the fork's main or the working tree.** No branch picker, no tag, no pull
  request, no remote other than the checkout's `origin`.
- **Gates before the install.** No test run, no `go vet`, no lint. The existing proof that the new
  binary starts is the whole check.
- **A second entry point.** The Settings screen gains no action row; the `rebuild_checkout` row
  stays what it is, a setting.
- **Fetching on a timer.** Nothing fetches on a timer; the chip's count reads only what other
  fetches left in the checkout.
- **Replacing the Update.** An Update installs a published release from GitHub; a Rebuild builds
  the owner's own code. Both end in the same restart, and that is all they share.

## Solution

**The chip.** When `rebuild_checkout` names a directory, the header carries a chip reading the
Rebuild key and the word `rebuild`, filled with the surface colour and padded one cell either side,
the key in accent, set on the left after the wordmark and the version, because the count says how far behind
that version is. When the `origin/main` already in the checkout is ahead of the commit the running binary
was built from, it reads `b rebuild · 3 behind`; the count is a local `git rev-list` on the poll the manager
already runs, never a fetch, and it is absent when level, when there is no `origin/main`, or when the stamp
names no commit. The header shows the release alone (`v0.50.0`, not `v0.50.0-12-g2d1d5a4e`); the confirm card and
the toast keep the full stamp, and `--version` is unchanged. The chip is clickable and the key, `b` by
default, does the same thing from the list; both are named in the `?` key map, and the key is
rebindable like every other. With no checkout set there is no chip and the key does nothing: the
feature is invisible to an install that cannot use it. On a terminal narrow enough that the header
elides its optional parts, the version drops first and the chip stays, the chip being the action and
the version a fact; at the narrowest the chip goes too and the key still works.

**The confirm.** The chip opens a card over the list. It fetches `origin/main` in the configured
checkout and then states what it is about to build: the remote branch and repository, how long ago
the fetch was, the commit with its subject, the version stamp the build will carry, the version
running now and that it will be archived. It says that the build happens in a throwaway export, so
the checkout and every uncommitted change in it are untouched, and that the Sessions keep running.
`↵` starts the Rebuild, `w` builds the configured checkout as it stands instead, and `esc` closes
the card having changed nothing. When the target binary was not produced from that checkout — a
Homebrew, Scoop or release install — the card names what it is about to overwrite, and `↵` still
proceeds.

When the fetch fails, the card says so, names the last fetched `origin/main` with its age and
commit, and offers to build that. It never dead-ends on a failure it can describe.

**The progress.** Starting a Rebuild replaces the card's contents with its phases, in order: fetch,
export, build, check the build runs, archive the outgoing build, install, restart. Each phase shows
the status glyph of its state and, once it has run, how long it took and the fact it produced — the
commit fetched, the directory exported to, the version installed. Under the phases, the last lines
of the build's own output. The frame keeps painting throughout: the rail polls, Sessions change
state, and nothing about the manager is frozen while the build runs. `esc` cancels during fetch,
export and build, and is refused from the install onwards.

**The restart.** A Rebuild that installs sets the restart path the self-update already uses and
quits, so the process execs the new binary. The Sessions are on their own tmux socket and are not
touched. The new launch shows a toast naming the version now running, where it came from and the
version archived, so the hand-over is visible after the screen clears.

**The failure.** A failed phase leaves every later one undone: a build that does not compile
touches neither the binary nor the archive. The card marks the failing phase, shows the decisive
lines of output, and names the log file holding the whole build. `r` runs it again, `o` opens the
log, `esc` dismisses it and leaves the failure as a notice, so it is not lost behind the next frame.

**The CLI.** `agent-manager rebuild` keeps building the configured checkout as it stands. `--main`
opts into the Rebuild the chip performs: fetch, export, build that commit. No existing invocation
changes what it builds.

## User stories

1. As the owner, I want a Rebuild one keystroke from the list, so that taking a merged change does
   not mean leaving the manager.
2. As the owner, I want the chip only when a checkout is configured, so that a normal install is
   not offered a developer's action.
3. As the owner, I want the chip clickable and the key rebindable, so that the Rebuild obeys the
   same keyboard-and-mouse rule as every other action.
4. As the owner, I want the Rebuild to build my fork's main branch, so that what I get is the code
   that was merged, not whatever my tree happens to hold.
5. As the owner running several Sessions in one checkout, I want the Rebuild to write nothing into
   that checkout beyond a fetch, so that no agent's uncommitted work is disturbed.
6. As the owner, I want the commit, its subject and the stamp before the build starts, so that I
   know which main I am about to run.
7. As the owner, I want to see that the running version will be archived, so that I know a rollback
   exists before I replace the binary.
8. As the owner with a local change, I want one key on the confirm card that builds my working tree
   instead, so that trying a change does not send me to a shell.
9. As the owner, offline, I want the option to build the last fetched main with its age stated, so
   that a dead network does not mean no Rebuild.
10. As the owner, I want the phases of the Rebuild on screen as they happen, so that a long build is
    legible rather than a spinner.
11. As the owner, I want the build's own output while it runs, so that a slow or stuck build shows
    where it is.
12. As the owner, I want the manager to keep painting and polling during the build, so that a
    Session needing attention still marks its row.
13. As the owner, I want to cancel a Rebuild before it installs, so that starting one by mistake
    costs nothing.
14. As the owner, I want the cancel refused once the install has begun, so that no half-swapped
    binary is left behind.
15. As the owner, I want the manager to come back on the new build by itself, so that the Rebuild
    ends where I was working instead of at a shell prompt.
16. As the owner, I want my Sessions untouched by the restart, so that a Rebuild costs no agent's
    context.
17. As the owner, I want a toast after the restart naming the new version, its source and the one
    archived, so that I can see the Rebuild took effect.
18. As the owner, I want a failed build to leave the running binary and the archive untouched, so
    that a broken main cannot take the manager down.
19. As the owner, I want the decisive error lines on the card and the whole log in a file it names,
    so that I can fix the build without hunting for its output.
20. As the owner, I want the last few logs kept, so that I can compare a failure with the build
    before it.
21. As the owner, I want to retry from the failure card, so that fixing a compile error and
    building again is one key.
22. As the owner, I want the failure to stay as a notice after I dismiss the card, so that it is not
    lost behind the next frame.
23. As the owner, I want the same source choice from the shell, so that the command and the chip
    never disagree about what they build.
24. As the owner on a narrow terminal, I want the chip to drop with the header's other optional
    parts while the key keeps working, so that a small window loses decoration and not function.
25. As the owner whose binary came from a package manager, I want the card to say what it is about
    to overwrite, so that the Rebuild is not a surprise to Homebrew or Scoop.

## Implementation decisions

**The source is a step of the rebuild package, not a caller's job.** `internal/rebuild` grows a
notion of where the tree to build comes from: the configured checkout as it stands, which is what
`Run` does today, or a commit of a remote branch fetched and exported. The request names which one;
the package performs it. The CLI and the UI both go through `rebuild.Run`, so there is one
definition of what a Rebuild is.

The remote source performs, in order: `git fetch origin main` in the configured checkout;
`git describe --tags --always --long <commit>` for the stamp, with no `--dirty`, which means
nothing for a commit; and `git archive <commit>` read with Go's own `archive/tar` into a temporary
directory removed when the build ends, however it ends. Nothing is registered in `.git` and no
external `tar` or `unzip` is involved, so the mechanism is the same on every platform the matrix
covers. Everything after the export — `go build` with the stamp in `-ldflags`, running the new
binary to prove it starts, the archive, the install and the Windows move-aside swap — is the
existing path, unchanged.

**The phases are the package's report, not the UI's guess.** `Run` already writes a human log to
its `Out`; it gains a structured progress report, one event per phase with its outcome and the fact
it produced, so the card draws what the package did rather than inferring it from text. The CLI
keeps printing the same lines it prints today.

**The work runs on the ordered effect lane.** The UI feature is a package under `internal/ui`,
named in `tools/architecture/check-file-names`, declaring its own effect request; the root binds and
applies it in the effects adapter, as every other lane does. Nothing in it runs on the update path,
so the frame is never late because a build was slow.

**The restart is the existing one.** The feature sets the same restart path the release notice sets
and returns the root's quit, so `main` execs the new binary after the program exits. No second
hand-over mechanism is introduced.

**The toast crosses the restart in `state.db`.** The Rebuild writes a row naming the installed
version, its source and the archived version before the exec; the next launch reads it, shows the
toast and clears it. This is the shape the what's-new version already uses, and it survives a failed
exec without claiming a Rebuild that did not happen.

**The logs are files under the config directory**, timestamped, the newest five kept. The card
names the newest; the CLI's output is unchanged.

**The chip is part of the header's optional pieces**, and the last of them to drop: the header's
elision takes the version before it. The key is an action in the list key table with a default of `b` — `R` is `Restart` and `B`
is `SpawnBot` — and is therefore rebindable and present in the `?` map without special handling.

## Testing decisions

The seam is `rebuild.Steps`, which already exists and already carries the four boundaries a Rebuild
crosses. It grows the fetch and the export, so a test drives a whole Rebuild — the real ordering,
the real refusals, the real failure handling — with no toolchain, no network and no binary to
replace, and asserts what the steps were asked to do and in which order. `internal/cli` already
stubs the same seam through its `rebuildSteps` variable; the UI feature binds it the same way, so
one seam covers the command and the chip.

External behaviour only, at that seam: that a failed build leaves the install and the archive
uncalled; that a cancel before the install stops the work and after it does not; that the export
directory is removed on every path out, including the failures; that the stamp comes from the commit
and not from the working tree; and that a fetch failure produces the offer of the last fetched
commit rather than an error.

The UI is tested as the other surfaces are: drive the `Model`, assert the frames — the chip present
only with a checkout set, absent on a narrow frame while the key still acts, the phases drawn from
the progress report, the failure card naming its log — and assert that an installed Rebuild sets the
restart path and quits. Prior art: the release notice's apply path, which ends in the same restart,
and the Settings adapter's lane tests.

A green suite is not the verification this change needs. Per [AGENTS.md](../../AGENTS.md), the
Rebuild is also run for real before the pull request says it works: build the binary, run it under a
throwaway `HOME` on its own socket with live Sessions in it, press the key, and read the frames back
through to the restart — including a deliberately broken main, to see the failure card and an
untouched binary.

## Open questions

- Whether the progress report should carry the build's output lines as events too, or whether the
  card keeps reading them from the same writer the CLI prints to. Either works; the second is less
  to invent.
- Whether a Rebuild should refuse to start while another one is running in a second manager process
  on the same machine. Two managers installing over one binary is possible and nobody has done it.
- Whether the toast should name the pull request the commit came from, which means reading the
  subject for a number rather than asking the tracker.
