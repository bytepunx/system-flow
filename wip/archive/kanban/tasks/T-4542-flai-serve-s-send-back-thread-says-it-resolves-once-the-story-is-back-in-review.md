---
id: T-4542
type: task
nature: remediation
title: flai serve's send-back thread says it resolves once the story is back in review, and the move back to review resolves it
status: done
parent: S-1067
owner: alex
created: 2026-12-24T17:24:12Z
updated: 2026-12-29T22:20:24Z
transitions:
  - to: ready
    at: 2026-12-29T21:41:20Z
    by: agent-S-1067
  - to: in-progress
    at: 2026-12-29T21:41:21Z
    by: agent-S-1067
  - to: done
    at: 2026-12-29T22:20:23Z
    by: agent-S-1067
stream: S-1067
tags: [cli]
touches: [flai/internal/serve/agents_restart.go, flai/internal/serve/agents_restart_test.go, flai/internal/serve/statejob.go, flai/internal/serve/statejob_test.go, flai/internal/serve/resolvejob.go, flai/internal/sendback/sendback.go, flai/internal/sendback/sendback_test.go, flai/internal/threads/answered.go, flai/internal/harness/harness.go, flai/internal/harness/harness_test.go, flai/cmd/accept.go]
after: [T-4570]
usage:
  source: log
  seconds: 2342
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 203
      output: 29728
      cache_read: 6271168
      cache_write: 261834
      cost: 3.2429
---
# T-4542 flai serve's send-back thread says it resolves once the story is back in review, and the move back to review resolves it

## Work

Criteria 3 and 5, the send-back. It waits for T-4570, which decides who resolves each kind of thread before the move. T-4541's rule then passes over the threads this task resolves.

- Widen S-1062's resolve at the move (`flai/internal/threads/answered.go`) to resolve, on the move from in-progress to review, each open send-back thread flai opened on the story. Those are the threads whose title carries `storygit.SentBackPrefix`, by `storygit.SentBackAuthor`. Give a reason naming the move. Leave open one that repeats an earlier send-back (`sendback.IsRepeat`), which awaits the operator.
- In `resolveAcceptSentBack` (`flai/internal/serve/agents_restart.go`), resolve a state job's send-back thread once the story is back in review or a later waiting state, not only once it is back in that job's state.
- Change the texts that say "once S-nnnn is back in validate" to "once S-nnnn is back in review": `threadText` in `statejob.go`, `startAcceptSentBack` in `agents_restart.go`, and `SentBack.then` in `flai/internal/harness/harness.go`. Check the rebase and resolve's texts in `resolvejob.go` and those in `flai/internal/sendback/sendback.go` for the same words.
- Change the words that say a repeated send-back's thread stays open once the story is back in review, in `RepeatText` (`sendback.go`), `startAcceptSentBack`, and `escalateRepeat` (`flai/cmd/accept.go`). It now holds the story in progress until the operator resolves it.

## Done when

- A test replays S-1029: a lane entry whose rebase stopped, flai's send-back thread, the agent's fix, and the move to review. The thread is then resolved, and the story is approvable with no thread holding it.
- Tests also cover the failure paths:
  - a refused move to validate resolves nothing
  - a send-back thread that another agent wrote on after flai is still resolved by the move, with its entries kept
  - a repeated send-back's thread is left open
  - a move other than to review resolves nothing
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0045. Its words changed by planner-S-1067, as TH-1673 approved.
