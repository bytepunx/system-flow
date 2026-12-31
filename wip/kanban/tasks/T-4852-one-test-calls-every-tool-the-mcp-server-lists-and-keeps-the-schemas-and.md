---
id: T-4852
type: task
nature: improvement
title: One test calls every tool the MCP server lists, and keeps the schemas and answers the moves are checked against
status: backlog
parent: S-1125
owner: alex
created: 2026-12-31T14:34:43Z
updated: 2026-12-31T14:34:43Z
transitions: []
stream: S-1125
tags: [cli]
touches: [flai/internal/mcpserver/every_tool_test.go, flai/internal/mcpserver/testdata/every_tool.json]
after: [T-4851]
usage:
  source: sum
  seconds: 0
  models: []
  strategic:
    - kind: orchestrator
      seconds: 12
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 1
          output: 4
          cache_read: 102941
          cache_write: 3025
          cost: 0.1359
---
# T-4852 One test calls every tool the MCP server lists, and keeps the schemas and answers the moves are checked against

## Work

Criterion 4, and the guard for criterion 3. Its place in the plan: before any code moves, so that each move is checked by it. It waits for T-4851, which changes the tests of the same package and gives the two waits a clock.

Add a test that lists the tools through the server, calls each once on a scratch project, and fails on a tool it has no call for, so that a new tool needs one. Do it for the server of one project and for the server of a folder of projects, which registers `inbox`, `wait_for_work`, and `wait_for_events` apart in `folder.go`.

Keep each tool's schemas and answer in a file under `testdata`, with paths, times, and commits replaced, and compare each run with it. T-4840 removes the file once the moves are done, so that a later change to a tool's words does not have to update it.

With no option set, the tools that reach the host or a remote refuse: `accept`, `resolve`, `verify`, `queue_add`, `release_publish`, the `kluster_*` tools, and those that start an agent. That refusal is their expected answer. Check in the code that each refuses before it starts anything, and give a tool that does not a stand-in through `Options`.

## Done when

- The test calls each listed tool on both kinds of server, and each answers with success or with the refusal the test names.
- It fails, and names the tool, when a tool is listed with no call, when a call names a tool that is not listed, and when a tool's schema or answer differs from the file.
- One tool called with input that does not parse, one on a story that does not exist, and one by a caller that may not call it each answer with their refusal, and the file holds it.
- The test runs under `-short`, starts nothing on the host, needs no network, and gives the same answers twice in a row.
- The tests of `./internal/mcpserver` pass.

## Notes

- Split from T-4840 by planner-S-1125, as TH-1814 decided.
- `TestToolsAreAdvertised` in `server_test.go` and its twin in `folder_test.go` already hold the list of names. Every tool but `message_share` is called through the server by some test today.
- `schema_cache_test.go` already reads each tool's schemas as JSON, with `toolSchemas`.
