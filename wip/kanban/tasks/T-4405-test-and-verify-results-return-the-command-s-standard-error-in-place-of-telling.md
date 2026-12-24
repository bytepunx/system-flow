---
id: T-4405
type: task
nature: improvement
title: Test and verify results return the command's standard error in place of telling the operator to run it on the host
status: done
parent: S-1035
owner: alex
created: 2026-12-23T03:54:33Z
updated: 2026-12-24T17:53:01Z
transitions:
  - to: ready
    at: 2026-12-24T17:16:46Z
    by: agent-S-1035
  - to: in-progress
    at: 2026-12-24T17:16:46Z
    by: agent-S-1035
  - to: done
    at: 2026-12-24T17:53:01Z
    by: agent-S-1035
stream: S-1035
tags: [cli]
touches: [flai/internal/hostapi/writes_describe.go, flai/internal/hostapi/writes_describe_test.go]
after: [T-4496]
usage:
  source: log
  seconds: 2175
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 42
      output: 5221
      cache_read: 1002683
      cache_write: 40388
      cost: 0.5367
---
# T-4405 Test and verify results return the command's standard error in place of telling the operator to run it on the host

## Work

Criterion 3. It waits for nothing in this story.

- `testResult` (`flai/internal/hostapi/writes_describe.go`, about line 417), `verifyResult` (453), and `verifyStored` (462) say to run `flai test --json` or `flai verify --json` on the host to see why. Return the run's standard error, its last lines up to a bound, in the result instead.
- Lines 403 and 410 (`worktreeDir`) name commands too: settle them as S-1030 placed them.

## Done when

- Tests in the new `writes_describe_test.go` cover a failed parse with standard error returned, the bound, and an empty standard error.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0043.
