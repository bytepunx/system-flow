---
id: T-4522
type: task
nature: improvement
title: flai serve starts a story's agent on any reply on a thread on its story in progress, not only on its own question
status: done
parent: S-1063
owner: alex
created: 2026-12-24T17:19:54Z
updated: 2026-12-29T10:52:43Z
transitions:
  - to: ready
    at: 2026-12-29T09:57:08Z
    by: agent-S-1063
  - to: in-progress
    at: 2026-12-29T09:57:09Z
    by: agent-S-1063
  - to: done
    at: 2026-12-29T10:52:43Z
    by: agent-S-1063
stream: S-1063
tags: [cli]
touches: [flai/internal/serve/agents_restart.go, flai/internal/serve/agents_restart_test.go, flai/internal/serve/agents_start.go, flai/internal/harness/harness.go, flai/internal/harness/harness_test.go, flai/internal/serve/agents_test.go]
after: [T-4521, T-4557]
usage:
  source: log
  seconds: 3334
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 360
      output: 57224
      cache_read: 8697459
      cache_write: 612820
      cost: 6.16
---
# T-4522 flai serve starts a story's agent on any reply on a thread on its story in progress, not only on its own question

## Work

Criteria 1, 3, and 4, for the story's agent. It waits for T-4521, which says who owns the thread and whether it holds a reply.

- Widen `resume` (`flai/internal/serve/agents_restart.go`) and `answered` (`agents_activity.go`). A run that ended with its story in progress is started again on a reply on any open thread on its story or one of its tasks, not only when it ended `asked`. A story in review or validate is S-1061's send-back, so leave it to that.
- Start it once per reply, in the last run's session told the thread, or in a new session when that run has none. Spend no automatic restart.
- Start nothing while the agent is turned off, and log why. An agent that cannot be started (its harness missing, a usage limit) leaves the thread awaiting it and logs why.

## Done when

- Tests in `agents_restart_test.go` cover the success path: a run that ended `worked`, with its story in progress, is started on a reply to a thread the operator or the orchestrator opened. They also cover the failure paths:
  - a run with no session gets a new one
  - two replies before the start start it once
  - the agent's own entry starts nothing
  - the agent turned off starts nothing and logs it
  - a usage limit leaves the thread awaiting and logs it
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0045.
