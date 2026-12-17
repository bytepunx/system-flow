---
id: S-0987
type: story
nature: remediation
title: A planner start that falls in the seconds after an auto-upgrade restart fails because the project's HTTP MCP server is not up yet, and is not tried again for an hour or more
status: done
owner: alex
created: 2026-12-17T08:26:29Z
updated: 2026-12-17T09:43:59Z
transitions:
  - to: ready
    at: 2026-12-17T08:34:11Z
    by: assistant-c-20261217T082810Z-f9ac7c
  - to: in-progress
    at: 2026-12-17T08:36:11Z
    by: agent-S-0987
  - to: review
    at: 2026-12-17T09:42:05Z
    by: agent-S-0987
  - to: done
    at: 2026-12-17T09:43:59Z
    by: orchestrator
tags: [flai]
touches: [flai/internal/serve/agents_start.go, flai/internal/serve/agents.go, flai/internal/serve/mcpwait_test.go, flai/internal/serve/plan.go, flai/internal/serve/plan_test.go, flai/internal/serve/plancandidates.go, flai/internal/serve/plancandidates_test.go, flai/internal/serve/orchestrate.go, flai/internal/serve/orchestrate_test.go, flai/internal/serve/analyze.go, flai/internal/serve/curate.go, flai/internal/serve/role.go, design/system/strategic-agents.md, design/system/flai-cli.md, docs/users/flai.md, docs/operators/index.md, design/issues/I-0476-a-planner-start-that-falls-in-the-seconds-after-an-auto-upgrade-restart-fails.md, flai/internal/serve/agents_activity.go, flai/internal/serve/agents_launch.go, flai/internal/serve/agents_state.go, flai/internal/serve/replan.go, flai/internal/serve/restart.go, flai/internal/serve/stop.go, flai/internal/serve/container.go, design/issues/summary.md]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 3964
  priced_by: harness
  turns:
    - day: 2026-12-17
      ceremony: 3
      work: 41
  subagents:
    - type: general-purpose
      runs: 4
      calls: 124
      cost: 6.4345
      last: 2026-12-17T09:11:08Z
  models:
    - model: claude-opus-5-5
      input: 2433
      output: 114047
      cache_read: 21517220
      cache_write: 1165300
      cost: 13.5885
  strategic:
    - kind: planner
      seconds: 21
      estimated: true
      models:
        - model: claude-haiku-5-5
          input: 22
          output: 80
          cache_read: 2373395
          cache_write: 24635
          cost: 0.1635
        - model: claude-opus-5-5
          input: 96
          output: 12985
          cache_read: 8499986
          cache_write: 114208
          cost: 3.2389
    - kind: orchestrator
      seconds: 129
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 28
          output: 312
          cache_read: 1126283
          cache_write: 141875
          cost: 0.4569
        - model: claude-sonnet-5-5
          input: 6
          output: 119
          cache_read: 45327
          cache_write: 34544
          cost: 0.0671
    - kind: analyzer
      seconds: 97
      estimated: true
      models:
        - model: claude-fable-5-2
          input: 6
          output: 5231
          cache_read: 623054
          cache_write: 28285
          cost: 0.7865
        - model: claude-haiku-5-5
          input: 33
          output: 12547
          cache_read: 2158055
          cache_write: 43062
          cost: 0.1387
cost_of_delay:
  inputs:
    time_lost_per_cycle: 1h
    by: flai
    at: 2026-12-17T08:26:29Z
  value: 300
  by: planner-S-0987
  at: 2026-12-17T08:31:45Z
forecast:
  duration: 1h30m
  delivery: 2026-12-17T12:15:00Z
  basis: "flai forecast gave 37m (136 s per unit over 119 large-band remediation stories, size 16); raised to 1h30m, the agent time of the three closest serve start-path stories, S-0940 (80m), S-0751 (94m), and S-0897 (92m)."
  by: planner-S-0987
  at: 2026-12-17T08:31:45Z
finalized:
  by: system-flow
  at: 2026-12-17T08:33:59Z
---
# S-0987 A planner start that falls in the seconds after an auto-upgrade restart fails because the project's HTTP MCP server is not up yet, and is not tried again for an hour or more

## Goal

This story remediates [I-0476](../../../design/issues/I-0476-a-planner-start-that-falls-in-the-seconds-after-an-auto-upgrade-restart-fails.md), "A planner start that falls in the seconds after an auto-upgrade restart fails because the project's HTTP MCP server is not up yet, and is not tried again for an hour or more", which the analysis in [2026-12-14-all.md](../../../design/analysis/2026-12-14-all.md) found. The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [x] The cause I-0476 describes no longer occurs, with a test that reproduces it where one fits
- [x] I-0476 is closed with `flai issue close I-0476 --reason` saying what fixed it

