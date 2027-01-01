---
id: D-0724
title: "A bound HTTP MCP server gets the orchestrator's role by its run's name alone, never by a liveness check when it is built: mcpBind proves the run live at every request"
kind: decision
sources: [S-0897, T-3824, S-0974, S-1086, S-1136]
topics: [mcp, security, flai, go]
paths: [flai/cmd/mcp_http.go, flai/internal/mcphttp/mcphttp.go]
date: 2026-12-09
status: active
absorbed_by: ""
asked_again: []
cited: []
---

# D-0724 A bound HTTP MCP server gets the orchestrator's role by its run's name alone, never by a liveness check when it is built: mcpBind proves the run live at every request

S-0897 decided this in T-3824's review, recorded in its narrative's Decisions (`wip/archive/agents/S-0897.md`):

> T-3824 review: the orchestrator's role on a bound server goes by the orchestrator run's name alone (it is always 'orchestrator'), not by a liveness check at build time, since mcpBind proves the run live at every request; this removes a race in which a server without the role would be pooled for the next orchestrator run. mcpServedOrchestrator and mcpHTTPRole are gone.

The reason: the HTTP MCP server keeps one server per caller in a pool. If it checked that the orchestrator's run was live when it built the server, a server built in the gap between two orchestrator runs would be pooled without the role and handed to the next run. The liveness check belongs to each request, which [ADR-0348](../adrs/0348-the-http-mcp-server-knows-a-caller-by-a-credential-flai-serve-makes-for-each.md) §3 and §5 already require. Do not add a build-time liveness check back.

S-0974 gave a turn of the operator's assistant the role `assist` the same way, and with it `release_publish` ([ADR-0383](../adrs/0383-the-operator-s-assistant-publishes-this-project-with-flai-release-pending-or.md)): `mcpHTTPServer` in `flai/cmd/mcp_http.go` matches the caller's name with the run's, and its comment gives the same reason. So a further role over HTTP goes by its run's name too.

S-1086 kept this. Since [ADR-0413](../adrs/0413-the-http-mcp-server-judges-each-tool-call-of-a-run-s-caller-with-flai-guard-s.md) the server also judges each tool call of a bound caller as the role in its run's record, read at every call because the server is kept per name. So the name decides the role the server is built with, and the run's record decides what each call may do.

S-1136 gave the delegate's run the role `decide` the same way, by its run's name, for the tool `thread_decide`. It added the mark of `flai serve` (`StartedBy`), since that tool asks for both. `mcpHTTPServer` drops the role `decide` from the server's own environment, as it does `orchestrate` and `assist`, so an unbound caller never has it.

Sources: S-1086, S-0897, T-3824, S-0974 (the comment on `mcpHTTPServer`, from T-4123), S-1136.
