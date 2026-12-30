---
id: T-4663
type: task
nature: improvement
title: Decide in an ADR how the HTTP MCP server holds a run's caller to its role
status: done
parent: S-1086
owner: alex
created: 2026-12-30T06:00:58Z
updated: 2026-12-30T06:15:51Z
transitions:
  - to: ready
    at: 2026-12-30T06:14:11Z
    by: agent-S-1086
  - to: in-progress
    at: 2026-12-30T06:14:11Z
    by: agent-S-1086
  - to: done
    at: 2026-12-30T06:15:51Z
    by: agent-S-1086
stream: S-1086
tags: [design]
touches: [design/adrs/README.md, design/adrs/0413-the-http-mcp-server-judges-each-tool-call-of-a-run-s-caller-with-flai-guard-s.md]
usage:
  source: log
  seconds: 100
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 191
      output: 6808
      cache_read: 915931
      cache_write: 40578
      cost: 0.6447
    - model: claude-sonnet-5-6
      input: 65
      output: 49734
      cache_read: 2745609
      cache_write: 306867
      cost: 1.5392
---
# T-4663 Decide in an ADR how the HTTP MCP server holds a run's caller to its role

## Work

Waits for nothing: every other task builds on what it decides.

Write the ADR with `flai adr new`, refining ADR-0348 (§ 4 and § 5), ADR-0207 (§ 5), and ADR-0373 (§ 5), topics `mcp` and `security`. The story's `### Planning` gives the direction and the code it was read from. Decide:

- **The gate.** For a caller bound to a run, the server judges each `tools/call` with the guard's own `Decide`, as that run's role, before the tool runs. One set of rules then answers in the hook and in the server. Compare it with registering only a role's tools per server, which cannot tell the condition an entry names, such as `item_move` to backlog, and with a check in each tool.
- **What it reads, and when.** The role, item, and story from the run's record in `agents.json`, never from the request; the role file, the permissions, and the workflow from the main checkout at each call.
- **What passes ungated.** `permission_prompt`, which the harness calls and no role file lists, and every method that is not a tool call.
- **A run it cannot judge.** A role file that is missing or does not parse, or a run gone from the state between binding and judging, refuses every write, as the guard fails a role closed.
- **Sub-agents.** They present their session's credential, so the server cannot tell them from their session. Say what holds them, and whether a role's sub-agent loses `adr_new`, which the hook passes today.
- **The project token.** Its caller stays unbound, as ADR-0348 § 4 says. Say what stops a role's shell from presenting it, what the guard cannot see, and whether a strategic agent's container hides `.flai-cache/mcp.token`, as ADR-0281 does `.git/config`.
- **Stdio and the folder server.** Unchanged, or not, with the reason.

Ask on a thread on S-1086 only if the decision takes a tool away from a session the operator starts by hand.

## Done when

- The ADR is accepted, with each point above decided, its alternatives, and what stays open after it.
- `design/adrs/README.md` lists it, and `flai check --strict` is clean.

## Notes

The ADR's file is not named in the touches, since flai gives its number when it is written. The story keeps the `design/adrs/` folder for it.
