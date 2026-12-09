---
id: T-3847
type: task
nature: improvement
title: Reproduce I-0433 as failing tests of the issue merge and of a story's sync after it closes its issue
status: done
parent: S-0912
owner: alex
created: 2026-12-09T05:06:30Z
updated: 2026-12-09T16:56:17Z
transitions:
  - to: ready
    at: 2026-12-09T16:34:15Z
    by: agent-S-0912
  - to: in-progress
    at: 2026-12-09T16:34:17Z
    by: agent-S-0912
  - to: done
    at: 2026-12-09T16:56:17Z
    by: agent-S-0912
stream: S-0912
tags: [flai, sync, issues, tests]
touches: [flai/internal/issues/merge_test.go, flai/cmd/stream_sync_test.go]
usage:
  source: log
  seconds: 1320
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 161
      output: 4193
      cache_read: 2922607
      cache_write: 51236
      cost: 0.9962
---
# T-3847 Reproduce I-0433 as failing tests of the issue merge and of a story's sync after it closes its issue

## Work

Write the tests that show I-0433 before anything is fixed, so the fix is chosen from what they show. It waits for no task.

- In `flai/internal/issues/merge_test.go`, merge three versions of one open issue as S-0859 had I-0425: the base with an empty `## Remediation`; main adding `Story S-nnnn remediates this issue, created from it at <ts>.` there and a later `updated`, as `flai/internal/issues/stories.go` writes it; the branch closing it with `issues.Close`, which sets `status: closed` and `updated` and appends `Closed <ts>: <reason>`. Assert the merged file holds both Remediation lines, main's first, `status: closed`, and the later `updated`. Add a case where the branch also adds an instance, and one where both sides add different text to `## Description`, which must still refuse.
- In `flai/cmd/stream_sync_test.go`, beside `testSyncMergesAnIssueBothSidesBumped`, sync a story branch that closed an issue with `flai issue close` while main wrote the remediates line on it since the branch's base, and assert the sync finishes with no stop and the merged issue file as above.
- Mark each test that fails today with `t.Skip` naming I-0433, so the packages stay green until the fix; T-3850's fix removes the skip.

## Done when

- The tests exist, fail without their skip for the reason I-0433 names, and `flai test flai/internal/issues flai/cmd` passes with the skips.
- This task's Notes say which part `Merge` refuses today (the body after `## Instances`, or anything else) in the words of its error.

## Notes

- `Merge` refuses today with `issue file not merged: I-0001: the two sides changed the body after its Instances section differently; merge the file by hand`. It names the tail alone: `status`, changed on the branch only, and `updated`, which takes the later side, do not stop it, as the planner judged against I-0433's instance.
- Tests added, skipped until T-3850: `TestMergeKeepsTheRemediatesLineMainWroteAndTheBranchsClose`, `TestMergeKeepsTheRemediatesLineMainWroteAndTheBranchsBumpAndClose` (`merge_test.go`), and `testSyncMergesTheBranchsCloseWithTheRemediatesLineMainWrote` (`stream_sync_test.go`, run from `TestAsTester`). Each failed with its skip removed: the two unit tests with the error above, the sync with `ok: false` and the issue file in conflict.
- Added, not skipped, passing today: `TestMergeRefusesARemediationLineBothSidesChangedDifferently`, a Remediation line both sides change by the same word differently, which must keep refusing. The existing `description` case of `TestMergeRefusesWhatBothSidesChangedDifferently` covers the head.
- Main's line first is asserted with main as ours, as a rebase calls `Merge`; with the sides swapped only both lines are asserted.
