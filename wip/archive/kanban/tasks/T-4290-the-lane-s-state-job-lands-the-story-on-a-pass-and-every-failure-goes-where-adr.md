---
id: T-4290
type: task
nature: feature
title: The lane's state job lands the story on a pass, and every failure goes where ADR-0394 choice 7 says, withdrawing the approval and freeing the lane at once
status: done
parent: S-1012
owner: alex
created: 2026-12-18T00:20:12Z
updated: 2026-12-19T00:00:32Z
transitions:
  - to: ready
    at: 2026-12-18T23:26:54Z
    by: agent-S-1012
  - to: in-progress
    at: 2026-12-18T23:26:54Z
    by: agent-S-1012
  - to: done
    at: 2026-12-19T00:00:31Z
    by: agent-S-1012
stream: S-1012
tags: [cli]
touches: [flai/internal/serve/statejob.go, flai/internal/serve/kluster.go, flai/internal/serve/lane_land.go, flai/internal/serve/lane_land_test.go, flai/internal/serve/verifyjob.go, flai/internal/serve/mergequeue.go, flai/internal/mergequeue/land.go, flai/internal/preview/accept.go]
after: [T-4287, T-4288]
usage:
  source: log
  seconds: 2017
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 357
      output: 61982
      cache_read: 10931343
      cache_write: 895047
      cost: 8.1871
---
# T-4290 The lane's state job lands the story on a pass, and every failure goes where ADR-0394 choice 7 says, withdrawing the approval and freeing the lane at once

## Work

ADR-0394 § Decision 2, steps 4 and 5, and choice 7.

- **Landing.** In `settle` in `flai/internal/serve/statejob.go`, when the state is the lane (`workflow.Lane`) and the job passed, run `flai accept <story> --by=<approver> --lane=<job>` (T-4287) with this flai's executable in the main checkout. Run it as `flaiAccepter` in `mergequeue.go` runs `--batch`, with `FLAI_AGENT=flai-serve` and none of the variables that mark an agent's run. Journal `lane.landed` with the story, the job, the approver, and the commit landed.
- **A landing refused for the story's own reason**, such as a thread opened on it meanwhile or an unticked criterion: move it from the lane back to review, by the workflow's transition with no effect, with the reason. Withdraw its approval (`mergequeue.Remove`). Journal it.
- **A landing held by the main checkout**, a preflight finding or `dirty_main`: the story stays in the lane, and the lane holds with the operator's thread, as the merge queue holds today. The next look that finds main clean lands it again without verifying it again (ADR-0234).
- **A rebase that stops**, inside `claims.shared` or outside it, and **a suite that fails**: sent back as today, through the state's `send-back` transition with `sendback.StateJobTitle`. ADR-0394 chose (a) for a stop inside the shared paths: no `waiting` outcome. ADR-0360 §3 still applies to a repeat.
- **A kluster deploy or checks that fail**: the kluster pass sends the story back, once, as today (`(*klusterPass).sendBack` in `kluster.go`).
- Every send-back out of the lane withdraws the approval, as the merge queue's own send-back dequeues today (`bisect.go`). Neither the state job's send-back nor the kluster pass's dequeues now. Journal `lane.sent_back` once, with the cause (`conflict`, `suite`, or `kluster`, the causes ADR-0394 choice 11 names), the step, and the log.
- Once the story has left the lane, the lane's next look (T-4288) has its room. Check that nothing holds it meanwhile.
- In any state that is not a lane, `settle` and the kluster pass are unchanged: a pass leaves the story where it is.
- In `statejob_test.go` and `kluster_test.go`, with a fake accepter, show these:
  - a landing on a pass, with the approver as `--by`;
  - a landing refused for the story's own reason, which goes back to review with its approval withdrawn;
  - a landing held by main, which stays in the lane;
  - each send-back cause, journalled once with its approval withdrawn;
  - the lane's room freed for the next story;
  - a story in `integration` on `e2e-suites-board.md`, still left in place on a pass.

This task waits for T-4287, whose `flai accept` option it runs, and T-4288, whose lane pull records the approver and frees the room.

## Done when

- `flai test flai/internal/serve` passes.
- The existing state job and kluster pass tests pass unchanged.

## Notes
