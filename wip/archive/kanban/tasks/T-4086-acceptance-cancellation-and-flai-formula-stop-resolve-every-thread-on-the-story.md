---
id: T-4086
type: task
nature: remediation
title: Acceptance, cancellation, and flai formula stop resolve every thread on the story, its narrative, and flai's moved threads
status: done
parent: S-0965
owner: alex
created: 2026-12-14T20:34:50Z
updated: 2026-12-14T22:49:59Z
transitions:
  - to: ready
    at: 2026-12-14T22:43:32Z
    by: agent-S-0965
  - to: in-progress
    at: 2026-12-14T22:43:32Z
    by: agent-S-0965
  - to: done
    at: 2026-12-14T22:49:59Z
    by: agent-S-0965
stream: S-0965
tags: [cli]
touches: [flai/cmd/formula_stop.go, flai/cmd/formula_stop_test.go, flai/cmd/accept_threads_test.go, flai/cmd/move_cancel_test.go]
after: [T-4083]
usage:
  source: log
  seconds: 387
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 44
      output: 15211
      cache_read: 2940278
      cache_write: 123714
      cost: 1.6148
---
# T-4086 Acceptance, cancellation, and flai formula stop resolve every thread on the story, its narrative, and flai's moved threads

## Work

Make every way a story finishes resolve the threads related to it. This waits for T-4083, whose `story` field and narrative anchor these paths resolve by.

- `flai formula stop` cancels the step tasks after the stopped step with `TransitionAll` and resolves none of their threads. Resolve them with `threads.ResolveCancelled`, naming them in its output as `flai move` does in `resolved_threads`.
- Test that `flai accept` resolves a thread on `system-flow.yaml` whose `story` names the accepted story, and a thread on its narrative, with `Resolved: <id> was accepted`.
- Test that `flai move S-nnnn cancelled` resolves the same two kinds, with `Resolved: <id> was cancelled`.
- Test that a resolved thread leaves the MCP `inbox`, which lists open threads only, so no inbox change is needed. If it stays, find why and fix it here.

## Done when

- `flai formula stop` resolves the threads open on the step tasks it cancels, as `formula_stop_test.go` shows.
- `accept_threads_test.go` and `move_cancel_test.go` cover a `story`-field thread on `system-flow.yaml` and a narrative-anchored thread, each resolved by the acceptance or the cancellation.
- `flai test` on the changed paths passes.

## Notes
