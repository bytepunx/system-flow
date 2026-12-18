---
id: T-4288
type: task
nature: feature
title: flai serve pulls the next approved story from review into the lane while it is under its limit, in the ADR's order, and records who approved it
status: backlog
parent: S-1012
owner: alex
created: 2026-12-18T00:19:57Z
updated: 2026-12-18T00:19:57Z
transitions: []
stream: S-1012
tags: [cli]
touches: [flai/internal/serve/lane.go, flai/internal/serve/lane_test.go, flai/internal/serve/verifyjob.go]
after: [T-4286]
---
# T-4288 flai serve pulls the next approved story from review into the lane while it is under its limit, in the ADR's order, and records who approved it

## Work

- Add `flai/internal/serve/lane.go`: a look that, for a project whose workflow has a lane (`workflow.Lane`, T-4286), counts the stories in the lane against its WIP limit (`Board.WIPLimits`, the value `wip/kanban/board.md` keeps), and while there is room moves the next approved story from the state before the lane into it, by the lane's transition, as `flai`. Take the stories in the order S-1008's ADR gives, and read their approval where the ADR keeps it.
- Record who approved the story with the move, where the landing (T-4287's `--by`) reads it.
- Journal `lane.entered` with the story, the approver, and the lane's room, in the serve journal's form, so that S-1009's rework section can read it (criterion 5).
- Call the look from `verifyPass.look` in `verifyjob.go`, beside `lookStates`, so that the state job starts on the next look once the story has entered.
- A project with no lane does nothing here.
- In `lane_test.go`, using `statejob_test.go`'s lab (`newStateLabOn`, `lookOnce`), show: a full lane moves nothing; room for one moves one, the first in the ADR's order; the approver is recorded; and a story not approved stays in review.

This task waits for T-4286, whose `workflow.Lane` it reads.

## Done when

- `flai test flai/internal/serve` passes, with `lane_test.go`.
- The existing serve tests pass unchanged.

## Notes
