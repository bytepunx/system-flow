---
id: T-4371
type: task
nature: improvement
title: A conflicted rebase of a story in review goes to the merger with the story kept in review, and the lane holds the story until it is settled
status: done
parent: S-1029
owner: alex
created: 2026-12-23T03:38:27Z
updated: 2026-12-23T04:43:44Z
transitions:
  - to: ready
    at: 2026-12-23T03:49:19Z
    by: agent-S-1029
  - to: in-progress
    at: 2026-12-23T03:49:19Z
    by: agent-S-1029
  - to: done
    at: 2026-12-23T04:43:44Z
    by: agent-S-1029
stream: S-1029
tags: [cli]
touches: [flai/internal/serve/resolvejob.go, flai/internal/serve/resolvejob_test.go, flai/internal/serve/merger.go, flai/internal/serve/merger_test.go, flai/internal/mergequeue/eligible.go, flai/internal/mergequeue/eligible_test.go, flai/internal/serve/verifyjob.go, flai/internal/serve/verifyjob_test.go]
after: [T-4369]
usage:
  source: log
  seconds: 3265
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 662
      output: 73813
      cache_read: 15792492
      cache_write: 572303
      cost: 7.7132
---
# T-4371 A conflicted rebase of a story in review goes to the merger with the story kept in review, and the lane holds the story until it is settled

## Work

Criterion 3, the merger half. It waits for T-4369, whose ADR decides where the story stays and what holds it.

- In `flai/internal/serve/resolvejob.go`, `handToMerger` records the rebase merge (`upgrade.RecordRebase`) while `mergerCanRun`. Today `settle` then sends the story back to in-progress all the same, the ADR-0400 §5 rebase-and-resolve row. Keep the story in review instead, with its approval, and open no thread to the operator. The job's outcome names the merge.
- Once every file of the merge is approved, the rebase must continue and the story be closed out again while it stays in review. Find what continues it today (`mergerWatch.lookRebases` in `flai/internal/serve/merger.go`, and the next `flai stream sync`). Make flai serve ask for the story's rebase and resolve again once the merge is ready, so that the job continues the rebase and closes the story out.
- Add an eligibility reason in `ComputeWith` (`flai/internal/mergequeue/eligible.go`), beside `openThreads`, that holds a story from the lane while its rebase merge is open, or while its close-out has not passed at its branch's head since. The lane passes over a story that is not eligible and keeps its place, so nothing in `lane.go` should need to change.
- The fallback while the merger cannot run is T-4373's. Leave it as it is here.

## Done when

- A resolve-job test shows a conflicted rebase with the merger able to run: the merge is recorded, the story stays in review, its approval is kept, and no thread is opened.
- A test shows the job asked again once the merge's files are approved, continuing the rebase and passing the close-out, with the story still in review.
- An `eligible_test.go` test shows the new reason while the merge is open and while the close-out has not passed, and none once it has.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-S-1029.
