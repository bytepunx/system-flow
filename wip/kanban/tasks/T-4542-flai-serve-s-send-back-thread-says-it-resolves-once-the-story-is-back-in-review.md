---
id: T-4542
type: task
nature: remediation
title: flai serve's send-back thread says it resolves once the story is back in review, and the move back to review resolves it
status: backlog
parent: S-1067
owner: alex
created: 2026-12-24T17:24:12Z
updated: 2026-12-24T17:24:12Z
transitions: []
stream: S-1067
tags: [cli]
touches: [flai/internal/serve/agents_restart.go, flai/internal/serve/agents_restart_test.go, flai/internal/serve/statejob.go, flai/internal/serve/statejob_test.go, flai/internal/serve/resolvejob.go, flai/internal/serve/resolvejob_test.go, flai/internal/serve/verifyjob.go, flai/internal/sendback/sendback.go, flai/internal/sendback/sendback_test.go, flai/internal/threads/answered.go, flai/internal/threads/answered_test.go]
---
# T-4542 flai serve's send-back thread says it resolves once the story is back in review, and the move back to review resolves it

## Work

Criteria 3 and 5, the send-back. It waits for nothing in this story and shares no path with T-4541.

- Widen S-1062's resolve at the move (`flai/internal/threads/answered.go`) to resolve, on the move from in-progress to review, each open send-back thread flai opened on the story. Those are the threads whose title carries `storygit.SentBackPrefix`, by `storygit.SentBackAuthor`. Give a reason naming the move.
- In `resolveAcceptSentBack` (`flai/internal/serve/agents_restart.go`), resolve a state job's send-back thread once the story is back in review or a later waiting state, not only once it is back in that job's state.
- Change the texts that say "once S-nnnn is back in validate" to "once S-nnnn is back in review": `threadText` in `statejob.go`, the rebase and resolve's in `resolvejob.go`, and those in `flai/internal/sendback/sendback.go`. Check `verifyjob.go` for the same words.

## Done when

- A test replays S-1029: a lane entry whose rebase stopped, flai's send-back thread, the agent's fix, and the move to review. The thread is then resolved, and the story is approvable with no thread holding it.
- Tests also cover the failure paths:
  - a refused move to validate resolves nothing
  - a send-back thread that another agent wrote on after flai is still resolved by the move, with its entries kept
  - a move other than to review resolves nothing
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0045.
