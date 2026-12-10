---
id: T-3878
type: task
nature: improvement
title: The acceptance's gates and the merge queue's eligibility read verify's when on the transition they judge
status: done
parent: S-0917
owner: alex
created: 2026-12-09T05:07:30Z
updated: 2026-12-09T22:26:34Z
transitions:
  - to: ready
    at: 2026-12-09T21:55:09Z
    by: agent-S-0917
  - to: in-progress
    at: 2026-12-09T21:55:09Z
    by: agent-S-0917
  - to: done
    at: 2026-12-09T22:26:33Z
    by: agent-S-0917
stream: S-0917
tags: [flai]
touches: [flai/cmd/accept_suites_test.go, flai/internal/preview/accept.go, flai/internal/preview/accept_test.go, flai/internal/mergequeue/eligible.go, flai/internal/mergequeue/eligible_test.go, flai/internal/mergequeue/batch_test.go, flai/internal/verify/behindmain.go, flai/internal/verify/behindmain_test.go, flai/internal/workitem/transition.go, flai/internal/workitem/transition_test.go]
after: [T-3871]
usage:
  source: log
  seconds: 1884
  estimated: true
  priced_by: estimate
  models:
    - model: claude-opus-5-5
      input: 435
      output: 52468
      cache_read: 7135552
      cache_write: 515739
      cost: 5.2917
---
# T-3878 The acceptance's gates and the merge queue's eligibility read verify's when on the transition they judge

## Work

It waits for T-3871, whose method answers the suites a transition needs for a story. It runs beside T-3874 and T-3880, whose files it does not touch.

- `workitem.AcceptSuites`, in `transition.go`, answers the suites the acceptance's transition needs for the story under its `when`.
- Where that transition gives `when`, the gates read it: `verifySuitesGate` and `queueTiersNotRun` in `flai/internal/preview/accept.go`, `verify_behind_main` in `behindmain.go`, `flai accept`'s own check and batch path in `flai/cmd/accept.go`, and the merge queue's eligibility in `eligible.go`.
- `verify_at.batch` takes no `when` (unless T-3867's ADR decides otherwise), so the batch, `BatchSuites` in `batch.go`, runs what it runs today. Keep `batch_test.go`'s tests passing to show it.
- Test each gate with an acceptance transition that gives `when`, for a story it matches and one it does not.

## Done when

- The gates' tests for a matching and a non-matching story pass in `transition_test.go`, `accept_suites_test.go`, `accept_test.go`, `eligible_test.go`, and `behindmain_test.go`.
- An acceptance transition with no `when` gates as before; the existing tests pass unchanged, `batch_test.go`'s among them.
- `flai test` passes on the changed paths.

## Notes
