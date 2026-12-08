---
id: S-0890
type: story
nature: remediation
title: flai kluster deploy builds and loads the main checkout's kluster.components, not the story branch's, so a story that adds a component cannot deploy it before acceptance
status: done
owner: alex
created: 2026-12-08T08:46:50Z
updated: 2026-12-08T10:42:17Z
transitions:
  - to: ready
    at: 2026-12-08T09:00:30Z
    by: orchestrator
  - to: in-progress
    at: 2026-12-08T09:00:35Z
    by: agent-S-0890
  - to: review
    at: 2026-12-08T10:40:57Z
    by: agent-S-0890
  - to: done
    at: 2026-12-08T10:42:17Z
    by: orchestrator
tags: [flai, kluster]
topics: [kluster, manifest]
touches: [design/system/kluster.md, flai/internal/manifest/manifest_kluster.go, flai/internal/manifest/manifest_test.go, flai/internal/kluster/deploy.go, flai/internal/kluster/deploy_test.go, flai/cmd/kluster_test.go, docs/users/flai.md, docs/operators/settings.md, design/issues/I-0447-flai-kluster-deploy-builds-and-loads-the-main-checkout-s-kluster-components-not.md, design/issues/summary.md, design/issues/I-0451-a-story-s-checks-run-against-its-namespace-uses-main-s-checks-list-and-checks.md, flai/internal/hostapi/kluster.go]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 6036
  priced_by: harness
  turns:
    - day: 2026-12-08
      ceremony: 6
      test_runs: 1
      hand_edits: 1
      work: 176
  models:
    - model: claude-opus-5-5
      input: 6935
      output: 117854
      cache_read: 34637103
      cache_write: 984819
      cost: 15.6734
  strategic:
    - kind: planner
      seconds: 34
      estimated: true
      models:
        - model: claude-haiku-5-5
          input: 40
          output: 134
          cache_read: 838362
          cache_write: 120720
          cost: 0.0657
        - model: claude-opus-5-5
          input: 31
          output: 7180
          cache_read: 2049193
          cache_write: 60126
          cost: 0.9929
    - kind: orchestrator
      seconds: 227
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 78
          output: 774
          cache_read: 3208440
          cache_write: 300149
          cost: 1.1656
        - model: claude-sonnet-5-5
          input: 8
          output: 67
          cache_read: 81029
          cache_write: 44298
          cost: 0.1045
cost_of_delay:
  inputs:
    time_lost_per_cycle: 30m
    by: flai
    at: 2026-12-08T08:46:50Z
  value: 75
  by: planner-S-0890
  at: 2026-12-08T08:58:09Z
forecast:
  duration: 60m
  delivery: 2026-12-08T10:11:00Z
  basis: "flai forecast's 27m (122 s per unit over 97 large remediation stories, size 13) raised to 60m for five tasks in four layers across two Go packages and the integration and smoke tiers a flai/ change runs; S-0891, a kluster remediation of the same shape, was planned at 60m."
  by: planner-S-0890
  at: 2026-12-08T08:58:09Z
finalized:
  by: orchestrator
  at: 2026-12-08T09:00:25Z
---
# S-0890 flai kluster deploy builds and loads the main checkout's kluster.components, not the story branch's, so a story that adds a component cannot deploy it before acceptance

## Goal

This story remediates [I-0447](../../../design/issues/I-0447-flai-kluster-deploy-builds-and-loads-the-main-checkout-s-kluster-components-not.md), "flai kluster deploy builds and loads the main checkout's kluster.components, not the story branch's, so a story that adds a component cannot deploy it before acceptance". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [x] The cause I-0447 describes no longer occurs, with a test that reproduces it where one fits
- [x] I-0447 is closed with `flai issue close I-0447 --reason` saying what fixed it

## Tasks
- T-3770 Propose the fix for I-0447 to the operator and record it in the kluster design
- T-3772 The manifest package parses a manifest's kluster: block from bytes and validates its builds
- T-3774 A story's deploy builds and loads the kluster.build or kluster.components of the manifest at its branch's head, with a test that reproduces I-0447
- T-3775 flai kluster deploy of a story whose branch adds a component builds and loads it, end to end
- T-3777 The users' and operators' guides say a story's deploy builds its branch's kluster components, and I-0447 is closed

## Notes

Cost of delay inputs set by flai from I-0447. time_lost_per_cycle 30m: 30m per occurrence × 1 occurrence ÷ 1 cycle of 168h (first reported 2026-12-07T22:31:10Z, 0.4 days before this story; under one cycle counts as one).

### Planning

