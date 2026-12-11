---
id: D-0725
title: The HTTP MCP server refuses with 403 a session ID used by a caller other than the one that opened it, another bound agent or a bound caller against an unbound one's session
kind: decision
sources: [S-0897, T-3823]
topics: [mcp, security, flai, go]
paths: [flai/internal/mcphttp/mcphttp.go, flai/internal/mcphttp/mcphttp_test.go]
date: 2026-12-09
status: absorbed
absorbed_by: "design/system/flai-cli.md#commands"
asked_again: []
cited: []
---

# D-0725 The HTTP MCP server refuses with 403 a session ID used by a caller other than the one that opened it, another bound agent or a bound caller against an unbound one's session

S-0897's T-3823 sub-agent added this check beyond its brief, and the story kept it, as its narrative's Decisions record (`wip/archive/agents/S-0897.md`):

> T-3823 sub-agent added a session-owner check (403 when a session's ID is used by another kind of caller or another bound agent), beyond the brief; kept, as ADR-0348 item 5 needs it.

In `flai/internal/mcphttp/mcphttp.go` the pool's `owner` answers the caller whose server holds a session, and a request with that `Mcp-Session-Id` from a caller the owner does not admit is refused with "this session was opened by another caller; open one of your own". [ADR-0348](../adrs/0348-the-http-mcp-server-knows-a-caller-by-a-credential-flai-serve-makes-for-each.md) §5 keeps a bound caller's server apart from an unbound caller's of the same name; without this check, a caller that learned another's session ID would reach that caller's server, the orchestrator's role included. It is not scope creep to remove.
