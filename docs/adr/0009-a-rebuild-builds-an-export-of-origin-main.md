# 9. A Rebuild builds an export of origin/main, never the owner's checkout

Date: 2026-11-29

## Status

Accepted.

## Context

`agent-manager rebuild` builds the directory named by the `rebuild_checkout`
setting, exactly as it stands: no fetch, no checkout, no branch change, and a
dirty tree is built dirty. That is the right behaviour for a command typed in a
shell, where the person running it can see what is in the tree.

The Rebuild offered from inside the manager is not that. It is one keystroke
from the list, it means "give me the build my fork's main branch produces", and
it runs while several sessions are working in the same checkout — each on its
own branch or worktree, most with uncommitted changes. Any mechanism that
reaches into that checkout to produce a build of `main` is reaching into other
agents' work:

- `git checkout main` or a stash is repo-wide across worktrees, so it lands on
  someone else's branch. `AGENTS.md` already records a lost-work incident from
  exactly this.
- `git worktree add --detach` does not touch the working tree, but it writes
  into the shared `.git`, and a build the owner cancels or a process that dies
  leaves a registered worktree behind for someone else to prune.

A build also must not become a second definition of how this binary is built:
the stamp, the `go build` invocation, the archive of the outgoing build and the
Windows swap are all in `internal/rebuild` already, and a parallel path would
drift from them.

## Decision

A Rebuild fetches `origin/main` in the configured checkout, exports that commit
to a temporary directory and builds there.

The fetch is the only write into the shared repository, and it is additive:
`git fetch origin main` moves no branch, touches no index and no working tree.
Every session in that checkout wants the ref fresh anyway.

The export is `git archive origin/main`, read with Go's own `archive/tar` into a
temporary directory that is removed when the build ends, however it ends.
Nothing is registered in `.git`, so there is nothing to prune and a crash leaves
only a temporary directory. The version stamp is read in the real checkout, with
`describe --tags --always --long` against that commit — no `--dirty`, which
means nothing for an export.

Everything after the export is the existing `internal/rebuild` path, unchanged:
the same `go build`, the same proof that the new binary runs, the same archive
of the outgoing build, the same install and the same Windows swap. The restart
is the self-update path that already exists, so `main` execs the new binary
after the program exits and the tmux sessions, which live on their own socket,
are untouched.

The working tree stays reachable: the confirm card offers it on one key, and the
CLI keeps building it by default, with `--main` opting into this path. No
existing command changes what it builds.

## Consequences

A Rebuild cannot disturb a checkout that several agents are working in, which is
the condition this feature actually runs under. It builds a commit, so what it
installs is reproducible from a sha, and the stamp says which one.

The cost is that the button cannot build uncommitted work. That is deliberate —
the whole point is the fork's main — and it is why the escape hatch exists.

An export is a copy, so a Rebuild does not share the checkout's build cache
directory layout; the Go build cache itself is per user, so the second build of
a commit is still fast, but the first build after a dependency change pays full
price where a worktree build would not have. That is accepted in exchange for
writing nothing into the shared repository.

The fetch needs the network. Offline, the last fetched `origin/main` is offered
with its age and commit, because a stale build is still a build as long as the
card says which commit it is.
