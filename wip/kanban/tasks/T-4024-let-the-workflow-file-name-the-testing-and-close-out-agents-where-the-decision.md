---
id: T-4024
type: task
nature: feature
title: Let the workflow file name the testing and close-out agents where the decision says, and validate that use
status: cancelled
parent: S-0952
owner: alex
created: 2026-12-11T19:15:15Z
updated: 2026-12-12T07:29:39Z
transitions:
  - to: cancelled
    at: 2026-12-12T07:29:39Z
    by: alex
stream: S-0952
tags: [cli]
touches: [flai/internal/workflow/workflow.go, flai/internal/workflow/runs.go, flai/internal/workflow/runs_test.go, flai/internal/workflow/validate.go, template/root/design/workflows/board.md]
after: [T-4022]
---
# T-4024 Let the workflow file name the testing and close-out agents where the decision says, and validate that use

## Work

Extend the workflow file's schema in `flai/internal/workflow/workflow.go` and `runs.go` so a state's `runs` or a transition names an agent as the decision gives, validate it in `validate.go` (a known agent, in a place it may run), and show it, commented or in use as the decision says, in the template's `design/workflows/board.md`. Waits for T-4022, whose decision it implements; runs beside T-4023, with no file in common.

## Done when

`runs_test.go` covers the parse, the validation's findings, and the baseline file, and `flai test` passes on `flai/internal/workflow` and the template tier.

## Notes
- 2026-12-12T07:29:39Z: moved to cancelled: S-0952 cancelled: deferring this feature until a later time when it is clearly beneficial
