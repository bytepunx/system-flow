---
id: T-4370
type: task
nature: improvement
title: flai serve asks for the rebase of each story waiting before the lane that a landing overlaps, once per main head
status: done
parent: S-1029
owner: alex
created: 2026-12-23T03:38:19Z
updated: 2026-12-23T04:43:21Z
transitions:
  - to: ready
    at: 2026-12-23T03:49:16Z
    by: agent-S-1029
  - to: in-progress
    at: 2026-12-23T03:49:16Z
    by: agent-S-1029
  - to: done
    at: 2026-12-23T04:43:21Z
    by: agent-S-1029
stream: S-1029
tags: [cli]
touches: [flai/internal/workflow/review.go, flai/internal/workflow/review_test.go, flai/internal/serve/autoresolve.go, flai/internal/serve/autoresolve_test.go, flai/cmd/accept_resolve.go, flai/cmd/accept_resolve_test.go, flai/internal/preview/accept.go]
after: [T-4369]
usage:
  source: log
  seconds: 3245
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 192
      output: 21498
      cache_read: 4669322
      cache_write: 169934
      cost: 2.2927
---
# T-4370 flai serve asks for the rebase of each story waiting before the lane that a landing overlaps, once per main head

## Work

Criteria 1 and 2. It waits for T-4369, whose ADR decides the trigger.

- `lookBehind` (`flai/internal/serve/autoresolve.go`) takes its candidates from `flow.AwaitsAcceptance`. While the workflow has the lane, that is only the lane's state, so stories in review are skipped (ADR-0394 choice 8(a)). Widen the candidates to the states a story waits in before the lane, `AwaitsApproval` in `flai/internal/workflow/review.go`, and keep the lane's state. Add a helper in `review.go` if one reads more clearly.
- Keep what `lookBehind` already does: judge with `behindMain` and `verify.BehindMainWhen`, ask once per main head, and skip a busy story, a waiting request, and a story an open thread holds (ADR-0376). A story the merge queue enqueued is an approval under the lane: do not skip it.
- The request starts the existing rebase-and-resolve job. A clean rebase leaves the story in review with its approval. The close-out reuses every tier main's paths do not select (ADR-0330, ADR-0156), so its last verify carries over. Change nothing in the job here; T-4371 changes what it does on a conflict.
- Update `TestValidatingLaneResolveAsksOnlyForAStoryInValidating`, which asserts the opposite of this.

## Done when

- Tests in `autoresolve_test.go` show, under a workflow with the lane, that a story in review whose branch overlaps main's move is asked once per head and not again at the same head. A story whose branch does not overlap is not asked. A story in the lane is left to the lane's state job and its restart rule (ADR-0401 §1).
- A project without the lane asks as before.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-S-1029.

Done by a task sub-agent in its own worktree. ADR-0401 §1 leaves a story in the lane to the lane's state job, so the Done-when line that said a story in the lane is still asked was corrected. `workflow.BeforeLane` and `WaitsBeforeLane` give the states a story waits in before the lane. `flai accept --resolve` (and so the host method `accept.resolve` and the MCP `resolve`, which run it) takes a story in those states, lifting S-1011's refusal for review; it refuses a story in the lane. The approval preview's comment in `flai/internal/preview/accept.go` was corrected; the approval still offers no rebase and resolve, since flai serve rebases the story on its own.
