---
id: T-4541
type: task
nature: remediation
title: A move rule refuses the move to review while a thread on the story or one of its tasks is open or answered and not resolved
status: backlog
parent: S-1067
owner: alex
created: 2026-12-24T17:24:05Z
updated: 2026-12-24T17:24:05Z
transitions: []
stream: S-1067
tags: [cli]
touches: [flai/internal/workflow/rules.go, flai/internal/workflow/rules_test.go, flai/internal/workitem/rules.go, flai/internal/workitem/rules_test.go, flai/internal/workitem/transition.go, flai/cmd/move.go, flai/cmd/move_test.go, flai/internal/mcpserver/server.go, flai/internal/mcpserver/items_write_test.go, flai/internal/threads/threads.go, flai/internal/threads/threads_test.go]
---
# T-4541 A move rule refuses the move to review while a thread on the story or one of its tasks is open or answered and not resolved

## Work

Criteria 1 and 5, the rule. It waits for nothing in this story. The board files (the next layer) name it.

- Add a rule to the workflow vocabulary (`flai/internal/workflow/rules.go`), `no-open-thread`, or widen `no-open-question`. Record the choice and why in the narrative's Decisions.
- In `flai/internal/threads/threads.go`, list the threads on a story or one of its tasks that are open or answered and not resolved. Count a thread anchored on the story's narrative (ADR-0377). Name whom each awaits, by S-1063's owner rule (`owner.go`). A thread file that cannot be read is an error, not a pass.
- Pass the list to the move as a callback in `MoveChecks` and `MoveOptions` (`flai/internal/workitem/transition.go`, `rules.go`). Set it in `flai/cmd/move.go` and the MCP `item_move` handler (`flai/internal/mcpserver/server.go`). It runs after S-1062's resolve at the move, so that what that resolve settles no longer refuses.
- The refusal names each thread and whom it awaits.

## Done when

- Tests cover the success path: the move passes once every thread is resolved. They also cover the failure paths:
  - an open thread refuses the move, naming the thread and whom it awaits
  - an answered thread refuses it too
  - a thread on a task refuses it
  - a thread anchored on the narrative refuses it
  - a thread that cannot be read refuses it, saying so
  - a workflow that does not name the rule is not refused
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0045.
