---
id: T-3669
type: task
nature: improvement
title: Reproduce I-0428's three authstar instances as failing tests of the issue merge and the undone check
status: in-progress
parent: S-0860
owner: alex
created: 2026-11-29T08:00:05Z
updated: 2026-11-29T08:27:48Z
transitions:
  - to: ready
    at: 2026-11-29T08:27:47Z
    by: agent-S-0860
  - to: in-progress
    at: 2026-11-29T08:27:48Z
    by: agent-S-0860
stream: S-0860
tags: [flai, sync, issues, tests]
touches: [flai/internal/issues/merge_test.go, flai/cmd/stream_sync_test.go]
---
# T-3669 Reproduce I-0428's three authstar instances as failing tests of the issue merge and the undone check

## Work

Write the tests that show I-0428 before anything is fixed, so the fix is chosen from what they show. It waits for no task.

- In `flai/internal/issues/merge_test.go`, merge three versions of one issue as each authstar instance had them: base count 7, main bumping it to 8 with one instance, the branch to 9 with two; main at 10 and the branch adding one instance at 10; the branch raising 14 to 15 and moving `first_reported` earlier while main bumps it too. Assert the merged count, cost, `first_reported`, and `last_reported`, and say in the test's comment which of them `Merge` gets wrong today, if any.
- In `flai/cmd/stream_sync_test.go`, beside `TestSyncFilesMergeTheIssueFilesAndGenerateTheADRIndex`, sync a story branch that bumps an issue main bumped since the branch's old base, and assert that the sync records no path as undoing main's change. Today it records the issue file, because main's `count:` line is replaced.
- Mark each test that fails today with `t.Skip` naming I-0428, so the packages stay green until the fix; the task that fixes it removes the skip.

## Done when

- The tests exist, fail without their skip for the reason I-0428 names, and `go test ./internal/issues/ ./cmd/` passes with the skips.
- This task's Notes say which instance is a wrong count from `Merge` and which is the undone check alone.

## Notes
