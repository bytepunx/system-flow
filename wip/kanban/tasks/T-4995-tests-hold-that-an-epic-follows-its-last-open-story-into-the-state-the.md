---
id: T-4995
type: task
nature: remediation
title: Tests hold that an epic follows its last open story into the state the acceptance leaves from, on every board flai ships or gives as an example
status: backlog
parent: S-1153
owner: alex
created: 2027-01-02T10:56:56Z
updated: 2027-01-02T10:56:56Z
transitions: []
stream: S-1153
tags: [go, testing]
touches: [flai/internal/workitem/follow_test.go, flai/internal/serve/lane_test.go, flai/cmd/testdata/e2e-suites-board.md]
---
# T-4995 Tests hold that an epic follows its last open story into the state the acceptance leaves from, on every board flai ships or gives as an example

## Work

S-1012 and S-1013 took `children-closed` off the epic's move into the validating lane, as ADR-0397 §5 decides. No test moves an epic there by its story, and one example board still has the fault.

- In `flai/cmd/testdata/e2e-suites-board.md`, split the move from `review` to `integration` in two. The story's keeps `children-closed`, `criteria-ticked`, and its `verify`. The epic's gives `rules: [criteria-ticked]` alone, as `template/root/design/workflows/board.md` does for its lane. Add no `limit` and no `by`: `TestNoLane` in `flai/internal/workflow/lane_test.go` holds that this board has no lane.
- In `flai/internal/workitem/follow_test.go`, add a test over three boards, read from their files: `flai/internal/workflow/testdata/validating-board.md`, `template/root/design/workflows/board.md`, and `e2e-suites-board.md`. On each, an epic's last open story moves from `review` into the state the acceptance leaves from, and the epic follows it there. Find that state with `AcceptSource`, not by its name.
- Add the case that reproduces I-0503: the same board with `children-closed` put back on the epic's move.
- The rule `verified` on the suites board's move needs a passing verify record at the branch's head. Write one as `flai/internal/workitem/rules_test.go` does, or take the `verify` off in the test and say why there.
- In `flai/internal/serve/lane_test.go`, add a test in which the lane pulls an epic's last open story and the epic is in the lane after it. `newLaneLab` adds the story `Kept open` so that the epic stays behind: cancel it in the test. Its comment says the fixture refuses the epic's move while a story is open. That has not been so since S-1012, so correct the comment.

Change no code that is not a test. If a test shows that `flai/internal/workitem/follow.go` is at fault after all, say so on a thread on the story before you change it.

This task waits for none. It shares no path with the task on the runbook, so the two can run together.

## Done when

- On each of the three boards, the story's move succeeds and the epic is in the same state, with a note naming the story.
- With `children-closed` back on the epic's move, the story's move is refused, the error names the epic and the story, and the files of both are as they were.
- An epic with another story still in progress or in review does not enter the state.
- The lane's pull of an epic's last open story takes the epic along.
- The new suites board case fails when the change to `e2e-suites-board.md` is undone.
- `flai test` passes on the changed paths, and `flai test --suite integration-changed flai/internal/workitem flai/internal/serve flai/cmd` passes, since other packages' tests read the suites board.

## Notes