## Tasks
- T-4176 Hold an agent's start while the project's HTTP MCP server is not up, as a start that waits for its image is held
- T-4178 Hold the planner's start for the HTTP MCP server
- T-4180 Hold the orchestrator's, the analyzer's, the curator's, and a defined role's starts for the HTTP MCP server
- T-4182 Describe the start held for the HTTP MCP server in the design and the docs, and close I-0476

## Notes

The analyzer found I-0476: the analysis the goal links gives its evidence.

Cost of delay inputs set by flai from I-0476. time_lost_per_cycle 1h carried over from I-0476's Impact section. Its Impact time_lost_per_cycle was taken rather than the 1h derived from its cost and count.

Strategic usage carried over from I-0476: analyzer 1m37s, 0.9252 USD.

### Planning

Proposed fix, from I-0476's two instances. `mcpEnv` in `flai/internal/serve/agents_start.go` refuses a start while the project's HTTP MCP server's state (`mcpServerAt`) is absent or stale. `plan` in `plan.go` records that refusal as a failed run. `planHeld` in `plancandidates.go` then keeps the item back for `planRetry`, one hour. The fix holds the start instead of refusing it, as an image wait already does (`imageWait`, `holdImage`, S-0751). The start is made again once the server's state shows it running, and fails as today only after a bound of about two minutes. A planner start that still fails for this reason is a candidate again at the next look, not an hour later. The planner, the story's agent, and the orchestrator, analyzer, curator, and defined roles all go through `startOf`, so each gets the hold. The assistant's turn keeps its immediate refusal: the operator is waiting on that answer.

Touches, and where each came from:

| Touch | Source | Why |
|-------|--------|-----|
| `flai/internal/serve/agents_start.go` | layout | `mcpEnv` and the hold; the story's agent's start |
| `flai/internal/serve/agents.go` | layout | `AgentRun` gains the held state beside `ImageHeld` |
| `flai/internal/serve/mcpwait_test.go` | layout | new test file for the hold |
| `flai/internal/serve/plan.go`, `plan_test.go` | layout | the planner's start holds; the test reproduces the instance |
| `flai/internal/serve/plancandidates.go`, `plancandidates_test.go` | layout | no `planRetry` hour for a start refused for the server |
| `flai/internal/serve/orchestrate.go`, `orchestrate_test.go`, `analyze.go`, `curate.go`, `role.go` | layout | the other strategic starts, each with an `imageWait` branch today |
| `design/system/strategic-agents.md` | design | § The unplanned backlog names `planRetry`; § In a container |
| `design/system/flai-cli.md` | design | `flai plan --candidates` says a failed run is left out for an hour |
| `docs/users/flai.md` | co-change (67%) | its `flai plan --candidates` paragraph |
| `docs/operators/index.md` | co-change (25%) | its container harness item, for the operator |
| I-0476's issue file | declared by the criteria | `flai issue close` writes it |

No folder touch. If the story's agent records the hold in a new ADR, `flai task done` widens the touches with it.

Figures:

- Forecast: `flai forecast` gave 37m, 136 s per unit of size times 16. Raised to 1h30m, the agent time of the closest stories on the same start path: S-0940 took 80m, S-0751 94m, and S-0897 92m. The delivery moves later by the same 53 minutes, to 2026-12-17T12:15Z.
- Cost of delay: `flai cod` gave 150 USD a week, 1h lost per cycle at one cycle a week. Raised to 300 USD a week: I-0476's Impact measured two failed planner starts in one week, on 2026-12-09 and 2026-12-11, out of 56 auto-upgrades. The operator's input, 1h per cycle, is unchanged.
- No `after`: the story reads nothing another open story writes.

### Accepted by the orchestrator

- Verified: caee86101e01a305b3243f02a416bb94ff73fe68
- At: 2026-12-17T09:43:59Z

Verdict: pass at caee86101e01a305b3243f02a416bb94ff73fe68
- 1: flai/internal/serve/agents_start.go, flai/internal/serve/plan.go, flai/internal/serve/plancandidates.go, flai/internal/serve/orchestrate.go, flai/internal/serve/analyze.go, flai/internal/serve/curate.go, flai/internal/serve/role.go, flai/internal/serve/agents.go, flai/internal/serve/mcpwait_test.go, flai/internal/serve/plan_test.go, flai/internal/serve/plancandidates_test.go, flai/internal/serve/orchestrate_test.go
- 2: design/issues/I-0476-a-planner-start-that-falls-in-the-seconds-after-an-auto-upgrade-restart-fails.md, design/issues/summary.md
