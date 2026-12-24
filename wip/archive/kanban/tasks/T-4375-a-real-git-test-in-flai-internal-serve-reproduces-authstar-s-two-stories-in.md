---
id: T-4375
type: task
nature: improvement
title: A real-git test in flai/internal/serve reproduces authstar's two stories in review that add lines at the same place
status: done
parent: S-1029
owner: alex
created: 2026-12-23T03:39:04Z
updated: 2026-12-23T06:36:19Z
transitions:
  - to: ready
    at: 2026-12-23T05:51:56Z
    by: agent-S-1029
  - to: in-progress
    at: 2026-12-23T05:51:56Z
    by: agent-S-1029
  - to: done
    at: 2026-12-23T06:36:18Z
    by: agent-S-1029
stream: S-1029
tags: [cli]
touches: [flai/internal/serve/landrebase_test.go, flai/internal/serve/autoresolve.go, flai/internal/serve/autoresolve_test.go, flai/internal/serve/verifyjob.go]
after: [T-4370, T-4374]
usage:
  source: log
  seconds: 2662
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 630
      output: 70638
      cache_read: 15342662
      cache_write: 558376
      cost: 7.5335
---
# T-4375 A real-git test in flai/internal/serve reproduces authstar's two stories in review that add lines at the same place

## Work

Criterion 6. It waits for T-4370, the rebase of a story in review, and for T-4374, the lane's entry. Through T-4374 it also waits for T-4371 and T-4373, the merger and the agent. The test exercises all of them together.

- Write `flai/internal/serve/landrebase_test.go` with real git, following `goStopLab` and `streamSync` in `resolvejob_test.go` and `conflictedStoryInReview` in `flai/cmd/accept_conflict_test.go`. Use a workflow with the validating lane at limit 1.
- Set up two stories in review, both approved, each adding a line at the same place in one shared file, as authstar's S-0135 and S-0136 did in `ci.yml`. Land the first.
- Assert that the second is asked for its rebase at the new head while in review. Its conflict is recorded as a rebase merge with the merger able to run, and goes to its agent's thread with the merger off. It never moves to in-progress. Once the merge is approved, or the agent's fix is made, and its close-out passes, the lane pulls it and its entry rebase finds it already over the first.
- Cover both cases, the merger on and the merger off, as subtests.

## Done when

- `landrebase_test.go` passes for both cases, and fails if either story is moved to in-progress.
- `flai test` on the changed path passes.

## Notes

Drafted by planner-S-1029.
