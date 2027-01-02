---
id: S-1161
type: story
nature: remediation
title: On the host a role can read the project's MCP token with its harness's Read tool, which no hook sees, and be served over HTTP as the operator's own session, unjudged
status: backlog
owner: alex
created: 2027-01-02T08:59:20Z
updated: 2027-01-02T12:36:52Z
transitions: []
tags: [cli]
topics: [mcp, security]
touches: [design/adrs/README.md, flai/internal/harness/adapters.go, flai/internal/harness/harness_test.go, flai/internal/guard/call.go, flai/internal/guard/opencode.go, flai/internal/guard/opencode_test.go, flai/internal/guard/mcpbearer.go, flai/internal/guard/mcpbearer_test.go, flai/internal/guard/guard.go, flai/cmd/guard.go, flai/cmd/guard_test.go, docs/users/flai-reference.md, design/system/strategic-agents.md, design/system/agent-adapters.md, design/system/flai-cli.md, docs/users/flai.md, docs/operators/index.md, design/issues/I-0590-on-the-host-a-role-can-read-the-project-s-mcp-token-with-its-harness-s-read.md, design/issues/summary.md]
agent:
  harness: claude-code
  model: claude-opus-5-6
  config:
    effort: high
  roles:
    explore:
      model: claude-haiku-5-5
usage:
  source: sum
  seconds: 0
  models: []
  strategic:
    - kind: planner
      seconds: 208
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 32
          output: 24733
          cache_read: 3584984
          cache_write: 297718
          cost: 3.5935
cost_of_delay:
  inputs:
    time_lost_per_cycle: 10m
    by: flai
    at: 2027-01-02T08:59:20Z
  value: 25
  by: planner-S-1161
  at: 2027-01-02T11:29:01Z
forecast:
  duration: 1h15m
  delivery: 2027-01-04T11:04:00Z
  basis: "Its own forecast of 1h15m; 37th in the pull order with an in-progress limit of 2, behind S-1148, S-1167, S-1159, S-1166, S-1156, S-1118, S-1153, S-1149, S-1147, S-1150, S-0241, S-1014, S-0998, S-0999, S-1000, S-1001, S-1002, S-1003, S-1004, S-1005, S-1006, S-1007, S-1119, S-1120, S-1121, S-1122, S-1123, S-1124, S-1125, S-1126, S-1127, S-1128, S-1129, S-1151, S-1154, S-1155, S-1157 and S-1158."
  by: flai
  at: 2027-01-02T12:36:52Z
finalized:
  by: orchestrator
  at: 2027-01-02T11:31:16Z
---
# S-1161 On the host a role can read the project's MCP token with its harness's Read tool, which no hook sees, and be served over HTTP as the operator's own session, unjudged

## Goal

This story remediates [I-0590](../../../design/issues/I-0590-on-the-host-a-role-can-read-the-project-s-mcp-token-with-its-harness-s-read.md), "On the host a role can read the project's MCP token with its harness's Read tool, which no hook sees, and be served over HTTP as the operator's own session, unjudged". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0590 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0590 is closed with `flai issue close I-0590 --reason` saying what fixed it

## Tasks
- T-5022 Every Claude Code session flai starts is denied its file tools on the project's MCP token, and an ADR records how each harness is held
- T-5023 flai guard refuses an OpenCode sub-agent's read and search of the project's MCP token file, as it refuses the shell line that reads it
- T-5024 The design and the guides say how an agent is kept from the project's MCP token on the host, and I-0590 is closed

## Notes

Cost of delay inputs set by flai from I-0590. time_lost_per_cycle 10m: 10m per occurrence × 1 occurrence ÷ 1 cycle of 168h (first reported 2026-12-30T06:40:19Z, 3.1 days before this story; under one cycle counts as one).

### Planning

**The solution proposed.** The issue names two ways: hook the file tools, or deny the path in each harness's permission rules. This plan takes the second on Claude Code and the guard on OpenCode, since each is the cheaper hold there.

- On Claude Code, flai passes `--disallowedTools "Read(//**/.flai-cache/mcp.token)"` to every session it starts. A Read rule is meant to cover Grep and Glob too, and the session's sub-agents. It costs nothing per read, needs no change to a project's `.claude/settings.json`, and holds as soon as flai is upgraded. A hook would start a process for each read, and would reach only projects that upgraded their template.
- On OpenCode, the plugin already hands the guard every call, so the guard only has to judge a read. OpenCode runs no strategic role, so there it holds a story's sub-agents.

**Not tried yet.** That Claude Code holds Grep and a sub-agent to the rule is taken from its documentation, not from a run. T-5022 tries it first, and says what to do if it does not hold.

**What stays open.** Code an interpreter runs, such as a line of Python, can still read the file on the host. ADR-0413 already names that, and only a container's mount closes it. The instance in I-0590 is about the file tools, so this story leaves it, and the ADR and the guides say so.

**The story's own agent.** The Claude Code rule holds it as well, though the guard's shell rule does not yet: the delegate decided on TH-1534 that S-1002 is to refuse it the token, and nothing it does needs the file. On OpenCode that is left to S-1002.

**Touches.** The story declared none.

- From the issue and the code: `adapters.go`, which writes each Claude Code session's arguments; `mcpbearer.go`, which holds the shell rule; `call.go` and `opencode.go`, which read OpenCode's calls; `guard.go` and `cmd/guard.go`, whose comment and help say that the Read tool is not seen; and their tests.
- From the design and the guides that state the gap: `strategic-agents.md`, `docs/users/flai.md`, and `docs/operators/index.md`. `agent-adapters.md` and the `flai guard` row in `flai-cli.md` describe what changes.
- From co-change and the layout: `docs/users/flai-reference.md`, generated from the help; `design/adrs/README.md`, the index the new ADR enters; and the issue and `summary.md`, which closing it writes. The ADR's own file has no name yet, and `flai task done` adds it.
- Left out of co-change: `docs/operators/settings.md` and `template/CHANGELOG.md`, since no setting and no template file changes. If the trial calls for a hook, `.claude/settings.json`, its template copy, and the changelog join.

**No `after`.** This story reads nothing another open story writes. S-1002 changes some of the same guard files, which a trial merge judges.

**Forecast.** 1h15m. flai's own figure is 53m, from 19 done remediation stories. It is raised because no two tasks run together, and the first tries the rule on a live Claude Code and writes an ADR.

**Cost of delay.** 25 USD a week, flai's own figure: 10m lost a week at 150 USD an hour. It counts the time lost to the one report, not what an unjudged call could do, which no input of the operator's prices.
