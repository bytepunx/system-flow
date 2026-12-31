---
id: T-4822
type: task
nature: improvement
title: The roles' and passes' methods on the launcher become functions over what it exports
status: backlog
parent: S-1122
owner: agent
created: 2026-12-31T13:02:45Z
updated: 2026-12-31T13:02:45Z
transitions: []
stream: S-1122
tags: [cli]
touches: [flai/internal/serve/agents_launch.go, flai/internal/serve/agents_start.go, flai/internal/serve/starved.go, flai/internal/serve/plan.go, flai/internal/serve/role.go, flai/internal/serve/orchestrate.go, flai/internal/serve/curate.go, flai/internal/serve/analyze.go, flai/internal/serve/merger.go, flai/internal/serve/readyempty.go, flai/internal/serve/refused_thread.go, flai/internal/serve/checks_thread.go, flai/internal/serve/thread_sendback.go, flai/internal/serve/dated_block.go, flai/internal/serve/kinds.go, flai/internal/serve/serve.go]
usage:
  source: sum
  seconds: 0
  models: []
  strategic:
    - kind: orchestrator
      seconds: 17
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 0
          output: 13
          cache_read: 104227
          cache_write: 2859
          cost: 0.1376
---
# T-4822 The roles' and passes' methods on the launcher become functions over what it exports

## Work

Criterion 2, made ready inside `serve`. It waits for nothing.

27 methods on `launcher` stand in the roles' files, 11 in the files of threads and dated blocks, and one in `kinds.go`. A package split cannot keep them. Turn each into a function, or into a method on a type of the part that owns it, that takes what it needs of the launcher. Decide from them what the launcher offers: which fields become methods, and which decisions a role passes in. Move no file yet.

Do the other direction too. The launcher's files use names of the roles, such as `Plan`, `Analyze`, `Curate`, `Merge`, and `readyNotHeldOnAfter`. Have `serve` pass each in as a function when the launcher is made.

## Done when

- No file outside the launcher's own declares a method on `launcher`, `AgentConfig`, or `AgentRun`, and none reads an unexported field of theirs.
- No launcher file names a function of a role, a kluster, or a job file.
- The tests of `./internal/serve` pass unchanged, those that need real git too.

## Notes
