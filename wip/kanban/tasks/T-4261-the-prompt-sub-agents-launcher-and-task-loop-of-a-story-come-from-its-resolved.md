---
id: T-4261
type: task
nature: feature
title: The prompt, sub-agents, launcher, and task loop of a story come from its resolved role
status: backlog
parent: S-1005
owner: alex
created: 2026-12-17T21:14:12Z
updated: 2026-12-31T22:46:17Z
transitions: []
stream: S-1005
tags: [cli]
touches: [flai/internal/harness/harness.go, flai/internal/harness/harness_test.go, flai/internal/harness/adapters.go, flai/internal/serve/agents.go, flai/internal/serve/agents_start.go, flai/internal/serve/agents_restart.go, flai/internal/serve/agents_trigger_test.go, flai/internal/taskdone/taskdone.go, flai/internal/taskdone/taskdone_test.go, flai/internal/serve/agents_launch.go]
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
# T-4261 The prompt, sub-agents, launcher, and task loop of a story come from its resolved role

## Work

Point each reader but the guard at a story's resolved role in place of `story.md`: the render in `harness.go`, `subAgents` in `adapters.go`, the triggers and `auto_restarts` in `flai/internal/serve`: `look` in `agents_launch.go`, which reads `withProjectRestarts` once for the project today, the resumes and send backs in `agents_restart.go`, and `agents_start.go`; and the loop in `taskdone.go`. Test a story on a second role: its prompt, sub-agents, and loop are that role's, and a story with no role is worked as before. Waits for T-4260, whose resolution it calls. The guard is T-4859's.

## Done when

- The tests pass, and every existing test of each reader passes unchanged.
- Tests cover a story whose role's file is gone, which starts nothing and closes no task, each naming the file.

## Notes

- The guard's four files, its part of the Work, and its test moved to T-4859 on 2026-12-31 (planner-S-1005), as confirmed on TH-1721.
- `flai task done` runs in the story's worktree, whose role files and manifest the agent may edit. Read the role from the copy S-0997's ADR names, as S-1004 does for `story.md`, and the story and its epic from the main checkout's `wip/`.
