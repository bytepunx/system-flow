---
id: T-4514
type: task
nature: improvement
title: flai serve starts the story's agent once on a thread send-back, in its last session or a new one, spending no automatic restart
status: backlog
parent: S-1061
owner: alex
created: 2026-12-24T17:18:05Z
updated: 2026-12-24T17:18:05Z
transitions: []
stream: S-1061
tags: [cli]
touches: [flai/internal/serve/agents_restart.go, flai/internal/serve/agents_restart_test.go]
after: [T-4513]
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
