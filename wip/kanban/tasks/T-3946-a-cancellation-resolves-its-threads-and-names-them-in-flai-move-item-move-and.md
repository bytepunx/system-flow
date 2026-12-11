---
id: T-3946
type: task
nature: remediation
title: A cancellation resolves its threads and names them in flai move, item_move, and the dashboard
status: done
parent: S-0929
owner: alex
created: 2026-12-11T01:06:34Z
updated: 2026-12-11T01:43:41Z
transitions:
  - to: ready
    at: 2026-12-11T01:43:39Z
    by: agent-S-0929
  - to: in-progress
    at: 2026-12-11T01:43:39Z
    by: agent-S-0929
  - to: done
    at: 2026-12-11T01:43:40Z
    by: agent-S-0929
stream: S-0929
tags: [flai]
touches: [flai/internal/preview/cancel.go, flai/cmd/move.go, flai/cmd/move_cancel.go, flai/cmd/move_cancel_test.go, flai/cmd/thread.go, flai/internal/mcpserver/server.go, flai/internal/mcpserver/folder.go, flai/internal/mcpserver/cascade_test.go, flaiover/src/lib/components/CancelConfirm.svelte, flaiover/src/lib/components/CancelConfirm.svelte.test.ts, "flaiover/src/routes/api/items/[id]/move/+server.ts", docs/users/flai-reference.md, flai/internal/sendback/finished_test.go]
after: [T-3945]
usage:
  source: log
  seconds: 1
  estimated: true
  priced_by: estimate
  models: []
---
# T-3946 A cancellation resolves its threads and names them in flai move, item_move, and the dashboard

## Work

`preview.Cancel` lists `resolved_threads`, and `flai move`, the MCP tool `item_move`, and so the dashboard resolve and name them. The dashboard's cancel dialog shows them. The help of `flai move` and `flai thread new` says so.

## Done when

Tests show a cancellation of a story and of an epic resolve their threads through the CLI and the MCP server, the dry run naming them, and the refusal through the CLI, the MCP server, and the host API.

## Notes

Waits for the threads package's functions.
