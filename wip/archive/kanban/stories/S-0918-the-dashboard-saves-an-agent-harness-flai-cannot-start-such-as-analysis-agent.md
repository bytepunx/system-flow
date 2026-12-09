---
id: S-0918
type: story
nature: remediation
title: The dashboard saves an agent harness flai cannot start, such as analysis.agent harness meclod, and the run that needs it fails only when it starts
status: done
owner: alex
created: 2026-12-09T00:06:29Z
updated: 2026-12-09T02:26:36Z
transitions:
  - to: ready
    at: 2026-12-09T00:43:47Z
    by: orchestrator
  - to: in-progress
    at: 2026-12-09T00:55:52Z
    by: agent-S-0918
  - to: review
    at: 2026-12-09T02:25:06Z
    by: agent-S-0918
  - to: done
    at: 2026-12-09T02:26:36Z
    by: orchestrator
tags: [flai, settings]
topics: [settings, harness]
touches: [flai/internal/manifest/agent.go, flai/internal/manifest/agent_test.go, flai/internal/manifest/settings_test.go, flai/internal/harness/harness_test.go, flai/internal/check/analysis_test.go, flai/cmd/agent_test.go, flai/cmd/manifest_test.go, flai/internal/hostapi/writes_test.go, design/system/agent-adapters.md, docs/operators/settings.md, docs/users/flai.md, design/issues/I-0440-the-dashboard-saves-an-agent-harness-flai-cannot-start-such-as-analysis-agent.md, design/issues/summary.md, flai/internal/mcpserver/items_write_test.go, flai/internal/serve/agents_test.go, flai/internal/serve/default_agent_test.go, design/system/project-manifest.md]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 5364
  priced_by: harness
  turns:
    - day: 2026-12-09
      ceremony: 4
      work: 106
  models:
    - model: claude-opus-5-5
      input: 480
      output: 75384
      cache_read: 39013568
      cache_write: 999789
      cost: 15.2213
  strategic:
    - kind: planner
      seconds: 81
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 20
          output: 7440
          cache_read: 1317373
          cache_write: 67600
          cost: 0.9532
    - kind: orchestrator
      seconds: 127
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 26
          output: 202
          cache_read: 1058789
          cache_write: 102275
          cost: 0.3889
        - model: claude-sonnet-5-5
          input: 8
          output: 892
          cache_read: 85600
          cache_write: 43352
          cost: 0.1084
    - kind: analyzer
      seconds: 106
      estimated: true
      models:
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
cost_of_delay:
  inputs:
    time_lost_per_cycle: 62h
    by: flai
    at: 2026-12-09T00:06:29Z
  value: 9300
  by: planner-S-0918
  at: 2026-12-09T00:38:26Z
forecast:
  duration: 1h
  delivery: 2026-12-09T02:07:00Z
  basis: "Its own forecast of 1h; 1st in the pull order with an in-progress limit of 3, behind S-0895, S-0898 and S-0899."
  by: flai
  at: 2026-12-09T00:43:50Z
finalized:
  by: orchestrator
  at: 2026-12-09T00:42:47Z
---
# S-0918 The dashboard saves an agent harness flai cannot start, such as analysis.agent harness meclod, and the run that needs it fails only when it starts

## Goal

This story remediates [I-0440](../../../design/issues/I-0440-the-dashboard-saves-an-agent-harness-flai-cannot-start-such-as-analysis-agent.md), "The dashboard saves an agent harness flai cannot start, such as analysis.agent harness meclod, and the run that needs it fails only when it starts", which the analysis in [2026-12-02-all.md](../../../design/analysis/2026-12-02-all.md) found. The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [x] The cause I-0440 describes no longer occurs, with a test that reproduces it where one fits
- [x] I-0440 is closed with `flai issue close I-0440 --reason` saying what fixed it

## Tasks
- T-3818 manifest refuses an agent harness flai cannot start, in validate, with the names it can start
- T-3819 flai check, flai manifest set, flai agent set, and the host API's settings.manifest each refuse harness meclod, tested
- T-3820 Docs say a save and flai check refuse a harness flai cannot start, naming the ones it can
- T-3821 Close I-0440 saying the save and flai check now refuse a harness flai cannot start

## Notes

The analyzer found I-0440: the analysis the goal links gives its evidence.

Cost of delay inputs set by flai from I-0440. time_lost_per_cycle 62h carried over from I-0440's Impact section.

