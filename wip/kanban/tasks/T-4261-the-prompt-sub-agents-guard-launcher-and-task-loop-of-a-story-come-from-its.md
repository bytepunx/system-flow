---
id: T-4261
type: task
nature: feature
title: The prompt, sub-agents, guard, launcher, and task loop of a story come from its resolved role
status: backlog
parent: S-1005
owner: alex
created: 2026-12-17T21:14:12Z
updated: 2026-12-29T21:19:28Z
transitions: []
stream: S-1005
tags: [cli]
touches: [flai/internal/harness/harness.go, flai/internal/harness/harness_test.go, flai/internal/harness/adapters.go, flai/internal/serve/agents.go, flai/internal/serve/agents_start.go, flai/internal/serve/agents_restart.go, flai/internal/serve/agents_trigger_test.go, flai/internal/guard/roles.go, flai/internal/guard/roles_test.go, flai/internal/taskdone/taskdone.go, flai/internal/taskdone/taskdone_test.go, flai/internal/serve/agents_launch.go]
after: [T-4260]
usage:
  source: sum
  seconds: 0
  models: []
  strategic:
    - kind: orchestrator
      seconds: 12
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 8
          output: 45
          cache_read: 315025
          cache_write: 40398
          cost: 0.1327
---
# T-4261 The prompt, sub-agents, guard, launcher, and task loop of a story come from its resolved role

## Work

Point each reader at a story's resolved role in place of `story.md`: the render in `harness.go`, `subAgents` in `adapters.go`, the triggers and `auto_restarts` in `flai/internal/serve`: `look` in `agents_launch.go`, which reads `withProjectRestarts` once for the project today, the resumes and send backs in `agents_restart.go`, and `agents_start.go`; the guard's grants in `flai/internal/guard/roles.go`, and the loop in `taskdone.go`. Test a story on a second role: its prompt, sub-agents, grants, and loop are that role's, and a story with no role is worked as before. Waits for T-4260, whose resolution it calls.

## Done when

- The tests pass, and every existing test of each reader passes unchanged.
- Tests cover a story whose role's file is gone, which starts nothing, is granted nothing beyond the floor, and closes no task, each naming the file.

## Notes
