---
id: T-4395
type: task
nature: improvement
title: The image threads and errors carry Make the image
status: backlog
parent: S-1033
owner: alex
created: 2026-12-23T03:53:00Z
updated: 2026-12-23T03:53:00Z
transitions: []
stream: S-1033
tags: [cli]
touches: [flai/internal/serve/imagejob.go, flai/internal/serve/imagejob_test.go, flai/internal/serve/container.go, flai/internal/serve/container_test.go]
after: [T-4392]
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
