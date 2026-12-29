---
id: T-4511
type: task
nature: improvement
title: The threads package finds the operator's reply on a thread since a story entered its state, apart from a resolve
status: done
parent: S-1061
owner: alex
created: 2026-12-24T17:17:43Z
updated: 2026-12-28T20:02:02Z
transitions:
  - to: ready
    at: 2026-12-28T19:42:45Z
    by: agent-S-1061
  - to: in-progress
    at: 2026-12-28T19:42:45Z
    by: agent-S-1061
  - to: done
    at: 2026-12-28T20:02:02Z
    by: agent-S-1061
stream: S-1061
tags: [cli]
touches: [flai/internal/threads/threads.go, flai/internal/threads/threads_test.go]
usage:
  source: log
  seconds: 1157
  estimated: true
  priced_by: estimate
  models:
    - model: claude-opus-5-5
      input: 122
      output: 8785
      cache_read: 1589702
      cache_write: 96205
      cost: 1.0445
---
# T-4511 The threads package finds the operator's reply on a thread since a story entered its state, apart from a resolve

## Work

Criteria 1 and 3. It waits for nothing. The send-back pass (the next layer) reads it.

- Add a helper to `flai/internal/threads/threads.go` that answers, for a story and the time it entered its state, the newest reply on each open thread on the story or one of its tasks. A reply is an entry by the operator: not by the story's agent, not by flai, not by a strategic agent.
- Tell a resolve apart from a reply. `Resolve` appends a "Resolved:" entry and sets the status, so a resolved thread gives nothing. A thread whose newest entry is a recommendation awaiting confirmation gives nothing either.
- Count a thread anchored on the story's narrative as on the story (ADR-0377), as well as one anchored on the item.

## Done when

- Tests in `threads_test.go` cover the success path: a reply after the story entered review is found, on the story and on a task. They also cover the failure paths, each giving nothing:
  - a resolve with no reply
  - a reply older than the entry into the state
  - the story agent's own entry
  - flai's entry
  - a pending recommendation
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0045.
