---
id: T-4382
type: task
nature: feature
title: The host API's threads.list and the MCP thread_get return each entry's actions
status: backlog
parent: S-1031
owner: alex
created: 2026-12-23T03:50:24Z
updated: 2026-12-23T03:50:24Z
transitions: []
stream: S-1031
tags: [cli]
touches: [flai/internal/hostapi/hostapi.go, flai/internal/hostapi/hostapi_test.go, flai/internal/mcpserver/server.go, flai/internal/mcpserver/server_test.go]
after: [T-4381]
---
# T-4382 The host API's threads.list and the MCP thread_get return each entry's actions

## Work

Criterion 3. It waits for T-4381, which puts the actions on the entry and in `threads.View`.

- `threads.list` (`flai/internal/hostapi/hostapi.go`, about line 636) returns the view's actions per entry.
- `ThreadDetail` (`flai/internal/mcpserver/server.go`, about line 439) carries them for `thread_get`. The entry's text, which a story's agent acts on, is unchanged.

## Done when

- Tests in `hostapi_test.go` and `server_test.go` read a thread whose entry has actions and find them in the answer, with the entry's text as written.
- `flai test` on the changed paths passes.

## Notes

Drafted by planner-E-0043.
