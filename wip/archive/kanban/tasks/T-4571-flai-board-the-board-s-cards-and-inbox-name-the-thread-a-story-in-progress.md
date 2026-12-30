---
id: T-4571
type: task
nature: remediation
title: flai board, the board's cards, and inbox name the thread a story in progress awaits the operator on
status: done
parent: S-1067
owner: alex
created: 2026-12-28T20:19:56Z
updated: 2026-12-29T21:40:40Z
transitions:
  - to: ready
    at: 2026-12-29T21:03:33Z
    by: agent-S-1067
  - to: in-progress
    at: 2026-12-29T21:03:33Z
    by: agent-S-1067
  - to: done
    at: 2026-12-29T21:40:40Z
    by: agent-S-1067
stream: S-1067
tags: [cli]
touches: [flai/internal/workitem/awaiting.go, flai/internal/workitem/awaiting_test.go, flai/internal/workitem/boardview.go, flai/internal/workitem/boardview_test.go, flai/cmd/board.go, flai/cmd/board_test.go, flai/internal/inbox/inbox.go, flai/internal/inbox/inbox_test.go, flai/internal/mcpserver/folder.go]
usage:
  source: log
  seconds: 2227
  estimated: true
  priced_by: harness
  models:
    - model: claude-opus-5-5
      input: 101
      output: 14860
      cache_read: 3134746
      cache_write: 130882
      cost: 1.621
---
# T-4571 flai board, the board's cards, and inbox name the thread a story in progress awaits the operator on

## Work

Criterion 2, what flai shows. It waits for nothing. Today a card carries `blocked`, a boolean, and `flai board` prints `BLOCKED` with no reason. The MCP `inbox` says nothing of a blocked story in progress.

- Put the words of the block's reason, `awaiting the operator on TH-nnnn`, and their reader in `flai/internal/workitem/awaiting.go`. T-4543 then uses them in place of `awaitingOperator`, `awaitingReason`, and `askedOn` in `flai/internal/serve/agents_launch.go`.
- `BoardCard` (`boardview.go`) gains two optional fields beside `blocked`: the open block's reason, and the thread when the reason names one. Left out when the item is not blocked, so an older dashboard reads the card as before.
- `flai board` prints the reason on a line of its own under the card, as it prints a hold's.
- `inbox` lists each story in progress that awaits the operator, with its thread. Describe the field in its `jsonschema` tag, since T-4541 changes `flai/internal/mcpserver/server.go`.

## Done when

- Tests cover the success path: a story blocked on a thread shows the thread in the card, in `flai board`, and in `inbox`. They also cover the failure paths:
  - a block an agent wrote with `flai block` shows its reason and names no thread
  - a closed block shows nothing
  - a reason that only resembles flai serve's names no thread
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-S-1067.
