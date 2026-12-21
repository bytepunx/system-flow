---
id: S-1023
type: story
nature: remediation
title: "The dashboard's Template upgrade page fails on every project: flai's upgrade host methods refuse the project field the dashboard adds to every call"
status: done
owner: alex
created: 2026-12-20T12:13:25Z
updated: 2026-12-20T13:34:16Z
transitions:
  - to: ready
    at: 2026-12-20T12:31:03Z
    by: alex
  - to: in-progress
    at: 2026-12-20T12:38:28Z
    by: agent-S-1023
  - to: review
    at: 2026-12-20T13:30:29Z
    by: agent-S-1023
  - to: validating
    at: 2026-12-20T13:33:36Z
    by: flai
  - to: done
    at: 2026-12-20T13:34:16Z
    by: orchestrator
tags: []
touches: [flai/internal/channel/channel.go, flai/internal/channel/channel_test.go, flai/internal/hostapi/upgrade_test.go, flai/internal/hostapi/settings_test.go, design/system/dashboard-host-channel.md, design/issues/I-0507-the-dashboard-s-template-upgrade-page-fails-on-every-project-flai-s-upgrade.md, design/issues/summary.md]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 3139
  priced_by: harness
  turns:
    - day: 2026-12-20
      ceremony: 2
      work: 32
  subagents:
    - type: general-purpose
      runs: 2
      calls: 24
      cost: 0.8033
      last: 2026-12-20T12:55:36Z
  models:
    - model: claude-opus-5-5
      input: 136
      output: 29789
      cache_read: 9013493
      cache_write: 518693
      cost: 5.8414
  strategic:
    - kind: planner
      seconds: 198
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 50
          output: 14752
          cache_read: 3021520
          cache_write: 159328
          cost: 2.1742
    - kind: orchestrator
      seconds: 157
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 32
          output: 323
          cache_read: 1003325
          cache_write: 200016
          cost: 0.4449
cost_of_delay:
  inputs:
    time_lost_per_cycle: 15m
    by: flai
    at: 2026-12-20T12:13:25Z
  value: 37.5
  by: planner-S-1023
  at: 2026-12-20T12:16:24Z
forecast:
  duration: 40m
  delivery: 2026-12-21T02:36:00Z
  basis: "flai forecast's 20m from 168 s per unit over 88 medium remediation stories times size 7, doubled because the close-out of a story under flai/ runs the integration and smoke tiers and the new test needs a channeltest harness; delivery moved by the same 20m."
  by: planner-S-1023
  at: 2026-12-20T12:16:24Z
finalized:
  by: alex
  at: 2026-12-20T12:13:37Z
---
# S-1023 The dashboard's Template upgrade page fails on every project: flai's upgrade host methods refuse the project field the dashboard adds to every call

## Goal

This story remediates [I-0507](../../../design/issues/I-0507-the-dashboard-s-template-upgrade-page-fails-on-every-project-flai-s-upgrade.md), "The dashboard's Template upgrade page fails on every project: flai's upgrade host methods refuse the project field the dashboard adds to every call". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [x] The cause I-0507 describes no longer occurs, with a test that reproduces it where one fits
- [x] I-0507 is closed with `flai issue close I-0507 --reason` saying what fixed it

## Tasks
- T-4345 The channel removes project from a call's params once it has checked it, before the method reads them
- T-4346 A test calls each upgrade method and settings.harness_test through the channel with the project field the dashboard adds
- T-4347 The channel design says the channel removes project before dispatch, and I-0507 is closed

## Notes

Cost of delay inputs set by flai from I-0507. time_lost_per_cycle 15m: 15m per occurrence × 1 occurrence ÷ 1 cycle of 168h (first reported 2026-12-20T08:43:10Z, 0.1 days before this story; under one cycle counts as one).

### Planning

Proposed solution: `Client.call` in `flai/internal/channel/channel.go` removes `project` from a call's params once it has checked it against the served key, before the method reads them. This fixes the cause at the one place every call passes, rather than in each strict decoder. It also fixes a second instance the issue does not name: `harnessTest` in `flai/internal/hostapi/settings.go` decodes `settings.harness_test`'s whole params with `DisallowUnknownFields` too, so the dashboard's harness test refuses `project` the same way. No host method reads `project` from its params (I-0163; the only `json:"project"` fields in `flai/internal/hostapi` are in answers), so removing it changes no method's input.

Touches, none declared before this plan:

| Touch | Source | Why |
|-------|--------|-----|
| `flai/internal/channel/channel.go` | layout | `Client.call`, where `project` is checked and passed on (T-4345) |
| `flai/internal/channel/channel_test.go` | layout | the channel's own test of the removal (T-4345) |
| `flai/internal/hostapi/upgrade_test.go` | layout | the reproduction: each `upgrade.*` method called through the channel with `project` (T-4346) |
| `flai/internal/hostapi/settings_test.go` | layout | the same for `settings.harness_test` (T-4346) |
| `design/system/dashboard-host-channel.md` | design | item 19 of its Decision describes `project` in a call's params (T-4347) |

Left out of `flai touches suggest`'s co-change list: `flaiover/src/lib/server/agent.ts`, whose comment stays true since the dashboard still sends `project`; `flai/internal/hostapi/upgrade.go` and `settings.go`, whose decoders stay strict; and the docs and settings index, since no command, setting, or user-facing behaviour changes. The issue file under `design/issues/` is written by `flai issue close`, a folder flai writes, so it is no touch (ADR-0284).

Forecast 40m, adjusted from flai's 20m (168 s per unit over 88 medium remediation stories, size 7): a story under `flai/` runs the integration and smoke tiers in its close-out, and T-4346 builds a test on `channeltest.Dashboard`. Delivery is flai's, moved by the same 20m.

Cost of delay value 37.50 USD a week stands as `flai cod` gives it from the operator's input, 15m lost per 168h cycle at 150 USD an hour. It may understate: the issue says the page fails on every project, and a template upgrade then runs only from a shell. The input is the operator's, so it is left as it is.

No `after`: the story reads no other open story's output.
- 2026-12-20T13:33:36Z: moved to validating: approved by orchestrator at 2026-12-20T13:32:55Z; flai serve pulled it into the validating lane validating, first in approval order among the eligible, the lane then holding 1 of its limit of 1 (ADR-0394)

### Accepted by the orchestrator

- Verified: 8a4e1e7d8f2cde727fde94b018f7d36838572b19
- Lane: S-1023-20261220T133337Z
- Enqueued verified: 8a4e1e7d8f2cde727fde94b018f7d36838572b19
- At: 2026-12-20T13:34:16Z

Verdict: accept. Both criteria met at 8a4e1e7; every changed file is within the story's touches; flai verify passed every step at the head.
- 1: flai/internal/channel/channel.go, flai/internal/channel/channel_test.go, flai/internal/hostapi/upgrade_test.go, flai/internal/hostapi/settings_test.go, design/system/dashboard-host-channel.md
- 2: design/issues/I-0507-the-dashboard-s-template-upgrade-page-fails-on-every-project-flai-s-upgrade.md, design/issues/summary.md