The cause is in `flai/internal/kluster/deploy.go`. Every entry point of a story's deploy passes main's manifest to `Cluster.DeployBy`: the CLI (`flai/cmd/kluster.go`), the dashboard (`flai/internal/hostapi/kluster.go`), and flai serve's job behind `kluster_deploy` (`flai/internal/serve/kluster.go`, `deployOnce`). `plan`, `builds`, and `steps` take `m.Kluster`, so the build steps and the images loaded are main's. The commands run in the story's worktree, but their argument lists come from main. Nothing reads the manifest at the branch's head. The issue's instance names the fix to build: a story's deploy reads `kluster.build` and `kluster.components` from the manifest at the commit it deploys, and `flai kluster promote` keeps reading main's. T-3770 puts that fix to the operator before any code is written, as the goal asks.

Touches, and where each came from:

| Touch | Source | Why |
|-------|--------|-----|
| `design/system/kluster.md` | design | § The steps and their variables and § Commands (S-0577, S-0578) say where a deploy's builds come from |
| `flai/internal/manifest/manifest.go` | layout | `Load` reads by path only; the branch's manifest comes as bytes from `git show` |
| `flai/internal/manifest/manifest_kluster.go` | layout, co-change | The `Kluster` block, its `UnmarshalYAML`, and `componentErrors` |
| `flai/internal/manifest/manifest_test.go` | layout | Tests of the new parse |
| `flai/internal/kluster/deploy.go` | design, layout | `DeployBy`, `plan`, `builds`, and `steps` |
| `flai/internal/kluster/deploy_test.go` | co-change (30%) | `deploySetup`, `componentSetup`, and the test that reproduces I-0447 |
| `flai/cmd/kluster_test.go` | layout | `TestKlusterDeploy`: the command end to end with a branch that adds a component |
| `docs/users/flai.md` | co-change (34%) | § Run a project's kluster names the block's builds with no source |
| `docs/operators/settings.md` | co-change (16%) | The `kluster.build` and `kluster.components[]` rows |
| `design/issues/I-0447-…md`, `design/issues/summary.md` | goal | Closing I-0447 writes both |

Left out:

- `flai/cmd/kluster.go`, `flai/internal/hostapi/kluster.go`, `flai/internal/serve/kluster.go` (co-change 5–14%): every entry point goes through `DeployBy`, which reads the branch's block itself from the target's commit and worktree, so no caller changes.
- `design/system/flai-cli.md`, `docs/users/flai-reference.md` (co-change): no command, flag, or help text changes.
- `design/system/project-manifest.md` (co-change 9%): it does not describe `kluster.components`.
- `design/adrs/`: no ADR is planned. The decision is recorded in `design/system/kluster.md`, as S-0891 records its fix. The story's agent adds an ADR if the operator's answer on T-3770's thread asks for one.

The touches name no folders.

Forecast: `flai forecast` gave 27m, from 122 s per unit of size over 97 large remediation stories on claude-opus-5-5, times size 13. I raised it to 60m. The story has five tasks in four layers across two Go packages, and a change under `flai/` makes the close-out run the integration and smoke tiers, about 10m. S-0891, a kluster remediation of the same shape, was planned at 60m. I moved the delivery 33m later than flai's.

Cost of delay: `flai cod` gives 75 USD a week, from 30m lost per 168h cycle at 150 USD an hour. The value stands as flai worked it out from the inputs, which are the operator's.

`after`: none. S-0891, in progress, touches `deploy.go` and `deploy_test.go` too, but this story reads none of its output. The trial merge judges the overlap.

### Follow-up

The operator decided on TH-1382 (D-0717) that a story's deploy and teardown run with its branch's `kluster:` block, whole. `kluster.agent_namespaces` and the checks (`checks`, `checks_timeout_minutes`) stay main's in this story. [I-0451](../../../design/issues/I-0451-a-story-s-checks-run-against-its-namespace-uses-main-s-checks-list-and-checks.md) records the checks, for the operator to make a story of at acceptance.

### Accepted by the orchestrator

- Verified: 15967ad5589f6f9e89379c18ae14005f2aa2b649
- At: 2026-12-08T10:42:17Z

Verdict: both criteria met at 15967ad5589f6f9e89379c18ae14005f2aa2b649; the close-out passed every step there and no convention break was found.
- 1: flai/internal/kluster/deploy.go, flai/internal/kluster/deploy_test.go, flai/internal/manifest/manifest_kluster.go, flai/internal/manifest/manifest_test.go, flai/cmd/kluster_test.go, flai/internal/hostapi/kluster.go, design/system/kluster.md, docs/users/flai.md, docs/operators/settings.md
- 2: design/issues/I-0447-flai-kluster-deploy-builds-and-loads-the-main-checkout-s-kluster-components-not.md, design/issues/summary.md, design/issues/I-0451-a-story-s-checks-run-against-its-namespace-uses-main-s-checks-list-and-checks.md
