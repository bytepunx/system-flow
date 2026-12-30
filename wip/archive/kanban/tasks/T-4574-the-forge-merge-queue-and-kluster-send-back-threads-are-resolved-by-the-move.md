---
id: T-4574
type: task
nature: remediation
title: The forge, merge queue, and kluster send-back threads are resolved by the move back to review too, so none of them holds it
status: done
parent: S-1067
owner: alex
created: 2026-12-28T20:20:24Z
updated: 2026-12-30T00:31:44Z
transitions:
  - to: ready
    at: 2026-12-29T23:38:43Z
    by: agent-S-1067
  - to: in-progress
    at: 2026-12-29T23:38:43Z
    by: agent-S-1067
  - to: done
    at: 2026-12-30T00:31:43Z
    by: agent-S-1067
stream: S-1067
tags: [cli]
touches: [flai/internal/threads/answered.go, flai/internal/threads/answered_test.go, flai/internal/serve/forge.go, flai/internal/serve/forgestatus.go, flai/internal/serve/forgestatus_test.go, flai/internal/serve/kluster.go, flai/internal/serve/kluster_test.go, flai/internal/mergequeue/bisect.go, flai/internal/mergequeue/bisect_test.go, flai/internal/harness/harness.go, flai/internal/harness/harness_test.go, flai/internal/sendback/sendback.go, flai/internal/sendback/sendback_test.go, flai/internal/serve/agents_restart.go, flai/internal/serve/agents_restart_test.go, flai/internal/serve/agents_launch.go, flai/internal/serve/agents_test.go, flai/internal/mcpserver/items_write_test.go]
after: [T-4542, T-4573]
usage:
  source: log
  seconds: 3180
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 701
      output: 102833
      cache_read: 21692931
      cache_write: 905723
      cost: 11.2179
---
# T-4574 The forge, merge queue, and kluster send-back threads are resolved by the move back to review too, so none of them holds it

## Work

The goal's last sentence, for the send-backs T-4542 leaves out: their titles do not carry `storygit.SentBackPrefix`. It waits for T-4542, whose resolve at the move it widens, and for T-4573, which changes `harness.go`.

Each of these threads resolves today only once the story is back in review. Under the rule on that move, each would hold the story in progress for good.

| Thread | Where | Resolves today |
|--------|-------|----------------|
| A failing required check or a requested change | `readBack` in `forgestatus.go` | Back in review, at a new commit |
| A push or a pull request that failed | `failureTitle` in `forge.go` | Once a push of a story in review succeeds |
| A batch the story fails | `ResolveSentBack` in `flai/internal/mergequeue/bisect.go` | Back in review, at a new commit |
| A failed deploy or checks run | `kluster.go` | Once they pass at the head, in review or as the agent asks |

- Have the move back to review resolve each of them, with a reason naming the move.
- Where the thread asks for a new commit, resolve it only when the branch's head is another one. At the same head, leave it open, so that the move is refused naming it.
- Where the thread says when it resolves, say the move back to review does it: in these files, and in `SentBack.then` in `harness.go`.
- Check the threads flai serve opens on a story for other reasons, a job that waits (`jobwait.go`) and an agent past its restarts (`stopRestarting` in `agents_restart.go`), and say in the task's Notes what settles each before the move.

## Done when

- A test per kind covers the success path: a story sent back, fixed at a new commit, and moved to review has the thread resolved. Tests also cover the failure paths:
  - at the commit that failed, a check's or a batch's thread refuses the move, named
  - a refused move resolves nothing
  - flai serve's later look neither fails on nor reopens a thread the move resolved
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-S-1067.
