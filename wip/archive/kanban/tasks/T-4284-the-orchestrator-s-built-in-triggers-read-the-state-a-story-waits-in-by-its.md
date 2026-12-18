---
id: T-4284
type: task
nature: improvement
title: The orchestrator's built-in triggers read the state a story waits in by its role, as S-1008's ADR decides
status: done
parent: S-1011
owner: alex
created: 2026-12-18T00:13:07Z
updated: 2026-12-18T19:08:20Z
transitions:
  - to: ready
    at: 2026-12-18T18:23:01Z
    by: agent-S-1011
  - to: in-progress
    at: 2026-12-18T18:23:02Z
    by: agent-S-1011
  - to: done
    at: 2026-12-18T19:08:20Z
    by: agent-S-1011
stream: S-1011
tags: [cli]
touches: [flai/internal/serve/orchestrate_reasons.go, flai/internal/serve/orchestrate_reasons_test.go, flai/internal/workflow/review.go, flai/internal/workflow/review_test.go, flai/internal/roles/conditions.go]
after: [T-4281]
usage:
  source: log
  seconds: 2718
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 415
      output: 23288
      cache_read: 4860436
      cache_write: 267663
      cost: 2.9775
  strategic:
    - kind: orchestrator
      seconds: 3
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 0
          output: 5
          cache_read: 15718
          cache_write: 568
          cost: 0.006
---
# T-4284 The orchestrator's built-in triggers read the state a story waits in by its role, as S-1008's ADR decides

## Work

- Read S-1008's ADR first: which move wakes the orchestrator under the lane. It is either the move into the state where it approves a story (`review` on the fixture) or the move into the state the acceptance leaves from (`validating`). Record the choice and the ADR's section in the narrative's `## Decisions`.
- In `orchestrate_reasons.go`, `builtinTriggers` names `To: workitem.Review` for the move that starts the orchestrator. Make it read that state from the workflow by the role the ADR names, not by the name `review`, keeping the trigger the role file's `to-review` alias gives where a role file is read. The condition `passed-in-review` reads `isWaiting` today: make it hold only for the state the ADR names, so that a job that passed on a story in a waiting state before the lane does not wake the orchestrator unless the ADR says it should.
- In `orchestrate_reasons_test.go`, with T-4281's fixture board, show which move and which passed job start the orchestrator, and that the baseline's do as before.

It waits for T-4281, whose fixture board its tests read. It shares no path with the other tasks of its layer, so it runs beside them.

## Done when

- No comparison with `workitem.Review` is left in `orchestrate_reasons.go`.
- The new tests pass, and every existing test of the orchestrator's reasons passes unchanged on the baseline.
- `flai test` on the two files passes.

## Notes
