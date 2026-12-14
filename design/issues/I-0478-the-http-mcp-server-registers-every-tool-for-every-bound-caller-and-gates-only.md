---
id: I-0478
title: The HTTP MCP server registers every tool for every bound caller and gates only the orchestrator's role, while a run's bearer is in its agent's environment, so a role's own shell can call tools its role file and the guard hook withhold
class: impression
status: open
count: 1
first_reported: 2026-12-14T06:11:35Z
last_reported: 2026-12-14T06:11:35Z
updated: 2026-12-14T06:11:35Z
usage:
  strategic:
    - kind: analyzer
      seconds: 97
      estimated: true
      models:
        - model: claude-fable-5-2
          input: 6
          output: 5230
          cache_read: 623054
          cache_write: 28284
          cost: 0.7865
        - model: claude-haiku-5-5
          input: 33
          output: 12546
          cache_read: 2158055
          cache_write: 43061
          cost: 0.1387
---

# I-0478 The HTTP MCP server registers every tool for every bound caller and gates only the orchestrator's role, while a run's bearer is in its agent's environment, so a role's own shell can call tools its role file and the guard hook withhold

## Description
The HTTP MCP server registers every tool for every bound caller and gates only the orchestrator's role, while a run's bearer is in its agent's environment, so a role's own shell can call tools its role file and the guard hook withhold

## Instances

### 2026-12-14T06:11:35Z
Report: design/analysis/2026-12-14-all.md.
Analyzer run of 2026-12-14 (S-0959). A role is held to its role file's tools by its harness definition and by flai guard, a PreToolUse hook on the harness's own tool calls. The HTTP server knows who calls (ADR-0348) but not what that caller's role may call: a planner, analyzer, curator, assistant, or story sub-agent whose shell sends a request with its own bearer reaches item_edit, item_move, thread_resolve, or story_start, none of which pass the hook. It needs text in a document the agent reads to steer it there; the orchestrator's accept, resolve, and queue_add stay gated. No instance: one request from a role's shell would confirm or refute it.

## Impact
Read, not run. flai/internal/serve/agents_start.go lines 95 to 100 give a run that reaches MCP over HTTP the environment FLAI_MCP_URL and FLAI_MCP_TOKEN, its per-run credential (ADR-0348). flai/cmd/mcp_http.go lines 320 to 327 clear and set Options.Role for the orchestrator alone; flai/internal/mcpserver/server.go line 1038, orchestrator(), is the only role test the accept, resolve, and queue tools make, and the explorer read flai/internal/mcpserver/folder.go lines 70 to 96 registering every tool for the server. No file under flai/internal/guard names FLAI_MCP_TOKEN, FLAI_MCP_URL, or curl. The explorer read flai/internal/harness/adapters.go line 40, the allowed tools Bash, Monitor, and mcp__flai. S-0897 closed I-0416: the credential is compared in constant time and kept only as a hash, which this does not undo.

## Remediation

Found by the analysis in [2026-12-14-all.md](../analysis/2026-12-14-all.md).
