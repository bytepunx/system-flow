---
id: T-3822
type: task
nature: improvement
title: Decide in an ADR how the HTTP MCP server knows who calls, in place of the X-Flai-Agent header
status: done
parent: S-0897
owner: alex
created: 2026-12-09T02:15:37Z
updated: 2026-12-09T02:21:37Z
transitions:
  - to: ready
    at: 2026-12-09T02:20:52Z
    by: agent-S-0897
  - to: in-progress
    at: 2026-12-09T02:20:53Z
    by: agent-S-0897
  - to: done
    at: 2026-12-09T02:21:37Z
    by: agent-S-0897
stream: S-0897
tags: [adr, mcp, security]
touches: [design/adrs/README.md, design/adrs/0348-the-http-mcp-server-knows-a-caller-by-a-credential-flai-serve-makes-for-each.md]
usage:
  source: log
  seconds: 40
  estimated: true
  priced_by: estimate
  models:
    - model: claude-opus-5-5
      input: 10
      output: 109
      cache_read: 1340009
      cache_write: 10873
      cost: 0.5305
---
# T-3822 Decide in an ADR how the HTTP MCP server knows who calls, in place of the X-Flai-Agent header

## Work

Write an ADR with `flai adr new` that decides how the HTTP MCP server learns a caller's agent name and role, as I-0416 asks, before any code changes. It amends ADR-0216 (the bearer token as the one gate), ADR-0243 (auto-approve by the agent flai serve runs), and ADR-0278 (the orchestrator known by its running run's name).

Start from the proposal under the story's `### Planning`:

- `flai serve` hands each run a credential bound to the run's agent name, derived from the project token, in `FLAI_MCP_TOKEN` in place of the project token.
- The server takes the caller's name from that credential, never from `X-Flai-Agent` or the client name.
- The project token, for a session started by hand, admits a caller under the name it claims, with no orchestrator role and no auto-approve.
- The orchestrator role is checked against flai serve's live run at each call, not once when the pooled server is built.

Weigh at least a random per-run token flai serve records against a credential derived from the project token, and say what a rotation of the project token does to the runs under way. Accept the ADR when the decision follows from I-0416 and the ADRs it amends; ask the operator on a thread on the story when it would take a capability from a session the operator starts by hand. The tasks after this one build what it decides.

## Done when

- An ADR under `design/adrs/` states the credential, how the server reads the caller's name and role from it, what the project token alone still admits, and when a pooled server loses the orchestrator role.
- The ADR index is regenerated and `flai check --strict` is clean.

## Notes
