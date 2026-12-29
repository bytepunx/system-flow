---
id: T-4236
type: task
nature: feature
title: An acceptance of a story that changes the story role or a sub-agent role file is the operator's alone
status: backlog
parent: S-1000
owner: alex
created: 2026-12-17T21:12:13Z
updated: 2026-12-29T21:18:43Z
transitions: []
stream: S-1000
tags: [cli]
touches: [flai/internal/workflow/operatoronly.go, flai/internal/workflow/operatoronly_test.go, flai/internal/preview/accept.go, flai/internal/preview/accept_workflow_test.go, flai/internal/preview/orchestrator.go, flai/cmd/accept.go]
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
# T-4236 An acceptance of a story that changes the story role or a sub-agent role file is the operator's alone

## Work

Widen the operator-only rule `flai/internal/preview/accept.go` applies to `design/workflows/board.md` (`res.WorkflowFile`, `operatorOnly`, `ChangesWorkflowFile`) to the files the ADR names, through one helper the queue and the dashboard's save can call. Keep the orchestrator's block in `orchestrator.go` and its use in `flai/cmd/accept.go` naming the file. Waits for no task.

## Done when

- `flai accept --dry-run` by the orchestrator lists the blocker for a story changing `story.md`, `explore.md`, or `verify.md`, and the operator's acceptance passes; `accept_workflow_test.go` covers each file.
- Tests cover a story that changes none of the files, which has no such blocker, and a branch whose changes git cannot read, which is treated as it is for `board.md` today.

## Notes

- Planning (planner-S-1000): put the helper in `flai/internal/workflow/operatoronly.go`, beside `workflow.Rel`, with its test. `flai/internal/preview` imports `flai/internal/mergequeue`, so T-4239 cannot call a helper in `preview` without an import cycle. `workflow` is imported by `preview`, `mergequeue`, `docedit`, and `upgrade` already and imports none of them.
- Planner (planner-E-0040, 2026-12-29): the helper answers for what S-0997's ADR names, which may be every file under `design/workflows/` (I-0514). `flai/cmd/accept.go` and `flai/internal/preview/accept.go` were split and gained actions beside their refusals (ADR-0402); `operatorOnly`, `ChangesWorkflowFile`, and their callers kept their names.
