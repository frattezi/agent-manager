# 10. Claude session tokens are read from the transcript

Date: 2026-11-29

## Status

Accepted.

## Context

[Spec 0012](../specs/0012-usage-and-limits.md) shows each Claude session's token total on its row.
The product rule is to read a CLI through stable, documented interfaces and to leave a feature in
the CLI when none exists ([PRODUCT.md](../../PRODUCT.md#thin-wrapper-principle)).

Claude Code documents three places that carry tokens, and none of them gives a session total that
the manager can use:

- The statusline input documents `context_window.total_input_tokens` and `total_output_tokens`.
  These are the tokens in the current context window, from the latest response, so they fall after
  `/compact` and do not add up across a session.
- OpenTelemetry metrics carry per-session token usage, but turning them on means setting `OTEL_*`
  variables in the pane. That overrides any telemetry the owner has configured, and the manager
  would also have to run a collector.
- Headless `--output-format json` only applies to `-p` runs, not to an interactive session.

The session transcript under the Claude config directory carries `message.usage` on every
assistant line. Its format is undocumented. Fractory's `fractory tokens` already sums it, and the
manager already reads the same file to recover messages and resume conversations.

## Decision

The manager sums a Claude session's tokens from that session's transcript (input, output, cache
creation, cache read). It counts each message id once, the way Fractory does.

Cost does not come from the transcript. It comes from the statusline's `cost.total_cost_usd`, which
is Claude's own estimate. So the manager keeps no price table.

## Consequences

- A Claude release that changes the transcript's usage lines breaks the token figure, and only the
  token figure. The row then reads `tokens unavailable` rather than a wrong number, and limits and
  cost keep working, because both come from the statusline.
- The parser is the same shape as Fractory's. A format change is fixed in both repositories, and
  both tests start from the same fixture.
- This is an exception for one value on one CLI. It is not a precedent for reading other CLIs'
  private files. Every other Usage figure comes from a documented interface or reads
  `not supported`.
