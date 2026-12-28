---
id: T-4490
type: task
nature: improvement
title: The Rebase and resolve job puts a container story's worktree pointers right before its sync
status: done
parent: S-1057
owner: alex
created: 2026-12-23T21:00:01Z
updated: 2026-12-26T00:01:43Z
transitions:
  - to: ready
    at: 2026-12-25T23:50:57Z
    by: agent-S-1057
  - to: in-progress
    at: 2026-12-25T23:51:00Z
    by: agent-S-1057
  - to: done
    at: 2026-12-26T00:01:43Z
    by: agent-S-1057
stream: S-1057
tags: [cli]
touches: [flai/internal/serve/resolvejob.go, flai/internal/serve/resolvejob_test.go, flai/internal/serve/statejob_test.go]
after: [T-4489]
usage:
  source: log
  seconds: 643
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 243
      output: 11157
      cache_read: 2614775
      cache_write: 150100
      cost: 1.7588
  strategic:
    - kind: orchestrator
      seconds: 11
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 5
          output: 32
          cache_read: 149588
          cache_write: 31818
          cost: 0.0687
---
# T-4490 The Rebase and resolve job puts a container story's worktree pointers right before its sync

## Work

In `flai/internal/serve/resolvejob.go`, call T-4489's repair before the job's first host step for a container story, where it now checks `gitPointers` before its sync. Keep the `gitPointers` checks before each later step. Write the repair to the job's log as the close-out does.

The repair goes in `branchRebase.rebase`, which the validating lane's state job (`statejob.go`) runs too, so it reaches that job with no change to `statejob.go` (TH-1614).

## Done when

- [ ] Tests in `resolvejob_test.go` cover a pointer put right before the sync, and a change between the sync and the close-out still refused.
- [ ] A test in `statejob_test.go` shows a state job putting a container story's pointers right before its rebase.

## Notes

Second layer, beside T-4491.
