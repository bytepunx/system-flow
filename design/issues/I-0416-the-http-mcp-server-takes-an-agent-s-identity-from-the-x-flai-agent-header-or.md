---
id: I-0416
title: The HTTP MCP server takes an agent's identity from the X-Flai-Agent header or the client name, so any holder of the project's one token is served as any agent
class: impression
status: closed
count: 2
cost: 5m
first_reported: 2026-11-27T22:46:58Z
last_reported: 2026-12-02T20:10:30Z
updated: 2026-12-09T03:36:33Z
usage:
  strategic:
    - kind: analyzer
      seconds: 191
      estimated: true
      models:
        - model: claude-fable-5-1
          input: 55
          output: 5532
          cache_read: 391176
          cache_write: 29513
          cost: 0.9652
        - model: claude-fable-5-2
          input: 8
          output: 7072
          cache_read: 799263
          cache_write: 38597
          cost: 1.0604
        - model: claude-haiku-5-5
          input: 35
          output: 14895
          cache_read: 2105039
          cache_write: 49847
          cost: 0.1326
        - model: claude-opus-5-5
          input: 29
          output: 4664
          cache_read: 1264948
          cache_write: 28114
          cost: 0.487
---

# I-0416 The HTTP MCP server takes an agent's identity from the X-Flai-Agent header or the client name, so any holder of the project's one token is served as any agent

## Description
The HTTP MCP server takes an agent's identity from the X-Flai-Agent header or the client name, so any holder of the project's one token is served as any agent

## Instances

### 2026-11-27T22:46:58Z
Report: design/analysis/2026-11-27-all.md.
Read in the code today; no occurrence observed. A story's agent that sends X-Flai-Agent: orchestrator, or another story's agent name, with the project token is served as that agent, with its tools and guard rules. A prompt injection in a thread or document is the way such a header gets sent.

### 2026-12-02T20:10:30Z
Report: design/analysis/2026-12-02-all.md.
From the analysis of 2026-12-02 (Finding R1): since ADR-0278 the header picks a role, not only a name. A caller that sends X-Flai-Agent: orchestrator while the orchestrator runs is served accept, resolve, and queue_add under accept_reviews, and the per-name server keeps the role after that run has ended, so ADR-0278's "still running" holds only when the server is built. cmd/mcp_http_test.go tests mcpHTTPRole alone; no test covers the kept server.

## Impact
flai/internal/mcphttp/mcphttp.go:174-207 handler.ServeHTTP: after the Origin refusal and the constant-time bearer check (ADR-0216), agent := SafeAgent(r.Header.Get(AgentHeader)), else the client name from the body, then r.WithContext(context.WithValue(r.Context(), ctxKey{}, agent)) picks the per-agent server. One token per project (ADR-0033) is held by every story's container and every strategic agent's. ADR-0143 holds a served agent to its own name on the CLI side through flai guard; over HTTP only the header says who calls. No instance observed.

flai/cmd/mcp_http.go mcpHTTPRole (lines 299-304) gives guard.RoleOrchestrate to the caller whose X-Flai-Agent is the name of the orchestrator's running run, which flai/cmd/orchestrate.go names "orchestrator"; its own comment says "a name is only a claim, which every holder of the token can make". The role is read once, in NewServer (mcp_http.go 332-338), and flai/internal/mcphttp/mcphttp.go pool.get (lines 82-98) returns the server it built for that name from then on, dropping idle ones only past maxAgents 256. flai/internal/mcpserver/accept.go, resolve.go, and queue.go test s.orchestrator(), server.go 1027, s.role == guard.RoleOrchestrate, and the manifest's permission. The token reaches every container as FLAI_MCP_TOKEN (flai/internal/serve/agents_start.go 53). ADR-0278 item 3: "names the orchestrator's run that flai serve records for the project and that is still running ... The name alone is not enough". No instance observed; read from the code, not run.

## Remediation

Found by the analysis in [2026-11-27-all.md](../analysis/2026-11-27-all.md).

Found by the analysis in [2026-12-02-all.md](../analysis/2026-12-02-all.md).

Story S-0897 remediates this issue, created from it at 2026-12-09T00:06:03Z.
Closed 2026-12-09T03:36:33Z: S-0897 fixed it (ADR-0348): flai serve hands each HTTP run a random credential of its own in FLAI_MCP_TOKEN and records only its hash on the run; the HTTP MCP server names a caller with that credential by its run, re-checked against the live run at every request, and gives the orchestrator role and auto-approve only to such bound callers; the project token's caller is served under the name it claims with neither. Tests in flai/internal/mcphttp, flai/internal/serve, and flai/cmd reproduce the claimed-name and kept-server cases.
