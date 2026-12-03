---
id: T-3697
type: task
nature: feature
title: flai serve asks for rebase and resolve on its own for a review story behind main
status: done
parent: S-0867
owner: alex
created: 2026-12-03T20:51:05Z
updated: 2026-12-03T21:16:19Z
transitions:
  - to: ready
    at: 2026-12-03T20:52:09Z
    by: agent-S-0867
  - to: in-progress
    at: 2026-12-03T20:52:10Z
    by: agent-S-0867
  - to: done
    at: 2026-12-03T21:16:19Z
    by: agent-S-0867
stream: S-0867
tags: []
touches: [flai/internal/serve/autoresolve.go, flai/internal/serve/autoresolve_test.go, flai/internal/serve/verifyjob.go, flai/internal/serve/resolvejob.go, flai/internal/serve/serve.go, flai/internal/serve/resolvejob_test.go]
usage:
  source: log
  seconds: 1449
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 105
      output: 34419
      cache_read: 7089282
      cache_write: 277482
      cost: 3.689
  strategic:
    - kind: orchestrator
      seconds: 4
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 1
          output: 6
          cache_read: 17145
          cache_write: 514
          cost: 0.0058
---
# T-3697 flai serve asks for rebase and resolve on its own for a review story behind main

## Work

flai serve's verify pass (`flai/internal/serve/verifyjob.go`, `verifyPass.look`) gains a look, in a new `autoresolve.go`, that writes a resolve request (`writeNewRequest`, kind `resolve`, by `flai`) for each story in review whose branch lacks commits of main outside the wip folder (the rule of the verify sync step, `verify.BaseChanges` and the wip prefix), at most once per story per main head, and no more often than every 30 seconds. It skips a story with a job running or a request pending, one enqueued in the merge queue, one with no worktree or a rebase waiting in it, and every story while flai serve holds new jobs for an upgrade. It journals each request. The resolve job's start, its move to the close-out, and its end notify the dashboard through the path flai serve's agent notifications take, so the board can reload. It waits for no task: first layer.

## Done when

- A behaviour test shows a review story behind main gets one request, and none for a story level with main, one with a job running, an enqueued one, or the same main head twice.
- `flai test` on the changed paths passes.

## Notes
