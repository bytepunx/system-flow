---
id: S-1086
type: story
nature: improvement
title: The HTTP MCP server registers every tool for every bound caller and gates only the orchestrator's role, while a run's bearer is in its agent's environment, so a role's own shell can call tools its role file and the guard hook withhold
status: done
owner: alex
created: 2026-12-30T05:57:30Z
updated: 2026-12-30T08:58:38Z
transitions:
  - to: ready
    at: 2026-12-30T06:04:54Z
    by: orchestrator
  - to: in-progress
    at: 2026-12-30T06:12:04Z
    by: agent-S-1086
  - to: review
    at: 2026-12-30T08:43:36Z
    by: agent-S-1086
  - to: validate
    at: 2026-12-30T08:47:59Z
    by: flai
  - to: done
    at: 2026-12-30T08:58:38Z
    by: orchestrator
tags: [flai]
topics: [mcp, security]
touches: [design/adrs, flai/internal/serve/agents.go, flai/internal/serve/agents_state.go, flai/internal/serve/assistant.go, flai/internal/serve/agents_state_test.go, flai/internal/serve/assistant_test.go, flai/internal/mcpserver/gate.go, flai/internal/mcpserver/gate_test.go, flai/internal/mcpserver/server.go, flai/internal/mcpserver/orchestrate.go, flai/internal/guard/claudecode.go, flai/internal/guard/claudecode_test.go, flai/internal/guard/mcpbearer.go, flai/internal/guard/mcpbearer_test.go, flai/internal/guard/call.go, flai/internal/guard/guard.go, flai/cmd/guard.go, flai/cmd/mcp_http.go, flai/cmd/mcp_judge.go, flai/cmd/mcp_judge_test.go, flai/cmd/mcp_http_test.go, docs/users/flai-reference.md, docs/users/flai.md, docs/operators/index.md, design/system/strategic-agents.md, design/system/flai-cli.md, design/conventions/strategic-agents.md, template/root/design/conventions/strategic-agents.md, template/CHANGELOG.md, design/issues/I-0478-the-http-mcp-server-registers-every-tool-for-every-bound-caller-and-gates-only.md, design/issues/summary.md, flai/internal/serve/agents_test.go, flai/internal/harness/container.go, flai/internal/harness/container_test.go, flai/internal/serve/container.go, flai/internal/serve/container_test.go, design/issues/I-0590-on-the-host-a-role-can-read-the-project-s-mcp-token-with-its-harness-s-read.md, design/issues/I-0591-the-http-mcp-server-s-orchestrator-permission-checks-read-the-manifest-as-it.md, design/issues/I-0592-over-http-auto-approve-never-reaches-a-story-s-agent-whose-configured-name-the.md]
agent:
  harness: claude-code
  model: claude-opus-5-6
  config:
    effort: high
  roles:
    explore:
      model: claude-haiku-5-5
usage:
  source: log
  seconds: 9115
  priced_by: harness
  turns:
    - day: 2026-12-30
      test_runs: 18
      hand_edits: 1
      work: 89
  subagents:
    - type: verifier
      runs: 5
      calls: 66
      cost: 3.6133
      last: 2026-12-30T08:40:24Z
  models:
    - model: claude-opus-5-6
      input: 4472
      output: 159664
      cache_read: 21482232
      cache_write: 951717
      cost: 15.1214
    - model: claude-sonnet-5-6
      input: 152
      output: 116753
      cache_read: 6445413
      cache_write: 720382
      cost: 3.6133
  strategic:
    - kind: planner
      seconds: 351
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 49
          output: 2098
          cache_read: 6506823
          cache_write: 382435
          cost: 5.0021
    - kind: orchestrator
      seconds: 403
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 53
          output: 522
          cache_read: 2150565
          cache_write: 220742
          cost: 2.9757
        - model: claude-sonnet-5-6
          input: 18
          output: 90
          cache_read: 584974
          cache_write: 149219
          cost: 0.3863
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
cost_of_delay:
  inputs:
    time_lost_per_cycle: 6m
    by: orchestrator
    at: 2026-12-30T06:03:02Z
  value: 15
  by: planner-S-1086
  at: 2026-12-30T06:03:17Z
