---
id: T-4541
type: task
nature: remediation
title: A move rule refuses the move to review while a thread on the story or one of its tasks is open or answered and not resolved
status: done
parent: S-1067
owner: alex
created: 2026-12-24T17:24:05Z
updated: 2026-12-29T23:38:10Z
transitions:
  - to: ready
    at: 2026-12-29T22:21:33Z
    by: agent-S-1067
  - to: in-progress
    at: 2026-12-29T22:21:34Z
    by: agent-S-1067
  - to: done
    at: 2026-12-29T23:38:10Z
    by: agent-S-1067
stream: S-1067
tags: [cli]
touches: [flai/internal/workflow/rules.go, flai/internal/workitem/rules.go, flai/internal/workitem/rules_test.go, flai/internal/workitem/transition.go, flai/cmd/move.go, flai/cmd/move_test.go, flai/internal/mcpserver/server.go, flai/internal/mcpserver/items_write_test.go, flai/internal/threads/threads.go, flai/internal/threads/threads_test.go, flai/internal/workflow/baseline_test.go, flai/internal/sendback/sendback.go, flai/cmd/queue_test.go]
after: [T-4570, T-4542]
usage:
  source: log
  seconds: 4596
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 372
      output: 54561
      cache_read: 11509900
      cache_write: 480561
      cost: 5.952
    - model: claude-sonnet-5-6
      input: 34
      output: 15046
      cache_read: 1944007
      cache_write: 212946
      cost: 0.8773
---
# T-4541 A move rule refuses the move to review while a thread on the story or one of its tasks is open or answered and not resolved

## Work

Criteria 1 and 5, the rule. It waits for T-4570, which decides whether the rule is a widened `no-open-question` or one of its own, and for T-4542, whose resolve at the move settles the send-back threads the rule passes over. T-4545 has the board files.

- Add a rule to the workflow vocabulary (`flai/internal/workflow/rules.go`), `no-open-thread`, or widen `no-open-question`, as T-4570's ADR decides.
- In `flai/internal/threads/threads.go`, list the threads on a story or one of its tasks that are open or answered and not resolved. Count a thread anchored on the story's narrative (ADR-0377). Name whom each awaits, by S-1063's owner rule (`owner.go`). A thread file that cannot be read is an error, not a pass.
- Pass the list to the move as a callback in `MoveChecks` and `MoveOptions` (`flai/internal/workitem/transition.go`, `rules.go`). Set it in `flai/cmd/move.go` and the MCP `item_move` handler (`flai/internal/mcpserver/server.go`).
- S-1062's resolve at the move runs after the rules pass (its ADR-0403). So the rule passes over each thread that resolve is about to settle, by the same selection, T-4542's send-back threads included.
- The refusal names each thread and whom it awaits.

## Done when

- Tests cover the success path: the move passes once every thread is resolved, and passes with a thread open that the move itself resolves. They also cover the failure paths:
  - an open thread refuses the move, naming the thread and whom it awaits
  - an answered thread that the move does not resolve refuses it too
  - a thread on a task refuses it
  - a thread anchored on the narrative refuses it
  - a thread that cannot be read refuses it, saying so
  - a workflow that does not name the rule is not refused
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0045. Its words changed by planner-S-1067, as TH-1673 approved.
