---
id: S-0936
type: story
nature: remediation
title: TestLayerGivesTheArgumentsScriptsAgentImageGives looks for PNPM_VERSION in install-tools.sh, which S-0905 moved to scripts/tools/pnpm/package.json, and fails on main
status: done
owner: alex
created: 2026-12-11T04:44:27Z
updated: 2026-12-11T08:18:12Z
transitions:
  - to: ready
    at: 2026-12-11T05:13:41Z
    by: orchestrator
  - to: in-progress
    at: 2026-12-11T07:37:04Z
    by: agent-S-0936
  - to: review
    at: 2026-12-11T08:16:46Z
    by: agent-S-0936
  - to: done
    at: 2026-12-11T08:18:12Z
    by: orchestrator
tags: [flai]
topics: [testing]
touches: [flai/internal/agentimage/layer_test.go, design/issues/I-0464-testlayergivestheargumentsscriptsagentimagegives-looks-for-pnpm-version-in.md, design/issues/summary.md]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 2386
  priced_by: harness
  turns:
    - day: 2026-12-11
      ceremony: 1
      test_runs: 2
      work: 52
  models:
    - model: claude-opus-5-5
      input: 116
      output: 12441
      cache_read: 13109288
      cache_write: 245705
      cost: 4.8368
  strategic:
    - kind: planner
      seconds: 114
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 54
          output: 12652
          cache_read: 3322618
          cache_write: 69539
          cost: 1.6153
    - kind: orchestrator
      seconds: 175
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 38
          output: 410
          cache_read: 1315729
          cache_write: 264934
          cost: 0.5469
        - model: claude-sonnet-5-5
          input: 4
          output: 29
          cache_read: 13750
          cache_write: 32565
          cost: 0.039
cost_of_delay:
  inputs:
    time_lost_per_cycle: 10m
    by: flai
    at: 2026-12-11T04:44:27Z
  value: 2.5
  by: planner-S-0936
  at: 2026-12-11T05:11:15Z
forecast:
  duration: 20m
  delivery: 2026-12-11T08:05:00Z
  basis: "Its own forecast of 20m; 1st in the pull order with an in-progress limit of 2, behind S-0933."
  by: flai
  at: 2026-12-11T07:37:00Z
finalized:
  by: alex
  at: 2026-12-11T04:47:02Z
---
# S-0936 TestLayerGivesTheArgumentsScriptsAgentImageGives looks for PNPM_VERSION in install-tools.sh, which S-0905 moved to scripts/tools/pnpm/package.json, and fails on main

## Goal

This story remediates [I-0464](../../../design/issues/I-0464-testlayergivestheargumentsscriptsagentimagegives-looks-for-pnpm-version-in.md), "TestLayerGivesTheArgumentsScriptsAgentImageGives looks for PNPM_VERSION in install-tools.sh, which S-0905 moved to scripts/tools/pnpm/package.json, and fails on main". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [x] The cause I-0464 describes no longer occurs, with a test that reproduces it where one fits
- [x] I-0464 is closed with `flai issue close I-0464 --reason` saying what fixed it

## Tasks
- T-3968 Confirm the layer arguments test reads pnpm's pin from scripts/tools/pnpm/package.json, and make it fail by name if the pin moves again
- T-3969 Close I-0464, citing fd8d6e9df and the test's new guard

## Notes

Cost of delay inputs set by flai from I-0464. time_lost_per_cycle 10m: 10m per occurrence × 1 occurrence ÷ 1 cycle of 168h (first reported 2026-12-10T03:04:46Z, 1.1 days before this story; under one cycle counts as one).

### Planning

The cause is already fixed on main. S-0902's commit fd8d6e9df ("read the pnpm pin from scripts/tools/pnpm/package.json in the layer arguments test") added `npmPin` to `flai/internal/agentimage/layer_test.go`. `TestLayerGivesTheArgumentsScriptsAgentImageGives` now takes `PNPM_VERSION` from `scripts/tools/pnpm/package.json` (10.34.5), the same pin as the Dockerfile's `ARG` default and the manifest's `agent.image.args`. The planner could not run the test, because no Go toolchain is on the planner's `PATH`. So the proposed remedy is to confirm the fix and make the test fail clearly if the pin moves again. The test's S-0745 comment still says that every pin comes from `scripts/install-tools.sh`, so the remedy corrects it. Then I-0464 is closed, citing fd8d6e9df.

Touches:

- `flai/internal/agentimage/layer_test.go`: design. The issue's instance names this test, and fd8d6e9df changed this file.
- `design/issues/I-0464-testlayergivestheargumentsscriptsagentimagegives-looks-for-pnpm-version-in.md` and `design/issues/summary.md`: layout. `flai issue close` writes these two files.

`flai touches suggest` listed nothing, because the story declared no touches. No folder touch is kept.

Figures:

- Forecast 20m, up from flai's 6m. flai sized the story at 2 with no touches. The story still changes a test under `flai/`, so its close-out runs the Go, integration, and smoke tiers.
- Cost of delay 2.5 USD a week, down from the 25 USD that flai's inputs give: 10m lost per 168h cycle at 150 USD an hour. That loss stopped when fd8d6e9df reached main on 2026-12-10. What is left is an open issue that `design/issues/summary.md` still lists: about 1m a cycle, or 2.5 USD a week. The inputs are left as flai set them.

The story names no `after`. It reads nothing that an open story writes.

### Accepted by the orchestrator

- Verified: 44f690e194cde8276a8b01225491c6db57ff4960
- At: 2026-12-11T08:18:12Z

Verdict: meets both acceptance criteria and breaks no convention, verified at 44f690e194cde8276a8b01225491c6db57ff4960

- 1: flai/internal/agentimage/layer_test.go
- 2: design/issues/I-0464-testlayergivestheargumentsscriptsagentimagegives-looks-for-pnpm-version-in.md, design/issues/summary.md
