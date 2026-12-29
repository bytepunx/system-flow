---
id: T-4256
type: task
nature: feature
title: flai task done and task_done run the steps the story's role names, in its order
status: backlog
parent: S-1004
owner: alex
created: 2026-12-17T21:13:46Z
updated: 2026-12-29T21:19:21Z
transitions: []
stream: S-1004
tags: [cli]
touches: [flai/internal/taskdone/taskdone.go, flai/internal/taskdone/taskdone_test.go, flai/cmd/task_done.go, flai/cmd/task_done_test.go, flai/internal/mcpserver/task.go, docs/users/flai-reference.md]
after: [T-4255]
usage:
  source: sum
  seconds: 0
  models: []
  strategic:
    - kind: orchestrator
      seconds: 3
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 2
          output: 12
          cache_read: 70477
          cache_write: 16132
          cost: 0.0316
---
# T-4256 flai task done and task_done run the steps the story's role names, in its order

## Work

Make `taskdone.Run` read the loop from the project's story role, else the baseline, and run its steps in its order, stopping at the first that fails as today. Name a step left out in the answer, in `flai/cmd/task_done.go`'s printers and in the MCP tool's text in `flai/internal/mcpserver/task.go`. Test that the baseline gives today's result step for step, and that a `story.md` without `check` skips it and says so. Waits for T-4255, whose baseline loop it runs.

## Done when

- The tests pass, and every existing `taskdone` and `task_done` test passes unchanged.
- Tests cover a step that fails, which stops the loop at its place in the role's order, and a `story.md` that does not parse, which closes nothing and names the file.

## Notes

- Planner-S-1004: `Run` holds the steps as a slice literal over the step constants. `taskDoneInstructions` in `task.go` says "all seven in that order" and reaches the MCP instructions through `server.go` and `folder.go`. `docs/users/flai-reference.md` is generated from `task_done.go`'s Short and Long: run `make flai-reference` after changing them, or `TestReferenceIsCurrent` fails.
