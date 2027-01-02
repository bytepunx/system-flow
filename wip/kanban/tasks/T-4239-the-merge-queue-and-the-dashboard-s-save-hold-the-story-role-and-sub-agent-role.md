---
id: T-4239
type: task
nature: feature
title: The merge queue and the dashboard's save hold the story role and sub-agent role files as they hold the board's
status: backlog
parent: S-1000
owner: alex
created: 2026-12-17T21:12:24Z
updated: 2027-01-02T09:10:22Z
transitions: []
stream: S-1000
tags: [cli]
touches: [flai/internal/mergequeue/eligible.go, flai/internal/mergequeue/eligible_test.go, flai/internal/docedit/docedit.go, flai/internal/docedit/docedit_test.go, flai/cmd/queue.go, docs/users/flai-reference.md]
after: [T-4236, T-4237]
usage:
  source: sum
  seconds: 0
  models: []
  strategic:
    - kind: orchestrator
      seconds: 23
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 3
          output: 22
          cache_read: 102480
          cache_write: 28395
          cost: 0.0476
        - model: claude-opus-5-6
          input: 2
          output: 20
          cache_read: 134124
          cache_write: 12398
          cost: 0.1878
---
# T-4239 The merge queue and the dashboard's save hold the story role and sub-agent role files as they hold the board's

## Work

Make `changesWorkflowFile` in `flai/internal/mergequeue/eligible.go` and `workflowOnMain` in `flai/internal/docedit/docedit.go` call the helper T-4236 writes, so the queue never batches a story changing those files and names why, and the dashboard's saves refuse them on main and take them on a story's branch. Waits for T-4236, whose helper it calls.

## Done when

- `eligible_test.go` and `docedit_test.go` cover each file, a story and a save that change none of them, and a save on main that is refused with nothing written.

## Notes

- Planning (planner-S-1000, corrected 2026-12-29): the helper is in `flai/internal/workflow/operatoronly.go`, which both packages import already. Only `flai doc save` and `flai doc show` reach `workflowOnMain`. `flai file save` refuses every markdown file, with a story or without one (`FileReach` in `flai/internal/docedit/file.go`), as `TestWorkflowFileIsOutOfFileSavesReach` tests for the board. So it already refuses these files, and it does not take them on a story's branch. The host API needs no change.
- Planner-S-1000, 2026-12-29: under the validating lane, `eligible.go` skips `changesWorkflowFile` and lists such a story eligible, since the lane lands it on the operator's approval (ADR-0394 §4). Keep that for the new files, and test it beside `TestUnderTheLaneAStoryThatChangesTheWorkflowFileIsEligible`.
- Planner-S-1000, 2026-12-31: criteria 2 and 3 of S-1000 now say both points, in the words confirmed on TH-1532. Where the Work above is broader, the criteria hold: "never batches" means without a validating lane, and "the dashboard's saves" that take the files on a story's branch means the document save alone. Test that the file save refuses each new file too, with a story and without one, beside `TestWorkflowFileIsOutOfFileSavesReach` in `docedit_test.go`.
- Planner (planner-E-0040, 2027-01-02): since S-1137 `changesWorkflowFile` calls `storygit.WorkflowFileIn`, which T-4236 widens, so here the queue needs its reason's words and its tests. `workflowOnMain` still compares one path, and calls the list in `flai/internal/workflow/operatoronly.go` itself. The help of `flai queue add` says a branch that changes the workflow file is refused: widen it in `flai/cmd/queue.go` and run `make flai-reference`. Both files are now among the touches.
- It waits for T-4237 too since 2027-01-02: both change the Go package `flai/cmd` and generate `docs/users/flai-reference.md`.
