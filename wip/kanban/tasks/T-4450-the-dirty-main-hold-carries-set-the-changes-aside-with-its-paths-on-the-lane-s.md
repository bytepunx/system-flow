---
id: T-4450
type: task
nature: improvement
title: The dirty-main hold carries Set the changes aside with its paths, on the lane's thread and in the queue's reasons
status: done
parent: S-1046
owner: alex
created: 2026-12-23T04:02:24Z
updated: 2026-12-25T02:48:46Z
transitions:
  - to: ready
    at: 2026-12-25T02:01:58Z
    by: agent-S-1046
  - to: in-progress
    at: 2026-12-25T02:01:58Z
    by: agent-S-1046
  - to: done
    at: 2026-12-25T02:48:46Z
    by: agent-S-1046
stream: S-1046
tags: [cli]
touches: [flai/internal/actions/action.go, flai/internal/actions/action_test.go, flai/internal/preview/accept.go, flai/internal/preview/accept_test.go, flai/internal/mergequeue/land.go, flai/internal/mergequeue/land_test.go, flai/internal/mergequeue/eligible.go, flai/internal/mergequeue/eligible_test.go, flai/internal/serve/mergequeue.go, flai/internal/serve/mergequeue_test.go, flai/cmd/queue.go]
after: [T-4449]
usage:
  source: log
  seconds: 2808
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 631
      output: 53452
      cache_read: 13022165
      cache_write: 462405
      cost: 6.3782
  strategic:
    - kind: orchestrator
      seconds: 12
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 4
          output: 28
          cache_read: 120905
          cache_write: 22559
          cost: 0.0542
---
# T-4450 The dirty-main hold carries Set the changes aside with its paths, on the lane's thread and in the queue's reasons

## Work

Criteria 2 and 4. It waits for T-4449, whose method the action names.

- `preview.DirtyMainMessage` (`flai/internal/preview/accept.go`, about lines 672–673) and the text in `flai/internal/mergequeue/land.go` (about lines 504–509): carry **Set the changes aside** with the paths. Say in the operator's words that the changes are kept in a named stash, and how to get them back; drop `git stash push` from them.
- The lane's hold thread (`flai/internal/serve/lane.go`, about line 58) and the merge queue's reasons carry the action. S-1034 changes `lane.go` too: sync first.
- Do what S-1030 settled for a remote that has moved, or leave it to the operators guide.

## Done when

- Tests in `accept_test.go`, `land_test.go`, and `lane_test.go` find the action with its paths.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0043.

### Planning

Revisited by planner-S-1046 against ADR-0402 (S-1030):

- The action's constructor goes in `flai/internal/actions/action.go`, beside those S-1033 and S-1034 add, so `action.go` and `action_test.go` were added to the touches.
- The hold threads are rows A18 (`holdWords.text` in `flai/internal/serve/mergequeue.go`, the merge queue's and the validating lane's), B89 (`DirtyMainMessage`), and B94 (`HeldBackText` in `land.go`, `holds` in `eligible.go`). S-1030's section D finds no thread in `lane.go`; `lane_land.go` logs `DirtyMainMessage`'s text.
- A remote that has moved stays a gap under I-0490, recorded in the operators guide: no code here for it.
