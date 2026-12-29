---
id: T-4514
type: task
nature: improvement
title: flai serve starts the story's agent once on a thread send-back, in its last session or a new one, spending no automatic restart
status: done
parent: S-1061
owner: alex
created: 2026-12-24T17:18:05Z
updated: 2026-12-28T21:14:18Z
transitions:
  - to: ready
    at: 2026-12-28T20:43:13Z
    by: agent-S-1061
  - to: in-progress
    at: 2026-12-28T20:43:13Z
    by: agent-S-1061
  - to: done
    at: 2026-12-28T21:14:18Z
    by: agent-S-1061
stream: S-1061
tags: [cli]
touches: [flai/internal/serve/agents_restart.go, flai/internal/serve/agents_restart_test.go, flai/internal/serve/agents_start.go, flai/internal/harness/harness.go, flai/internal/harness/harness_test.go, flai/internal/serve/agents_launch.go]
after: [T-4513]
usage:
  source: log
  seconds: 1865
  estimated: true
  priced_by: estimate
  models:
    - model: claude-opus-5-5
      input: 521
      output: 37629
      cache_read: 6809198
      cache_write: 412077
      cost: 4.4739
---
# T-4514 flai serve starts the story's agent once on a thread send-back, in its last session or a new one, spending no automatic restart

## Work

Criterion 2. It waits for T-4513, whose send-back it starts the agent on.

- Add a starter beside `startAcceptSentBack` in `flai/internal/serve/agents_restart.go`, called from `startSentBack`. It starts the story's agent once for a thread send-back. It resumes the last run's session told the thread, or starts a new session told to take the story up when that run has none.
- The start spends no automatic restart (`agent.auto_restarts`), and is not made again for the same send-back.
- While the agent is turned off (the `agent` host action, or the agent block's `enabled: false`), it starts nothing and logs why.

## Done when

- Tests in `agents_restart_test.go` cover the success path: a start in the last session, told the thread. They also cover the failure paths:
  - a run with no session gets a new one
  - the agent turned off starts nothing and logs it
  - a second look starts nothing more
  - the restart count is unchanged
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0045.