Strategic usage carried over from I-0440: analyzer 1m46s, 1.1930 USD.

### Planning

The cause, read in the code. `validate` in `flai/internal/manifest/agent.go` checks a harness against `harnessPattern` alone. Every save goes through it: `flai manifest set` (`EditSettings`), `flai agent set` (`WriteAgent`), `flai edit` and `item_edit`, and the host API's `settings.manifest` and `settings.default_agent`; `flai check` reaches it too. The names flai can start are the keys of `harness.Adapters` in `flai/internal/harness/harness.go`, consulted only at the start (`UnknownRefusal`). `harness` imports `manifest`, so `validate` cannot read them.

The proposed fix. `manifest` keeps the names flai can start, with `none` (ADR-0242) beside them, and `validate` refuses any other after the pattern check, naming the harnesses it can start and where to set one. A test in `harness` keeps the two lists in step. One check then covers the project's default, each role, `planning.agent`, `analysis.agent`, `digest.agent`, the orchestrator's agent, and a story's own. The dashboard's strategic pages already show a `settings.manifest` refusal beside its field (`StrategicSettings.svelte`), which ADR-0101 asks for. `command` stays valid at save, since whether a host command is set is the host's. No item, archived or open, and no manifest names a harness outside the list today, so `flai check` finds nothing new on this repository.

Touches, by source:

| Touch | Source | Why |
|-------|--------|-----|
| `flai/internal/manifest/agent.go`, `agent_test.go` | layout | `validate` and `harnessPattern`. |
| `flai/internal/manifest/settings_test.go` | layout | `EditSettings` refuses `analysis.agent` with its field. |
| `flai/internal/harness/harness_test.go` | layout | Keeps the manifest's list in step with `harness.Adapters`. |
| `flai/internal/check/analysis_test.go` | layout | `flai check` reports the analysis agent's harness. |
| `flai/cmd/agent_test.go`, `flai/cmd/manifest_test.go` | layout | `flai agent set` and `flai manifest set`. |
| `flai/internal/hostapi/writes_test.go` | layout | `settings.manifest`, the dashboard's write. |
| `design/system/agent-adapters.md` | design | § Model names and files the harness reads says the writes accept any harness. |
| `docs/operators/settings.md` | design | The `agent.harness` and strategic agents' rows. |
| `docs/users/flai.md` | design | § Who works a story: its agent. |
| `design/issues/I-0440-…`, `design/issues/summary.md` | goal | `flai issue close` writes them. |

`flai touches suggest` lists only weak co-changes, none above 23%: `design/system/flai-cli.md`, `docs/users/flai-reference.md`, `docs/operators/index.md`, and others. None describes the harness check, so none is added. `flai/internal/harness/harness.go` co-changes at 5%; it is left out, since the fix reads its map from a test only, and `task_done` widens the touches if the agent changes it. No folder touch is kept. No `after`: the story reads nothing another open story writes.

Forecast: `flai forecast` gives 32m (median 128 s per size unit over 101 done remediation stories, size 15). Raised to 1h: the four tasks run in three sequential layers, and the touches under `flai/` select the integration tier at close-out, about 20 minutes alone.

Cost of delay: `flai cod` gives 9300 USD a week from the operator's input, 62h lost per 168h cycle at 150 USD an hour, one cycle a week. It stands as flai works it out from the input. It is an upper bound: I-0440 records one occurrence, and the 62h is the weekly analysis's stall rather than hours of work, so a smaller `time_lost_per_cycle` would lower it; that input is the operator's.

### Accepted by the orchestrator

- Verified: 0efa60537148ee0d9202553bec8c3d652d6fa5b3
- At: 2026-12-09T02:26:36Z

Verdict: pass at 0efa60537148ee0d9202553bec8c3d652d6fa5b3
- 1: flai/internal/manifest/agent.go, flai/internal/manifest/agent_test.go, flai/internal/hostapi/writes_test.go, flai/internal/harness/harness_test.go, flai/internal/check/analysis_test.go, flai/cmd/agent_test.go, flai/cmd/manifest_test.go, flai/internal/manifest/settings_test.go, design/system/agent-adapters.md, design/system/project-manifest.md, docs/operators/settings.md, docs/users/flai.md
- 2: design/issues/I-0440-the-dashboard-saves-an-agent-harness-flai-cannot-start-such-as-analysis-agent.md, design/issues/summary.md
