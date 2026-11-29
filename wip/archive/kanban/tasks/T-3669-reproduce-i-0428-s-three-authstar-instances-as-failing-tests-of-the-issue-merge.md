---
id: T-3669
type: task
nature: improvement
title: Reproduce I-0428's three authstar instances as failing tests of the issue merge and the undone check
status: done
parent: S-0860
owner: alex
created: 2026-11-29T08:00:05Z
updated: 2026-11-29T08:53:07Z
transitions:
  - to: ready
    at: 2026-11-29T08:27:47Z
    by: agent-S-0860
  - to: in-progress
    at: 2026-11-29T08:27:48Z
    by: agent-S-0860
  - to: done
    at: 2026-11-29T08:53:07Z
    by: agent-S-0860
stream: S-0860
tags: [flai, sync, issues, tests]
touches: [flai/internal/issues/merge_test.go, flai/cmd/stream_sync_test.go]
usage:
  source: log
  seconds: 1519
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 70
      output: 23767
      cache_read: 4424988
      cache_write: 267893
      cost: 2.9187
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

- `TestMergeCountsTheInstancesBothSidesAdded` in `merge_test.go` has five cases. `Merge` counts every instance right today:
  - Instance 1, base 7, main +1, branch +2: count 10 for 10 instances, in one commit or two.
  - Instance 2, one bump on each side: count 11 for 11 instances.
  - Instance 3, with only the branch moving `first_reported`: count 16 and the branch's earlier `first_reported`.
  - So the counts of 9 and 10 seen in authstar came from a hand merge or an older flai, and `mergedTally` needs no change.
- `Merge` fails only one case: both sides moved `first_reported`. It refuses with `the two sides changed first_reported differently` and leaves the stop to the agent. That case is skipped for T-3670.
- `testSyncRecordsNoUndoneIssueTheAgentMergedByHand` in `stream_sync_test.go` makes the stop the agent resolves. Both sides change the issue's Description line differently and the agent resolves it by hand. The continued sync then records main's `count:`, `last_reported:`, and `updated:` lines as undone. That is the undone check alone, and the test is skipped for T-3671. It needs real git, so it runs under the integration tier only, as the other tests in `TestAsTester` do.
- Each test was run without its skip and failed for the reason I-0428 names. `flai test flai/internal/issues flai/cmd` passed with the skips in place.
