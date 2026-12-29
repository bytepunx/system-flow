---
id: T-4239
type: task
nature: feature
title: The merge queue and the dashboard's save hold the story role and sub-agent role files as they hold the board's
status: backlog
parent: S-1000
owner: alex
created: 2026-12-17T21:12:24Z
updated: 2026-12-29T21:18:46Z
transitions: []
stream: S-1000
tags: [cli]
touches: [flai/internal/mergequeue/eligible.go, flai/internal/mergequeue/eligible_test.go, flai/internal/docedit/docedit.go, flai/internal/docedit/docedit_test.go]
after: [T-4236]
usage:
  source: sum
  seconds: 0
  models: []
  strategic:
    - kind: orchestrator
      seconds: 4
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 3
          output: 22
          cache_read: 102480
          cache_write: 28395
          cost: 0.0476
---
# T-4239 The merge queue and the dashboard's save hold the story role and sub-agent role files as they hold the board's

## Work

Make `changesWorkflowFile` in `flai/internal/mergequeue/eligible.go` and `workflowOnMain` in `flai/internal/docedit/docedit.go` call the helper T-4236 writes, so the queue never batches a story changing those files and names why, and the dashboard's saves refuse them on main and take them on a story's branch. Waits for T-4236, whose helper it calls.

## Done when

- `eligible_test.go` and `docedit_test.go` cover each file, a story and a save that change none of them, and a save on main that is refused with nothing written.

## Notes

- Planning (planner-S-1000): the helper is in `flai/internal/workflow/operatoronly.go`, which both packages import already. `flai doc save` and `flai file save` both reach `workflowOnMain`, so the host API needs no change.