forecast:
  duration: 2h
  delivery: 2026-12-30T10:10:00Z
  basis: "Its own forecast of 2h; 2nd in the pull order with an in-progress limit of 4, behind S-1014 and S-0241."
  by: flai
  at: 2026-12-30T06:11:44Z
finalized:
  by: orchestrator
  at: 2026-12-30T06:04:00Z
evidence:
  - criterion: The cause I-0478 describes no longer occurs, with a test that reproduces it where one fits
    commit: 866b87bc308801ecbb083589f5abe49e98f89f82
    files: [flai/internal/mcpserver/gate.go, flai/internal/mcpserver/server.go, flai/cmd/mcp_judge.go, flai/cmd/mcp_http.go, flai/cmd/mcp_judge_test.go, flai/internal/serve/agents.go, flai/internal/serve/agents_state.go, flai/internal/serve/assistant.go, flai/internal/guard/mcpbearer.go, flai/internal/harness/container.go, flai/internal/serve/container.go]
    test: "TestMCPOverHTTPRefusesARunTheToolsItsRoleFileWithholds fails without the judge and passes with it; the close-out passed at this commit"
    by: agent-S-1086
    at: 2026-12-30T08:43:19Z
  - criterion: "I-0478 is closed with `flai issue close I-0478 --reason` saying what fixed it"
    commit: 866b87bc308801ecbb083589f5abe49e98f89f82
    files: [design/issues/I-0478-the-http-mcp-server-registers-every-tool-for-every-bound-caller-and-gates-only.md, design/issues/summary.md]
    test: "I-0478 is status closed with the reason naming S-1086, ADR-0413, and what stays open; flai check passed in the close-out"
    by: agent-S-1086
    at: 2026-12-30T08:43:19Z
---
# S-1086 The HTTP MCP server registers every tool for every bound caller and gates only the orchestrator's role, while a run's bearer is in its agent's environment, so a role's own shell can call tools its role file and the guard hook withhold

## Goal

This story remediates [I-0478](../../../design/issues/I-0478-the-http-mcp-server-registers-every-tool-for-every-bound-caller-and-gates-only.md), "The HTTP MCP server registers every tool for every bound caller and gates only the orchestrator's role, while a run's bearer is in its agent's environment, so a role's own shell can call tools its role file and the guard hook withhold", which the analyses in [2026-12-14-all.md](../../../design/analysis/2026-12-14-all.md), [2026-12-21-all.md](../../../design/analysis/2026-12-21-all.md) and [2026-12-30-all.md](../../../design/analysis/2026-12-30-all.md) found. The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [x] The cause I-0478 describes no longer occurs, with a test that reproduces it where one fits
- [x] I-0478 is closed with `flai issue close I-0478 --reason` saying what fixed it

## Tasks
- T-4663 Decide in an ADR how the HTTP MCP server holds a run's caller to its role
- T-4664 A run's record gives its role and what the operator allowed it for the message, for the MCP server to read
- T-4665 The MCP server asks a judge before each tool call, and the guard reads a flai tool's raw arguments for it
- T-4666 flai guard refuses a role's and a sub-agent's shell line that takes the MCP server's bearer
- T-4667 Over HTTP, a call that presents a run's credential is judged by the guard as that run's role
- T-4668 Say in the design, the guides, and the convention that the HTTP MCP server holds a run to its role, and close I-0478
- T-4676 A strategic agent's container mounts /dev/null over the project's MCP token

## Notes

The analyzer found I-0478: the analyses the goal links give its evidence.

Strategic usage carried over from I-0478: analyzer 2m40s, 1.7994 USD.

### Planning

**The solution proposed.** The issue recommends none, so this is the planner's, for T-4663 to decide.

