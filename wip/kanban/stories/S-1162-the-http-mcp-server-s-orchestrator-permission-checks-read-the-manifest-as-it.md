---
id: S-1162
type: story
nature: remediation
title: The HTTP MCP server's orchestrator permission checks read the manifest as it was when the server started, so a permission the operator turns on later is refused by the tool until the server restarts
status: backlog
owner: alex
created: 2027-01-02T08:59:21Z
updated: 2027-01-02T11:35:13Z
transitions: []
tags: [cli]
topics: [mcp, orchestration]
touches: [flai/internal/workitem/promotable.go, flai/internal/workitem/promotable_test.go, flai/internal/workitem/promote.go, flai/internal/workitem/promote_test.go, flai/internal/workitem/finalizable.go, flai/internal/workitem/finalizable_test.go, flai/internal/hostapi/writes_spec.go, flai/internal/hostapi/writes_outcome.go, flai/internal/mcpserver/orchestrate.go, flai/internal/mcpserver/orchestrate_test.go, flai/internal/mcpserver/items_write_test.go, flai/internal/mcpserver/queue_test.go, flai/internal/mcpserver/accept_test.go, flai/cmd/mcp_judge_test.go, design/system/strategic-agents.md, docs/operators/index.md, docs/users/flai.md, design/issues/I-0591-the-http-mcp-server-s-orchestrator-permission-checks-read-the-manifest-as-it.md, design/issues/summary.md]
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
      seconds: 187
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 32
          output: 22121
          cache_read: 3572687
          cache_write: 302192
          cost: 3.5746
    - kind: orchestrator
      seconds: 136
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 28
          output: 188
          cache_read: 1419727
          cache_write: 237056
          cost: 2.0872
cost_of_delay:
  inputs:
    time_lost_per_cycle: 10m
    by: flai
    at: 2027-01-02T08:59:21Z
  value: 25
  by: planner-S-1162
  at: 2027-01-02T11:32:37Z
forecast:
  duration: 53m
  delivery: 2027-01-04T10:13:00Z
  basis: "flai forecast's own 53m: median 150 s per unit of size over 19 done remediation stories on claude-opus-5-6 in the large band, times size 21 (2 criteria, 19 touches); 40th in the pull order with an in-progress limit of 2."
  by: planner-S-1162
  at: 2027-01-02T11:32:37Z
finalized:
  by: orchestrator
  at: 2027-01-02T11:35:13Z
---
# S-1162 The HTTP MCP server's orchestrator permission checks read the manifest as it was when the server started, so a permission the operator turns on later is refused by the tool until the server restarts

## Goal

This story remediates [I-0591](../../../design/issues/I-0591-the-http-mcp-server-s-orchestrator-permission-checks-read-the-manifest-as-it.md), "The HTTP MCP server's orchestrator permission checks read the manifest as it was when the server started, so a permission the operator turns on later is refused by the tool until the server restarts". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0591 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0591 is closed with `flai issue close I-0591 --reason` saying what fixed it

## Tasks
- T-5025 The orchestrator's permission checks read system-flow.yaml at each call, so a permission turned on or off holds at the next one
- T-5026 The orchestrator's tools read the order policy and the release policy from system-flow.yaml at each call, as they read its permissions
- T-5027 The design and the guides say which settings the HTTP MCP server reads at each call and which need a restart, and I-0591 is closed

## Notes

Cost of delay inputs set by flai from I-0591. time_lost_per_cycle 10m: 10m per occurrence × 1 occurrence ÷ 1 cycle of 168h (first reported 2026-12-30T06:40:22Z, 3.1 days before this story; under one cycle counts as one).

### Planning

**The solution proposed.** The two functions every orchestrator check goes through, `OrchestratorPermits` and `OrchestratorSetsCostOfDelay` in `flai/internal/workitem/promotable.go`, read `system-flow.yaml` at each call in place of the copy the server opened at its start. `Repo.SharedClaims` does so already, for the same reason. While the file cannot be read, the tool refuses, as `flai guard` takes every permission as off then.

**Not chosen.** Reading the whole manifest again before each tool call, as the server does with the workflow file, would end the restart for every setting. It needs a lock or an accessor around a field that many packages read, which is far more than this fault asks. So a change of any other setting still needs the restart, and the operators guide will say so.

**Beyond the issue's words.** The order policy and the release policy are read from the same old copy by the same tools, and `release_publish` could publish by a policy the operator has since changed. T-5026 covers them. It can be dropped alone if the operator wants the permissions only, with T-5027's words narrowed to match.

**No ADR.** ADR-0413 §2 already says that what a call is judged by is read at each call. This story brings the tools' own checks into line with it.

**Touches.** The story declared none.

- From the issue and the code: `promotable.go`, which holds the checks; `promote.go`, `finalizable.go`, and `mcpserver/orchestrate.go`, which read the policies; `hostapi/writes_spec.go` and `hostapi/writes_outcome.go`, which call the check on a project with no root.
- From the layout, the tests: `cmd/mcp_judge_test.go`, whose lab serves a project over HTTP and can change its manifest; `promotable_test.go`, a new file; and `promote_test.go`, `finalizable_test.go`, and the `orchestrate`, `items_write`, `queue`, and `accept` tests in `mcpserver`, most of which set a permission or a policy in memory today.
- From the design and the guides: `strategic-agents.md`, `docs/operators/index.md`, and `docs/users/flai.md`, which say what the server reads and when.
- From the second criterion: the issue and `summary.md`, which closing it writes.
- Left out of co-change: `design/system/flai-cli.md`, `docs/users/flai-reference.md`, `docs/operators/settings.md`, and `template/CHANGELOG.md`, since no command, help text, setting, or template file changes.

**After.** None: the story reads no other story's output. S-1125 also claims `orchestrate.go`, `finalizable.go`, and several of the same tests, and a trial merge judges that.

**Forecast.** 53m is flai's own figure and stands. The change in the code is small, but the tests that set permissions in memory have to be rewritten, which is about what 19 touches weigh.

**Cost of delay.** 25 USD a week is flai's figure from the input above, 10m a week at 150 USD an hour, and stands. The fault has been met once, in a test.
