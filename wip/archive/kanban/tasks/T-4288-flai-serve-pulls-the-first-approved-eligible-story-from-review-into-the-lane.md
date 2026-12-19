---
id: T-4288
type: task
nature: feature
title: flai serve pulls the first approved, eligible story from review into the lane while it is under its limit and its pull is not held, and records who approved it
status: done
parent: S-1012
owner: alex
created: 2026-12-18T00:19:57Z
updated: 2026-12-18T23:25:35Z
transitions:
  - to: ready
    at: 2026-12-18T22:35:25Z
    by: agent-S-1012
  - to: in-progress
    at: 2026-12-18T22:35:27Z
    by: agent-S-1012
  - to: done
    at: 2026-12-18T23:25:35Z
    by: agent-S-1012
stream: S-1012
tags: [cli]
touches: [flai/internal/serve/lane.go, flai/internal/serve/lane_test.go, flai/internal/serve/verifyjob.go, flai/internal/serve/mergequeue.go, flai/internal/workitem/board.go, flai/internal/workitem/boardview_test.go, flai/internal/workflow/testdata/validating-board.md]
after: [T-4286, T-4289]
usage:
  source: log
  seconds: 3008
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 493
      output: 85525
      cache_read: 15083536
      cache_write: 1235024
      cost: 11.2968
---
# T-4288 flai serve pulls the first approved, eligible story from review into the lane while it is under its limit and its pull is not held, and records who approved it

## Work

ADR-0394 § Decision 2, step 1, and choices 3 and 9.

- Add `flai/internal/serve/lane.go`: a look that does this for a project whose workflow has a lane (`workflow.Lane`, T-4286). It counts the stories in the lane against its WIP limit (`Board.WIPLimits`, the value `wip/kanban/board.md` keeps; the default of 1 for a lane with none is S-1013's). While there is room, it moves the next story from the state before the lane into the lane, by the lane's transition, as `flai`.
- The next story is the first in T-4289's approval order that is eligible now. An approved story that is not eligible, such as one a thread holds, is passed over and keeps its place. A story not approved stays in review.
- The pull does nothing while `flai queue hold` holds it (`mergequeue.Hold`), so the operator can move a story into the lane by hand.
- Before a pull, run the merge queue's preflight on the main checkout (ADR-0234; `mergequeue.MainPreflight`, `Preflight`). On a finding, the lane holds with one thread to the operator, as the merge queue holds today, and starts again on the look that finds main clean.
- Record who approved the story with the move, where the landing (T-4287's `--by`) reads it. The approval itself, `mergequeue.Enqueued` with `By`, `Verified`, and `Evidence`, is the record. Keep it until the story lands or is sent back.
- Journal `lane.entered` with the story, the approver, and the lane's room, in the serve journal's form.
- Call the look from `verifyPass.look` in `verifyjob.go`, beside `lookStates`, so that the state job starts on the next look once the story has entered.
- A project with no lane does nothing here.
- In `lane_test.go`, using `statejob_test.go`'s lab (`newStateLabOn`, `lookOnce`), show these: a full lane moves nothing; room for one moves the first approved, eligible story; an ineligible approved story is passed over and keeps its place; a held pull moves nothing; a preflight finding holds the lane; and the approver is recorded.

This task waits for T-4286, whose `workflow.Lane` it reads, and T-4289, whose approval order it takes stories in.

## Done when

- `flai test flai/internal/serve` passes, with `lane_test.go`.
- The existing serve tests pass unchanged.

## Notes
