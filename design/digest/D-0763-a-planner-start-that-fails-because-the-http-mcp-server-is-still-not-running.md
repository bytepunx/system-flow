---
id: D-0763
title: "A planner start that fails because the HTTP MCP server is still not running past the two-minute hold gets no planRetry exception: the server is then broken, not restarting, and the hour's retry stands"
kind: decision
sources: [S-0987, I-0476]
topics: [flai, planning, mcp]
paths: [flai/internal/serve/plancandidates.go, flai/internal/serve/agents_start.go, design/system/flai-cli.md, design/system/strategic-agents.md]
date: 2026-12-17
status: active
absorbed_by: ""
asked_again: []
cited: []
---

# D-0763 A planner start that fails because the HTTP MCP server is still not running past the two-minute hold gets no planRetry exception: the server is then broken, not restarting, and the hour's retry stands

S-0987 decided this against its planner's proposal, as its narrative's Decisions record (`wip/archive/agents/S-0987.md`):

> No planRetry exception for a planner start that failed for the server, as the planner proposed: the hold covers the restart window (12 s and 16 s in I-0476); past its two-minute bound the server is broken, not restarting, and a retry every look would only record a failed run each time. The hour's retry stands for every failed run.

So the fix for I-0476 is the hold, not a faster retry. A start made while the project's HTTP MCP server is not running waits for it in `flai serve`, up to two minutes (`DefaultMCPWait`), as [flai-cli.md](../system/flai-cli.md) says under **The start held for the HTTP MCP server**. A planner start that still fails past that bound keeps its item back for `planRetry`, an hour at most, as any failed run does ([strategic-agents.md](../system/strategic-agents.md)). The design states that behaviour but not why no exception was made. Do not add a per-look retry for a server failure: it would only write a failed run at every look while the server stays down.

Sources: S-0987, I-0476.