- **The server judges with the guard's own rules.** `guard.Decide` takes a call that names no harness, and holds a role to its role file, conditions and permissions included. The HTTP server knows which run a credential binds (ADR-0348). So it can judge each tool call as that run's role before the tool runs, and the hook and the server cannot disagree.
- **The assistant's message is the one missing input.** What the operator allowed for one message is only in the turn's environment, so `releasePublish` leaves the assistant unchecked. T-4664 records it on the run.
- **Two callers the gate cannot tell apart.** A sub-agent presents its session's bearer. A role's shell can read the project's token from `.flai-cache/mcp.token`, whose caller ADR-0348 serves unbound. T-4666 has the guard refuse the shell line that takes either. That is a reading of the line, so an interpreter gets past it: S-1087 works on that.

Read, not run: the gap itself, as the analyses say. T-4667's test is the first to show it.

**Who is affected.** Only runs that reach flai over HTTP: agents in a container, and each turn of the assistant. Claude Code on the host uses stdio.

**Touches.** The story declared none.

- Design: `design/adrs/` for the ADR, kept as a folder since flai gives the ADR's number when it is written. `design/system/strategic-agents.md`, `design/system/flai-cli.md`, `docs/users/flai.md`, `docs/operators/index.md`, and `design/conventions/strategic-agents.md` with its template copy each describe what this changes.
- Layout, read in the code: `flai/cmd/mcp_http.go` and `flai/cmd/guard.go`; `flai/internal/mcpserver/server.go` and `orchestrate.go`; `flai/internal/guard/call.go` and `claudecode.go`; `flai/internal/serve/agents.go`, `agents_state.go`, and `assistant.go`; and their tests.
- Co-change with those (`flai touches suggest`): `docs/users/flai-reference.md`, `flai/internal/guard/guard.go`, `flai/cmd/guard_test.go`, and `template/CHANGELOG.md`.
- New files: `gate.go`, `mcpbearer.go`, and `mcp_judge.go`, each with its test.
- Declared by the second criterion: I-0478's file and `design/issues/summary.md`.
- Left out: `flai/internal/mcpserver/folder.go`, `flai/cmd/mcp.go`, and `docs/operators/settings.md`, which co-change lists, since the folder server, stdio, and every setting stay as they are.

**After.** None. S-1087 changes the same package and writes nothing this story reads.

**Forecast.** 2h. `flai forecast` says 1h33m, from only 3 stories of this size on this model. Raised because S-0897, on the same server and packages, took 1h32m of agent work in five tasks. This has six, with a test for each role.

**Cost of delay.** 15 USD a week: `flai cod`'s figure, unadjusted, from the 6m a cycle asked on TH-1746, which the orchestrator set. No occurrence is recorded, so it prices upkeep and not the exposure.
- 2026-12-30T08:47:59Z: moved to validate: approved by orchestrator at 2026-12-30T08:46:31Z; flai serve pulled it into the validating lane validate, first in approval order among the eligible, the lane then holding 1 of its limit of 1 (ADR-0394)

### Accepted by the orchestrator

- Verified: 866b87bc308801ecbb083589f5abe49e98f89f82
- Lane: S-1086-20261230T084800Z
- Enqueued verified: 866b87bc308801ecbb083589f5abe49e98f89f82
- At: 2026-12-30T08:58:38Z

Verdict: accept, both criteria met, at 866b87bc308801ecbb083589f5abe49e98f89f82

- 1: flai/cmd/mcp_judge.go, flai/cmd/mcp_http.go, flai/cmd/guard.go, flai/internal/mcpserver/gate.go, flai/internal/mcpserver/server.go, flai/internal/mcpserver/orchestrate.go, flai/internal/serve/agents.go, flai/internal/serve/agents_state.go, flai/internal/serve/assistant.go, flai/internal/serve/container.go, flai/internal/guard/call.go, flai/internal/guard/claudecode.go, flai/internal/guard/guard.go, flai/internal/guard/mcpbearer.go, flai/internal/harness/container.go, flai/cmd/mcp_judge_test.go, flai/internal/mcpserver/gate_test.go, flai/internal/guard/mcpbearer_test.go
- 2: design/issues/I-0478-the-http-mcp-server-registers-every-tool-for-every-bound-caller-and-gates-only.md, design/issues/summary.md
