---
id: T-4519
type: task
nature: improvement
title: The move to review resolves each answered thread the story's agent opened, or is refused naming the thread when a resolve fails
status: backlog
parent: S-1062
owner: alex
created: 2026-12-24T17:19:05Z
updated: 2026-12-24T17:19:05Z
transitions: []
stream: S-1062
tags: [cli]
touches: [flai/internal/workitem/rules.go, flai/internal/workitem/rules_test.go, flai/internal/workitem/transition.go, flai/cmd/move.go, flai/cmd/move_test.go, flai/internal/mcpserver/server.go, flai/internal/mcpserver/items_write_test.go]
after: [T-4516]
---
# T-4519 The move to review resolves each answered thread the story's agent opened, or is refused naming the thread when a resolve fails

## Work

Criteria 3 and 5. It waits for T-4516, whose resolve it calls. It shares no path with T-4518, so they run together.

- Add a callback to `MoveChecks` and `MoveOptions` (`flai/internal/workitem/transition.go`, `rules.go`), as `Kluster` and `Rebase` are passed, since `workitem` cannot import `threads`. It runs on the move from in-progress to review, after the move's rules pass and before the item is saved.
- Set it in both callers, `flai/cmd/move.go` and the MCP `item_move` handler in `flai/internal/mcpserver/server.go`, to T-4516's resolve for the story's agent.
- When a resolve fails, the move is refused, naming the thread, and nothing is resolved or moved.

## Done when

- Tests cover the success path, through `flai move` and `item_move`: the TH-1620 case is resolved at the move. They also cover the failure paths:
  - a move refused by another rule resolves nothing
  - a failing resolve refuses the move, names the thread, and leaves the story in progress
  - a move other than to review resolves nothing
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0045.
