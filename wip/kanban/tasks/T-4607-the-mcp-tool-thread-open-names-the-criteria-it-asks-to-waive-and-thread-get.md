---
id: T-4607
type: task
nature: improvement
title: The MCP tool thread_open names the criteria it asks to waive, and thread_get says what became of each
status: done
parent: S-1075
owner: alex
created: 2026-12-28T23:57:52Z
updated: 2026-12-29T13:29:04Z
transitions:
  - to: ready
    at: 2026-12-29T13:29:03Z
    by: agent-S-1075
  - to: in-progress
    at: 2026-12-29T13:29:04Z
    by: agent-S-1075
  - to: done
    at: 2026-12-29T13:29:04Z
    by: agent-S-1075
stream: S-1075
tags: [cli]
touches: [flai/internal/mcpserver/server.go, flai/internal/mcpserver/folder.go, flai/internal/mcpserver/server_test.go]
after: [T-4605]
usage:
  source: log
  seconds: 0
  models: []
---
# T-4607 The MCP tool thread_open names the criteria it asks to waive, and thread_get says what became of each

## Work

In `flai/internal/mcpserver`:

- `thread_open` takes `ask_waiver`, the numbers of the story's criteria it asks the operator to waive. Its description says that it marks the thread for the operator alone, so `operator_only` need not be given too.
- `thread_get`, and the answers of `thread_open`, `thread_reply`, and `thread_resolve`, which share `ThreadDetail`, give what the thread asks to waive: each criterion's number, words, whether it is ticked, and its waiver. A thread that asks none leaves the field out.
- `thread_resolve` by the agent that opened the thread meets the same refusal: withdrawing the ask needs a reason. Its description says so.

The descriptions are in `server.go` and `folder.go`. The tool gives no waiver and offers none: only the operator waives (ADR-0379).

S-1074 gives a story's waivers in `item_get`. Use the same names for a waiver's fields as it does.

It waits for T-4605, whose option, refusal, and state it uses. It shares no path with T-4606, so the two can run together.

## Done when

- Tests in `server_test.go` cover opening with `ask_waiver`, a refused number that leaves no thread, the state in `thread_get` before and after the operator waives, and a `thread_resolve` with and without a reason.
- A thread opened without `ask_waiver` answers as before.
- `flai test` passes on the changed paths.

## Notes

Drafted by planner-S-1075.
