---
id: T-4025
type: task
nature: feature
title: Run the testing or close-out agent where the workflow file names it, on its harness and model, and record its run
status: cancelled
parent: S-0952
owner: alex
created: 2026-12-11T19:15:20Z
updated: 2026-12-12T07:29:39Z
transitions:
  - to: cancelled
    at: 2026-12-12T07:29:39Z
    by: alex
stream: S-0952
tags: [cli]
touches: [flai/internal/serve/statejob.go, flai/internal/serve/statejob_test.go]
after: [T-4023, T-4024]
---
# T-4025 Run the testing or close-out agent where the workflow file names it, on its harness and model, and record its run

## Work

In `flai/internal/serve/statejob.go`, start the named agent where the workflow file names it, on the harness and model its block resolves to, with what the decision says it is given; record its run and outcome as the decision says; and run nothing for a disabled agent, saying so in the job's record. Waits for T-4023 and T-4024, whose agent blocks and workflow schema it reads.

## Done when

`statejob_test.go` covers a run started, its outcome recorded, and a disabled agent skipped, with a fake harness, and `flai test` passes on `flai/internal/serve`.

## Notes
- 2026-12-12T07:29:39Z: moved to cancelled: S-0952 cancelled: deferring this feature until a later time when it is clearly beneficial
