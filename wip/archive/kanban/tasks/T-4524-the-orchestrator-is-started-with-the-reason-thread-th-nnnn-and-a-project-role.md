---
id: T-4524
type: task
nature: improvement
title: "The orchestrator is started with the reason thread:TH-nnnn, and a project role by its trigger, on a reply to a thread it opened"
status: done
parent: S-1063
owner: alex
created: 2026-12-24T17:20:04Z
updated: 2026-12-29T10:52:56Z
transitions:
  - to: ready
    at: 2026-12-29T09:57:10Z
    by: agent-S-1063
  - to: in-progress
    at: 2026-12-29T09:57:10Z
    by: agent-S-1063
  - to: done
    at: 2026-12-29T10:52:56Z
    by: agent-S-1063
stream: S-1063
tags: [cli]
touches: [flai/internal/serve/orchestrate.go, flai/internal/serve/orchestrate_reasons.go, flai/internal/serve/orchestrate_reasons_test.go, flai/internal/serve/orchestrate_test.go, flai/internal/serve/role_events.go, flai/internal/serve/role_events_test.go]
after: [T-4521]
usage:
  source: log
  seconds: 3346
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 368
      output: 58404
      cache_read: 8876861
      cache_write: 625461
      cost: 6.2871
---
# T-4524 The orchestrator is started with the reason thread:TH-nnnn, and a project role by its trigger, on a reply to a thread it opened

## Work

Criteria 1, 3, and 4, for the orchestrator and project roles. It waits for T-4521, which names them as a thread's owner.

- The orchestrator already wakes on a thread it takes part in, through the inbox's `Summarize`. Make a reply to a thread it opened a reason `thread:TH-nnnn` in `orchestrate_reasons.go`, coalesced as its other reasons are, once per reply. A pending recommendation stays the operator's, and starts nothing.
- A project role's `awaitingRole` (`role_events.go`) already turns an answer on a thread its agent takes part in into a reason. Hold it to a thread its run opened, once per reply.
- Neither is started while its host action or its agent block turns it off, which is logged.

## Done when

- Tests cover the success path: a reply to the orchestrator's thread gives the reason `thread:TH-nnnn`, and a reply to a role's thread starts the role. They also cover the failure paths:
  - its own entry starts nothing
  - a pending recommendation starts nothing
  - two replies give one reason
  - the host action off starts nothing and logs it
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0045.
