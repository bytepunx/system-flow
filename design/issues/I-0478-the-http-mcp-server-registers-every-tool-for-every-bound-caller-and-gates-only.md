---
id: I-0478
title: The HTTP MCP server registers every tool for every bound caller and gates only the orchestrator's role, while a run's bearer is in its agent's environment, so a role's own shell can call tools its role file and the guard hook withhold
class: impression
status: closed
count: 3
first_reported: 2026-12-14T06:11:35Z
last_reported: 2026-12-30T05:54:41Z
updated: 2026-12-30T06:43:17Z
usage:
  strategic:
    - kind: analyzer
      seconds: 160
      estimated: true
      models:
        - model: claude-fable-5-2
          input: 15
          output: 11030
          cache_read: 1285545
          cache_write: 56023
          cost: 1.5949
        - model: claude-haiku-5-5
          input: 60
          output: 20849
          cache_read: 3341375
          cache_write: 77255
          cost: 0.2045
---

# I-0478 The HTTP MCP server registers every tool for every bound caller and gates only the orchestrator's role, while a run's bearer is in its agent's environment, so a role's own shell can call tools its role file and the guard hook withhold

## Description
The HTTP MCP server registers every tool for every bound caller and gates only the orchestrator's role, while a run's bearer is in its agent's environment, so a role's own shell can call tools its role file and the guard hook withhold

## Instances

### 2026-12-14T06:11:35Z
Report: design/analysis/2026-12-14-all.md.
Analyzer run of 2026-12-14 (S-0959). A role is held to its role file's tools by its harness definition and by flai guard, a PreToolUse hook on the harness's own tool calls. The HTTP server knows who calls (ADR-0348) but not what that caller's role may call: a planner, analyzer, curator, assistant, or story sub-agent whose shell sends a request with its own bearer reaches item_edit, item_move, thread_resolve, or story_start, none of which pass the hook. It needs text in a document the agent reads to steer it there; the orchestrator's accept, resolve, and queue_add stay gated. No instance: one request from a role's shell would confirm or refute it.

### 2026-12-21T07:55:28Z
Report: design/analysis/2026-12-21-all.md.
Still stands at the analysis of 2026-12-21, and one tool wider: release_publish, which publishes a release, is served to the assistant on the guard's word alone, so a request the assistant's own shell sends with its bearer passes no check of publish_repos. In this project the operator turned publish_repos on on 2026-12-17, so the exposure is to a project where it is off. item_edit, item_move, story_start, and thread_resolve still have no per-role gate for a planner, analyzer, curator, or sub-agent.

### 2026-12-30T05:54:41Z
Story: S-1068.
Report: design/analysis/2026-12-30-all.md.
The analysis of 2026-12-30 (Finding 7) reads the code as it stood on 2026-12-21: no story took this up in W52 or W53.

## Impact
Read, not run. flai/internal/serve/agents_start.go lines 95 to 100 give a run that reaches MCP over HTTP the environment FLAI_MCP_URL and FLAI_MCP_TOKEN, its per-run credential (ADR-0348). flai/cmd/mcp_http.go lines 320 to 327 clear and set Options.Role for the orchestrator alone; flai/internal/mcpserver/server.go line 1038, orchestrator(), is the only role test the accept, resolve, and queue tools make, and the explorer read flai/internal/mcpserver/folder.go lines 70 to 96 registering every tool for the server. No file under flai/internal/guard names FLAI_MCP_TOKEN, FLAI_MCP_URL, or curl. The explorer read flai/internal/harness/adapters.go line 40, the allowed tools Bash, Monitor, and mcp__flai. S-0897 closed I-0416: the credential is compared in constant time and kept only as a hash, which this does not undo.

Read at e0ad3d9e6, not run. flai/cmd/mcp_http.go lines 329 to 335 now set a role on the HTTP server for the orchestrator and the assistant, and no other. flai/internal/mcpserver/orchestrate.go lines 155 to 163, releasePublish: `case s.assistant():` is empty, so the server serves release_publish to an assistant's bearer without reading publish_repos; its comment says "only the guard knows what the operator allowed the assistant for one message (S-0974)". The explorer read flai/internal/serve/assistant.go line 196 giving a turn FLAI_MCP_URL and FLAI_MCP_TOKEN, flai/internal/mcpserver/folder.go lines 70 to 98 registering every tool for every bound caller, and role tests only on accept, resolve, queue_add, and a few item writes.

Read at 0da81042c, not run. This run read flai/internal/mcpserver/orchestrate.go lines 155 to 157: the assistant's branch of releasePublish is empty. As the explorer read it: flai/cmd/mcp_http.go lines 322 to 336 set a role only for the orchestrator's and the assistant's runs; flai/internal/mcpserver/folder.go lines 69 to 107 register every tool with no role condition, item_edit, item_move, story_start, and thread_resolve among them; no new per-role gate on those four.

## Remediation

Found by the analysis in [2026-12-14-all.md](../analysis/2026-12-14-all.md).

Found by the analysis in [2026-12-21-all.md](../analysis/2026-12-21-all.md).

Found by the analysis in [2026-12-30-all.md](../analysis/2026-12-30-all.md).

Story S-1086 remediates this issue, created from it at 2026-12-30T05:57:30Z.
Closed 2026-12-30T06:43:17Z: Fixed by S-1086 (ADR-0413). Over HTTP, flai's MCP server judges each tool call of a caller bound to a run before the tool runs, with flai guard's rules and as the role recorded on the run, so a role's shell that presents the run's credential gets only the tools its role file lists, while the permission each needs is on. TestMCPOverHTTPRefusesARunTheToolsItsRoleFileWithholds reproduces it and fails without the judge. flai guard also refuses a role and a sub-agent a shell line that takes the credential or the project's token, and a strategic agent's container hides the project's token. Still open: on the host a role can read the project's token with its harness's Read tool and be served unjudged (I-0590), and the guard reads a shell line, not what an interpreter does.
