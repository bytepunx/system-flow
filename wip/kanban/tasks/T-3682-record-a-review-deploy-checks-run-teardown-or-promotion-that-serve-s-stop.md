---
id: T-3682
type: task
nature: remediation
title: Record a review deploy, checks run, teardown, or promotion that serve's stop cancels as interrupted, send nothing back, and run it again at the next serve's look
status: done
parent: S-0862
owner: alex
created: 2026-11-29T08:53:01Z
updated: 2026-11-29T09:59:21Z
transitions:
  - to: ready
    at: 2026-11-29T09:07:03Z
    by: agent-S-0862
  - to: in-progress
    at: 2026-11-29T09:07:03Z
    by: agent-S-0862
  - to: done
    at: 2026-11-29T09:59:21Z
    by: agent-S-0862
stream: S-0862
tags: []
touches: [flai/internal/serve/kluster.go, flai/internal/serve/kluster_test.go, flai/internal/serve/checks.go, flai/internal/serve/checks_test.go, flai/internal/kluster/deploy.go, flai/internal/kluster/deploy_test.go]
after: [T-3681]
usage:
  source: log
  seconds: 3138
  estimated: true
  priced_by: estimate
  models:
    - model: claude-opus-5-5
      input: 118
      output: 667
      cache_read: 9269195
      cache_write: 906599
      cost: 3.9567
---
# T-3682 Record a review deploy, checks run, teardown, or promotion that serve's stop cancels as interrupted, send nothing back, and run it again at the next serve's look

## Work

Build the interrupted outcome T-3681's ADR decides, on the kluster pass's own jobs. It waits for T-3681, whose ADR it builds.

- Give the kluster pass's context a cause when serve stops, and have `checks.go` (`RunChecksAs`, `runOneCheck`) end a run that cause cancels `interrupted`, apart from `cancelled` by `flai checks cancel` and `timed-out`.
- In `kluster.go`, have `runChecks`, `deploy`, `teardown`, and `promote` take an interrupted run as no failure: no `kluster checks failed` warning, no failure thread, no `sendBack`, and no tried entry at the head, so `lookReview` queues the review deploy or checks again after the restart.
- In `kluster/deploy.go`, record a deploy serve's stop cut as `interrupted` in the namespace's record, not as a failed step.
- Reproduce I-0431 first in `kluster_test.go`: a review checks run whose context serve's stop cancels sends the story back today; the test then shows the story stays in review and the next look runs the checks again. Add a deploy test in `deploy_test.go` and a cancel-cause test in `checks_test.go`.

## Done when

- The reproducing test fails before the change and passes after it.
- An operator's `flai checks cancel` and a timeout behave as before, each with a test.
- `flai test` passes on the changed paths.

## Notes
