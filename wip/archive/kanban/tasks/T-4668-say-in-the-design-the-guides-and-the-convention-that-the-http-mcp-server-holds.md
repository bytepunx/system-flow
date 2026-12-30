---
id: T-4668
type: task
nature: improvement
title: Say in the design, the guides, and the convention that the HTTP MCP server holds a run to its role, and close I-0478
status: done
parent: S-1086
owner: alex
created: 2026-12-30T06:02:08Z
updated: 2026-12-30T06:43:50Z
transitions:
  - to: ready
    at: 2026-12-30T06:40:16Z
    by: system-flow
  - to: in-progress
    at: 2026-12-30T06:40:16Z
    by: system-flow
  - to: done
    at: 2026-12-30T06:43:50Z
    by: system-flow
stream: S-1086
tags: [docs]
touches: [design/system/strategic-agents.md, design/system/flai-cli.md, docs/users/flai.md, docs/operators/index.md, design/conventions/strategic-agents.md, template/root/design/conventions/strategic-agents.md, template/CHANGELOG.md, design/issues/I-0478-the-http-mcp-server-registers-every-tool-for-every-bound-caller-and-gates-only.md, design/issues/summary.md, design/adrs/0413-the-http-mcp-server-judges-each-tool-call-of-a-run-s-caller-with-flai-guard-s.md]
after: [T-4667]
usage:
  source: log
  seconds: 214
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 124
      output: 4445
      cache_read: 598001
      cache_write: 26493
      cost: 0.4209
---
# T-4668 Say in the design, the guides, and the convention that the HTTP MCP server holds a run to its role, and close I-0478

## Work

Waits for T-4667, whose behavior it describes.

- `design/system/strategic-agents.md`: under "The assistant", § Credential and permissions, the item **As whom** says a turn is served every tool, as the operator's own session is. Rewrite it. Say in § In a container how the server judges a role's call, and in § The guard what the guard refuses of the bearer.
- `design/system/flai-cli.md`: the `flai mcp http` row, and **The orchestrator over HTTP** under § A strategic agent's container.
- `docs/users/flai.md` § Serving agents over MCP, and `docs/operators/index.md` § MCP over HTTP: what a caller with a run's credential is served, what a refusal looks like and where it is logged, and that a session with the project's token keeps what it had.
- `design/conventions/strategic-agents.md` § Rules says a role is held to its rules "by `flai guard` alone". Correct it there and in `template/root/`, the same in both, with a line in `template/CHANGELOG.md` under `## Unreleased`.
- Close the issue: `flai issue close I-0478 --reason` naming the gate, the guard's rule, the ADR, and what the ADR leaves open.

## Done when

- No document says that a run's credential is served every tool, or that the guard alone holds a role. Search `design/system`, `design/conventions`, `docs`, and `template/root` for both.
- `design/conventions/strategic-agents.md` and its copy under `template/root/` are the same.
- I-0478 is closed with that reason, and `design/issues/summary.md` no longer lists it.
- `flai check --strict` and the markdown lint are clean.

## Notes

The convention's rule is a baseline line, above its marker. This repository is where the baseline is written, so the change is made in the design and the template in this story, as `CLAUDE.md` says.
