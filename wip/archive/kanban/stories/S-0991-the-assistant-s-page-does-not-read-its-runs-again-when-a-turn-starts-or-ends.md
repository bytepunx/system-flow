---
id: S-0991
type: story
nature: remediation
title: The assistant's page does not read its runs again when a turn starts or ends, since flai serve's agent event for a turn reaches the dashboard with no story and is dropped
status: done
owner: alex
created: 2026-12-17T08:26:34Z
updated: 2026-12-17T11:01:39Z
transitions:
  - to: ready
    at: 2026-12-17T08:34:12Z
    by: assistant-c-20261217T082810Z-f9ac7c
  - to: in-progress
    at: 2026-12-17T09:42:13Z
    by: agent-S-0991
  - to: review
    at: 2026-12-17T10:47:17Z
    by: agent-S-0991
  - to: done
    at: 2026-12-17T11:01:39Z
    by: alex
tags: [flai, dashboard]
topics: [assistant, dashboard]
touches: [flai/internal/serve/serve.go, flai/internal/serve/agent_events.go, flai/internal/serve/role_test.go, flai/internal/serve/agent_events_test.go, flaiover/src/lib/server/agent.ts, flaiover/src/lib/server/agent.test.ts, flaiover/src/lib/roles.test.ts, design/system/strategic-agents.md, design/system/flaiover-dashboard.md, design/issues/I-0472-the-assistant-s-page-does-not-read-its-runs-again-when-a-turn-starts-or-ends.md, design/issues/summary.md]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 3913
  priced_by: harness
  turns:
    - day: 2026-12-17
      ceremony: 5
      work: 70
  subagents:
    - type: general-purpose
      runs: 2
      calls: 24
      cost: 0.3797
      last: 2026-12-17T09:43:51Z
  models:
    - model: claude-opus-5-5
      input: 216
      output: 30385
      cache_read: 21844268
      cache_write: 459692
      cost: 8.2159
  strategic:
    - kind: planner
      seconds: 16
      estimated: true
      models:
        - model: claude-haiku-5-5
          input: 20
          output: 44
          cache_read: 1972239
          cache_write: 20038
          cost: 0.1359
        - model: claude-opus-5-5
          input: 51
          output: 4593
          cache_read: 4733081
          cache_write: 51255
          cost: 1.6367
    - kind: orchestrator
      seconds: 21
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 9
          output: 78
          cache_read: 223468
          cache_write: 58166
          cost: 0.1015
    - kind: analyzer
      seconds: 98
      estimated: true
      models:
        - model: claude-fable-5-2
          input: 7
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
    time_lost_per_cycle: 20m
    by: flai
    at: 2026-12-17T08:26:34Z
  value: 50
  by: planner-S-0991
  at: 2026-12-17T08:30:59Z
forecast:
  duration: 34m
  delivery: 2026-12-17T10:32:00Z
  basis: "Its own forecast of 34m; 1st in the pull order with an in-progress limit of 2, behind S-0980 and S-0987."
  by: flai
  at: 2026-12-17T09:09:04Z
finalized:
  by: system-flow
  at: 2026-12-17T08:34:02Z
---
# S-0991 The assistant's page does not read its runs again when a turn starts or ends, since flai serve's agent event for a turn reaches the dashboard with no story and is dropped

## Goal

This story remediates [I-0472](../../../design/issues/I-0472-the-assistant-s-page-does-not-read-its-runs-again-when-a-turn-starts-or-ends.md), "The assistant's page does not read its runs again when a turn starts or ends, since flai serve's agent event for a turn reaches the dashboard with no story and is dropped", which the analysis in [2026-12-14-all.md](../../../design/analysis/2026-12-14-all.md) found. The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [x] The cause I-0472 describes no longer occurs, with a test that reproduces it where one fits
- [x] I-0472 is closed with `flai issue close I-0472 --reason` saying what fixed it

## Tasks
- T-4173 flai serve names an assistant turn in its agent notification and its agent event
- T-4174 The dashboard's hub names an assistant turn's agent event assistant, so the assistant's page reads its runs again
- T-4175 The design says how an assistant turn's agent notification and event are named, and I-0472 is closed

## Notes

The analyzer found I-0472: the analysis the goal links gives its evidence.

Cost of delay inputs set by flai from I-0472. time_lost_per_cycle 20m: 10m per occurrence × 2 occurrences ÷ 1 cycle of 168h (first reported 2026-12-13T02:01:25Z, 4.3 days before this story; under one cycle counts as one).

Strategic usage carried over from I-0472: analyzer 1m38s, 0.9252 USD.

### Planning

Proposed fix, from the issue's two instances. An assistant turn's run has role `assist`, no story, no item, and no role name. `agentAbout` in `flai/internal/serve/serve.go` has no case for it, so its `agent` notification falls through to `{project, story: ""}`. `flaiover/src/lib/server/agent.ts` takes an empty id and drops it. `runConcerns` in `flai/internal/serve/agent_events.go` falls through to `run.Role`, so the inbox's `agent` event names the turn `assist`, not the role's name. The fix names the turn on both sides as the curator's run is named:

- flai serve: `agentAbout` sends `{project, role: assist}` for a run that `assists()`. `runConcerns` names it `assistant`, type `role`, role `assist`.
- The dashboard: the hub maps `role: 'assist'` to `ASSISTANT`, `'assistant'`, beside `ORCHESTRATOR`, `ANALYZER`, and `CURATOR`. `concernsRole` on the assistant's page then matches it by the role's name, with no change to the page.

The issue's other remedy, the page following the `assistant` turn notices, is left out. It would leave the agent event dropped, which is the cause the first criterion names.

Touches:

| Path | Source | Why |
|------|--------|-----|
| `flai/internal/serve/serve.go` | design | `agentAbout`, named by I-0472's first instance |
| `flai/internal/serve/agent_events.go` | design | `runConcerns`, named by I-0472's Impact and the analysis |
| `flai/internal/serve/role_test.go` | layout | holds `agentAbout`'s table test |
| `flai/internal/serve/agent_events_test.go` | layout | holds `runConcerns`'s tests |
| `flaiover/src/lib/server/agent.ts` | design | the hub's `agent` mapping, named by I-0472 |
| `flaiover/src/lib/server/agent.test.ts` | layout | holds the hub's mapping test, with the curator's `role: curate` case |
| `flaiover/src/lib/roles.test.ts` | layout | holds `concernsRole`'s tests, named by I-0472's Impact |
| `design/system/strategic-agents.md` | design | § The assistant (S-0953) › How a turn runs, which says how a turn is recorded and told |
| `design/system/flaiover-dashboard.md` | design | the role pages' paragraph that names what the hub maps |
| `design/issues/I-0472-the-assistant-s-page-does-not-read-its-runs-again-when-a-turn-starts-or-ends.md` | declared | closed by criterion 2 |

`flai touches suggest S-0991` listed nothing: the story declared no touches. Every touch is a file, and none is a folder. The story names no `after`: it reads no output of another open story.

Figures:

- Forecast: 34m, delivery 2026-12-17T11:56:00Z, as `flai forecast S-0991` gives them once the ten touches are written. It stands: it rests on the median of 84 done remediation stories of the same model and size band. Before the touches were written, flai gave 7m from size 2, which counted the two criteria alone.
- Cost of delay value: 50 USD a week, as `flai cod S-0991` gives it from flai's input of 20m lost per 168h cycle at 150 USD an hour. It stands: the input is the operator's, set from I-0472's two occurrences.
