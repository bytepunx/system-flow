---
id: T-4516
type: task
nature: improvement
title: The threads package lists the threads an agent opened on a story that are answered and not resolved, and resolves them
status: done
parent: S-1062
owner: alex
created: 2026-12-24T17:18:47Z
updated: 2026-12-28T20:23:15Z
transitions:
  - to: ready
    at: 2026-12-28T19:50:47Z
    by: agent-S-1062
  - to: in-progress
    at: 2026-12-28T19:50:48Z
    by: agent-S-1062
  - to: done
    at: 2026-12-28T20:23:15Z
    by: agent-S-1062
stream: S-1062
tags: [cli]
touches: [flai/internal/threads/answered.go, flai/internal/threads/answered_test.go]
usage:
  source: log
  seconds: 1947
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 150
      output: 11875
      cache_read: 2224375
      cache_write: 129021
      cost: 1.4259
---
# T-4516 The threads package lists the threads an agent opened on a story that are answered and not resolved, and resolves them

## Work

Criteria 2, 3, and 5. It waits for nothing. The list and the move's resolve (the next layer) read it.

- In a new `flai/internal/threads/answered.go`, list the open threads that a given agent opened on a story or one of its tasks, and that are answered. A thread is answered when its last entry is someone else's answer, or the operator's confirmation of a recommendation, and the agent has written nothing since.
- Leave out these threads:
  - one where the agent asked something after the answer
  - one that awaits the operator or another agent
  - one with a pending recommendation
  - one a planner or another agent opened
- Count a thread anchored on the story's narrative as on the story (ADR-0377).
- Add a resolve of that list, each with a reason naming the answer's entry and what resolved it. Make it all or nothing: when one resolve fails, it restores what it resolved and names the thread.

## Done when

- Tests in `answered_test.go` replay TH-1620 (the agent's question, the orchestrator's recommendation, the operator's confirmation, the agent's work), after which the thread is listed and its resolve succeeds. They also cover the failure paths:
  - a thread whose last entry asks a further question is not listed
  - a planner's thread is not listed
  - a thread with a pending recommendation is not listed
  - a resolve that fails names the thread and leaves every thread as it was
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0045.
