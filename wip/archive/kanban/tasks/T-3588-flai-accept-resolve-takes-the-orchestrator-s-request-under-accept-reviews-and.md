---
id: T-3588
type: task
nature: improvement
title: flai accept --resolve takes the orchestrator's request under accept_reviews, and an MCP tool resolve asks for it on the host
status: done
parent: S-0845
owner: alex
created: 2026-11-17T12:34:05Z
updated: 2026-11-29T02:31:37Z
transitions:
  - to: ready
    at: 2026-11-29T02:14:09Z
    by: agent-S-0845
  - to: in-progress
    at: 2026-11-29T02:14:09Z
    by: agent-S-0845
  - to: done
    at: 2026-11-29T02:31:37Z
    by: agent-S-0845
stream: S-0845
tags: [flai, orchestrator]
touches: [flai/cmd/accept_resolve.go, flai/cmd/accept_resolve_test.go, flai/internal/mcpserver/resolve.go, flai/internal/mcpserver/resolve_test.go, flai/internal/mcpserver/folder.go, flai/internal/mcpserver/folder_test.go, flai/internal/hostapi/writes_outcome.go, flai/internal/hostapi/writes_outcome_test.go, flai/cmd/accept.go, flai/internal/mcpserver/server_test.go, docs/users/flai-reference.md]
after: [T-3587]
usage:
  source: log
  seconds: 1048
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 114
      output: 34644
      cache_read: 8630794
      cache_write: 328273
      cost: 4.3803
---
# T-3588 flai accept --resolve takes the orchestrator's request under accept_reviews, and an MCP tool resolve asks for it on the host

## Work

Build what T-3587's ADR decides; it waits for that ADR because the ADR settles who may ask and when. As the plan assumes: in `flai/cmd/accept_resolve.go`, `resolveFlagsRefused` stops refusing `--by orchestrator` and `FLAI_ROLE=orchestrate` while `orchestration.permissions.accept_reviews` is on, and refuses them while it is off, naming the permission; every other refusal ADR-0313 keeps stays. Add an MCP tool `resolve` in `flai/internal/mcpserver/resolve.go`, beside `accept.go`, that runs `flai accept <S-nnnn> --resolve --by orchestrator --json` on the host and answers the job ADR-0313 §1 gives, `{id, job, started, running, log, reason}`, or the refusal. Register it in `folder.go`. Test both in `accept_resolve_test.go` and `resolve_test.go`, and the tool list in `folder_test.go`.

## Done when

- The orchestrator's `--resolve` request starts a resolve job while `accept_reviews` is on and is refused while it is off, each with a test.
- The MCP tool `resolve` answers the job or the refusal, with a test.
- `flai test` passes on the paths changed.

## Notes
