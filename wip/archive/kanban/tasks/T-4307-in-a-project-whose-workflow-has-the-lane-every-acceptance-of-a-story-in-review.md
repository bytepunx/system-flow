---
id: T-4307
type: task
nature: feature
title: In a project whose workflow has the lane, every acceptance of a story in review is its approval, the operator's and the orchestrator's alike, and the orchestrator is told to approve
status: done
parent: S-1012
owner: alex
created: 2026-12-18T18:07:59Z
updated: 2026-12-18T23:26:11Z
transitions:
  - to: ready
    at: 2026-12-18T22:35:26Z
    by: agent-S-1012
  - to: in-progress
    at: 2026-12-18T22:35:27Z
    by: agent-S-1012
  - to: done
    at: 2026-12-18T23:26:11Z
    by: agent-S-1012
stream: S-1012
tags: [cli]
touches: [flai/cmd/accept.go, flai/cmd/accept_approve_test.go, flai/cmd/move.go, flai/internal/serve/orchestrate.go, flai/internal/serve/orchestrate_hold.go, flai/internal/serve/orchestrate_test.go, flai/internal/preview/accept.go, flai/internal/preview/orchestrator.go, flai/internal/mcpserver/queue.go, flai/internal/mergequeue/eligible.go, flai/internal/mergequeue/eligible_test.go, docs/users/flai.md, docs/users/flai-reference.md]
after: [T-4287, T-4289]
usage:
  source: log
  seconds: 3044
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 455
      output: 78977
      cache_read: 13928588
      cache_write: 1140458
      cost: 10.4318
---
# T-4307 In a project whose workflow has the lane, every acceptance of a story in review is its approval, the operator's and the orchestrator's alike, and the orchestrator is told to approve

## Work

ADR-0394 choices 3 and 4: an approval is the merge queue's enqueue. The operator gives it with `flai accept`, `flai move <story> done`, the board's accept, the review page, or `flai queue add`, and withdraws it with `flai queue remove`. The orchestrator approves under `accept_reviews`, on ADR-0093's conditions.

- In `flai/cmd/accept.go`, `queuesInstead` (about line 436) and `opts.Enqueues()` decide today whether an acceptance enqueues in place of landing (ADR-0225), and only while the merge queue batches (`queueBatches`, `cmd/verify.go`). For a story in the state before a lane (`workflow.Lane`, T-4286), make every acceptance enqueue: the operator's, and `--by orchestrator`'s with its `--verified` and `--evidence`. The `merge-queue` host action and `merge_queue.batch_max` play no part. `flai move <story> done` (`cmd/move.go`), the host API's `accept.run`, and the MCP `accept` tool all reach `acceptItem`, so they follow. Check each, and widen this task's touches to a file you must change.
- The orchestrator's branch of `acceptance()` refuses while the queue batches (about line 1354). For a lane project, it approves instead, under the conditions its acceptance has today: verifier passed at the branch's head, every criterion ticked, the diff within the touches, no thread open, and evidence for every criterion.
- A story the operator alone may accept (`preview.operatorOnly`: `design/workflows/board.md`, or a path ADR-0106 protects) is refused to the orchestrator's approval, as its acceptance is refused today.
- While `flai queue hold` holds the lane's pull, an acceptance of a story in review is refused. The refusal names the move into the lane and `flai accept` there, the operator's way to land by hand.
- A `--lane` landing (T-4287) and an acceptance of a story already in the lane are not approvals: they land as they do today.
- `queueBatches` in `flai/internal/serve/orchestrate.go` (about line 136) tells the orchestrator's start prompt whether to enqueue in place of accepting. Make it true for a project with a lane, so that it approves with `queue_add`.
- A project with no lane keeps every answer as today.
- In `accept_approve_test.go` and `orchestrate_test.go`, on the lane fixture, show these: the operator's `flai accept` and `flai move done` of a story in review keep an approval and land nothing; the orchestrator's keeps one with its evidence; a board-changing story is refused to the orchestrator; a held pull refuses; and the start prompt says to enqueue.
- In `docs/users/flai.md`'s `flai accept` entry, say in its own sentence that with the lane an acceptance of a story in review approves it.

This task waits for T-4287, which changes `cmd/accept.go` first, and T-4289, whose `AddWith` keeps an approval of a story in review.

## Done when

- `flai test` on the files this task changes passes.
- Every existing `flai accept`, `flai move`, and orchestrator test passes unchanged.

## Notes
