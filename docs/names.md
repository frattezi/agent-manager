# Names

Three names are in use, and they mean three different things.

| Name | What it is |
| --- | --- |
| **Fractory** | The factory. It raises **Runs** for **Tickets**, each on a branch of its own. CLI `fractory`, its own repository, [frattezi/fractory](https://github.com/frattezi/fractory). |
| **Fractory Manager** | This product (this fork). It owns the screen and the Sessions, and shows Runs, Overviews and Automations from files Fractory writes. It never executes a Run. |
| **The binary** | The executable you type. Its name depends on how it was installed; see below. |

## What still says `agent-manager`

Upstream's name is `agent-manager` (`wainmann/agent-manager`). In this repository the
Go module, the subcommands (`agent-manager spawn`, `agent-manager settings`, ...), the
environment variables, the config directory, the tmux socket (`-L agentmgr`), the MCP
server and the docs all say `agent-manager`. Nothing was renamed. "The binary is still
`agent-manager`" is true of a build that comes out of `make build`, a release download
or a package manager; it is not true of every installed copy.

## What the installed binary is called

A build installed through `.fractory.json`'s `rebuild` list carries whatever name that
list gives it. On the owner's machine the list installs this fork's build as
`~/.local/bin/fractory-manager`. A separate `~/.local/bin/agent-manager` there is a
different, older build, and a subcommand run against it may not exist or may behave
as it did before this fork's changes.

A rebuild or a rollback, from the card or from a shell, replaces the binary it is
running as and every executable the `rebuild_install_paths` setting names, so the
copies under other names stay on the same build (see
[docs/usage.md](usage.md#other-copies-on-your-path)). A copy left out of that setting
still goes stale.

## Which installed binary is current

Do not guess from the name. Check:

```bash
type -a agent-manager fractory-manager     # every copy on PATH, in lookup order
fractory-manager --version                 # prints "agent-manager <version>"
agent-manager --version
```

The fork's `rebuild` stamps its version with a `-fractory` suffix (see `VERSION=` in
`.fractory.json`). A copy whose version lacks it, or is older, is stale. The
program name in the `--version` output is always `agent-manager`, so read the version,
not the name. When in doubt, build and run from the checkout: `go run .` or `make build`.

When you tell someone to run a command, name the binary you verified, not the one the
docs say.
