---
id: T-4290
type: task
nature: feature
title: The lane's state job lands the story on a pass and sends it back on a stop or a failing suite, freeing the lane at once
status: backlog
parent: S-1012
owner: alex
created: 2026-12-18T00:20:12Z
updated: 2026-12-18T00:20:12Z
transitions: []
stream: S-1012
tags: [cli]
touches: [flai/internal/serve/statejob.go, flai/internal/serve/statejob_test.go]
after: [T-4287, T-4288]
---
# T-4290 The lane's state job lands the story on a pass and sends it back on a stop or a failing suite, freeing the lane at once

## Work

- In `settle` in `flai/internal/serve/statejob.go`, when the state is the lane (`workflow.Lane`) and the job passed, land the story: run `flai accept <story> --by=<approver> --lane=<job>` (T-4287) with this flai's executable in the main checkout, as `flaiAccepter` in `mergequeue.go` runs `--batch`, with `FLAI_AGENT=flai-serve` and none of the variables that mark an agent's run. Journal `lane.landed` with the story, the job, and the commit landed. A landing that fails is journalled with its last lines on standard error and leaves the story in the lane for the next look, unless S-1008's ADR says otherwise.
- A stop of the rebase or a failing suite already sends the story back through the state's `send-back` transition with `sendback.StateJobTitle`. Journal `lane.sent_back` with the cause (`conflict`, `suite`, or `kluster`, the cause names S-1009's section uses), the step, and the log. A cluster failure is sent back by the kluster pass; journal it there or here, once, with the cause `kluster`.
- A stop only inside `claims.shared` does what the ADR decides (criterion 4).
- Once the story has left the lane, the lane's next look (T-4288) has its room; check that nothing holds it meanwhile.
- In any state that is not a lane, `settle` is unchanged: a pass leaves the story where it is.
- In `statejob_test.go`, with a fake accepter, show a landing on a pass with the approver as `--by`, each send-back cause journalled, the lane's room freed for the next story, and a story in `integration` on `e2e-suites-board.md` still left in place on a pass.

This task waits for T-4287, whose `flai accept` option it runs, and T-4288, whose lane pull records the approver and frees the room.

## Done when

- `flai test flai/internal/serve` passes.
- The existing state job tests pass unchanged.

## Notes
