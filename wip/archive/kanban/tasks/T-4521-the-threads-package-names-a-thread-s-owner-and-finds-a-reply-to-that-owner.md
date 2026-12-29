---
id: T-4521
type: task
nature: improvement
title: The threads package names a thread's owner and finds a reply to that owner
status: done
parent: S-1063
owner: alex
created: 2026-12-24T17:19:44Z
updated: 2026-12-29T09:56:50Z
transitions:
  - to: ready
    at: 2026-12-29T09:40:11Z
    by: agent-S-1063
  - to: in-progress
    at: 2026-12-29T09:40:12Z
    by: agent-S-1063
  - to: done
    at: 2026-12-29T09:56:50Z
    by: agent-S-1063
stream: S-1063
tags: [cli]
touches: [flai/internal/threads/owner.go, flai/internal/threads/owner_test.go]
after: [T-4556]
usage:
  source: log
  seconds: 998
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 137
      output: 21834
      cache_read: 3318499
      cache_write: 233821
      cost: 2.3504
    - model: claude-sonnet-5-6
      input: 54
      output: 39300
      cache_read: 3032506
      cache_write: 396774
      cost: 1.6883
---
# T-4521 The threads package names a thread's owner and finds a reply to that owner

## Work

Criteria 1 and 3. It waits for nothing in this story. Each owner's start (the next layer) reads it.

- In a new `flai/internal/threads/owner.go`, name a thread's owner. For a thread on a story or one of its tasks, the owner is the story's agent, and a thread anchored on the story's narrative counts (ADR-0377). For any other thread, the owner is its opener: the orchestrator, a planner and its item, or a project role.
- Find the newest reply to that owner: an entry by anyone else, after the owner's last entry. Reuse S-1061's reply helper in `threads.go` to tell a reply from a resolve.
- Give nothing for:
  - the owner's own entry
  - a recommendation awaiting the operator's confirmation
  - a resolve
  - a thread on a story that is done, cancelled, or archived

## Done when

- Tests in `owner_test.go` cover the success path: each kind of owner, and a reply to it. They also cover the failure paths, each giving nothing:
  - the owner's own entry
  - a pending recommendation
  - a resolve
  - a finished story's thread
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0045.
