---
id: T-4774
type: task
nature: remediation
title: A short round-trip test holds that a repository's items are judged by its own workflow, reproducing I-0504
status: done
parent: S-1108
owner: alex
created: 2026-12-30T15:28:07Z
updated: 2027-01-01T00:10:09Z
transitions:
  - to: ready
    at: 2027-01-01T00:08:48Z
    by: system-flow
  - to: in-progress
    at: 2027-01-01T00:08:48Z
    by: system-flow
  - to: done
    at: 2027-01-01T00:10:09Z
    by: agent-S-1108
stream: S-1108
tags: [cli, tests]
touches: [flai/internal/workitem/workitem_test.go]
usage:
  source: log
  seconds: 81
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-6
      input: 10
      output: 2281
      cache_read: 983519
      cache_write: 67243
      cost: 0.7803
---
# T-4774 A short round-trip test holds that a repository's items are judged by its own workflow, reproducing I-0504

## Work

Waits for no task.

The cause is already gone from main: S-1016's commit d8f9e497e made `roundTripProblems` in `flai/internal/workitem/workitem_test.go` take a workflow and judge each item with `ValidateIn`, and `TestRoundTripRepositoryItems` passes the repository's `r.Flow()`. The only test that would catch a return to the baseline is `TestRoundTripRepositoryItems` itself. It skips under `-short`, so it first runs in the validating lane.

1. Confirm the fix: run `TestRoundTripRepositoryItems` without `-short`. If it fails on a state, fix that first and say so in the narrative's `## Decisions`.
2. Add a test beside the other round-trip tests that runs under `-short`. Make a project with `newProject`, and set its `Workflow` to the one parsed from `../workflow/testdata/validating-board.md`, as `TestLoadBoardGivesTheLaneTheLimitOneWhenTheBoardSetsNone` in `boardview_test.go` does. Save a story whose history goes through `validating` to `done`, as S-1015's archived file does, and list the items.
3. Check `roundTripProblems` twice on that list: with `r.Flow()`, and with `workflow.Baseline()`. Name I-0504 in the test's comment.

Change no code outside the test file.

## Done when

- [ ] `TestRoundTripRepositoryItems` passes without `-short` on this repository
- [ ] The new test runs under `-short`, and finds no problem when the items are judged by the project's own workflow
- [ ] Its failure case holds: judged by the baseline, the same item gives one problem, which names `"validating"` as a state that cannot be entered
- [ ] The new test fails when `roundTripProblems` is put back to `it.Validate()`, checked once by hand and not committed
- [ ] `flai test flai/internal/workitem/workitem_test.go` passes

## Notes
