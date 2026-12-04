#!/bin/sh
# Captures the Runs section scenes from the checkout it runs in, on a throwaway HOME and its
# own tmux sockets. Usage: tools/hillclimb/frames-runs.sh <out-dir> <fractory-home-copy>
# The copy needs two Runs under Needs you, two under Failed and three under Running.
set -eu
out=$(mkdir -p "$1" && cd "$1" && pwd)
root=$(mktemp -d /tmp/amhc.XXXXXX)
mkdir -p "$root/home" "$root/sock" "$root/bin"
go build -o "$root/bin/agent-manager" .
export HOME="$root/home" TMUX_TMPDIR="$root/sock" AGENT_MANAGER_CONFIG_DIR="$root/home/cfg" SHELL=/bin/sh
export FRACTORY_HOME="$2"
unset TMUX
shot() { sleep 1; tmux -L outer capture-pane -p -e -t cap > "$out/$1.ansi"; tmux -L outer capture-pane -p -t cap > "$out/$1.txt"; }
down() { n=$1; while [ "$n" -gt 0 ]; do tmux -L outer send-keys -t cap Down; n=$((n-1)); done; }
scene() { # width name
  tmux -L outer new-session -d -s cap -x "$1" -y 40 "$root/bin/agent-manager"
  sleep 4; down 1; shot "$2-runs-heading"
  down 2; shot "$2-run-asks"
  down 3; shot "$2-run-failed"
  down 3; shot "$2-run-running"
  down 3; shot "$2-queued-folded"
  tmux -L outer kill-session -t cap
}
scene 150 w150
scene 100 w100
tmux -L outer kill-server 2>/dev/null || true
tmux -L agentmgr kill-server 2>/dev/null || true
rm -rf "$root"
