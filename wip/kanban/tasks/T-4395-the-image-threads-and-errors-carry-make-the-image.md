---
id: T-4395
type: task
nature: improvement
title: The image threads and errors carry Make the image
status: done
parent: S-1033
owner: alex
created: 2026-12-23T03:53:00Z
updated: 2026-12-24T07:02:20Z
transitions:
  - to: ready
    at: 2026-12-24T06:41:42Z
    by: agent-S-1033
  - to: in-progress
    at: 2026-12-24T06:41:43Z
    by: agent-S-1033
  - to: done
    at: 2026-12-24T07:02:20Z
    by: agent-S-1033
stream: S-1033
tags: [cli]
touches: [flai/internal/serve/imagejob.go, flai/internal/serve/imagejob_test.go, flai/internal/serve/container.go, flai/internal/serve/container_test.go, flai/internal/serve/plan_test.go, flai/internal/serve/checks_test.go, flai/internal/serve/verifyjob_test.go, flai/internal/serve/checks.go, flai/internal/serve/verifyjob_container.go]
after: [T-4392]
usage:
  source: log
  seconds: 1237
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 308
      output: 27269
      cache_read: 5385547
      cache_write: 239831
      cost: 2.9818
---
# T-4395 The image threads and errors carry Make the image

## Work

Criteria 3 and 5. It waits for T-4392, whose constructors it uses.

- `ImageJobError.Error` (`flai/internal/serve/imagejob.go`, about line 115): give the error its action, as the ADR decides an error carries one, so that the thread or refusal it reaches carries `images.ensure`.
- `imageJudgement.byHand` (`container.go`, about line 183) and `containerImageJudged` (about line 298): the same.
- Rewrite the operator's words without `flai image ensure`.

## Done when

- Tests in `imagejob_test.go` and `container_test.go` find the action.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0043.
