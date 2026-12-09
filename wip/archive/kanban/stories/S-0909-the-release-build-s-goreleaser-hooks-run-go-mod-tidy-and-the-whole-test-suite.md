---
id: S-0909
type: story
nature: improvement
title: The release build's goreleaser hooks run go mod tidy and the whole test suite with the cosign key and its password in the environment
status: done
owner: alex
created: 2026-12-09T00:06:18Z
updated: 2026-12-09T21:13:25Z
transitions:
  - to: ready
    at: 2026-12-09T05:12:12Z
    by: alex
  - to: backlog
    at: 2026-12-09T05:12:20Z
    by: alex
  - to: ready
    at: 2026-12-09T17:16:15Z
    by: orchestrator
  - to: in-progress
    at: 2026-12-09T20:55:11Z
    by: agent-S-0909
  - to: review
    at: 2026-12-09T21:12:19Z
    by: agent-S-0909
  - to: done
    at: 2026-12-09T21:13:25Z
    by: orchestrator
tags: [flai, ci, release]
topics: [release, security, ci]
touches: [flai/.goreleaser.yaml, ".github/workflows/release-flai.yml", ".github/workflows/flai.yml", scripts/flai-snapshot.sh, scripts/ci-pins.sh, scripts/smoke.sh, design/tech/ci.md, design/system/release-signing.md, design/issues/I-0418-the-release-build-s-goreleaser-hooks-run-go-mod-tidy-and-the-whole-test-suite.md, design/issues/summary.md, scripts/ci-pins-release-key-test.sh, scripts/README.md]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 246
  estimated: true
  priced_by: estimate
  turns:
    - day: 2026-12-09
      ceremony: 2
      work: 40
  models:
    - model: claude-opus-5-5
      input: 90
      output: 694
      cache_read: 9639815
      cache_write: 298306
      cost: 3.9223
  strategic:
    - kind: planner
      seconds: 29
      estimated: true
      models:
        - model: claude-haiku-5-5
          input: 10
          output: 30
          cache_read: 1090944
          cache_write: 18758
          cost: 0.0759
        - model: claude-opus-5-5
          input: 130
          output: 4952
          cache_read: 9303600
          cache_write: 101709
          cost: 2.7698
    - kind: orchestrator
      seconds: 49
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 17
          output: 150
          cache_read: 771771
          cache_write: 95776
          cost: 0.2923
        - model: claude-sonnet-5-5
          input: 6
          output: 48
          cache_read: 50097
          cache_write: 22661
          cost: 0.0608
    - kind: analyzer
      seconds: 85
      estimated: true
      models:
        - model: claude-fable-5-1
          input: 55
          output: 5532
          cache_read: 391176
          cache_write: 29513
          cost: 0.9652
        - model: claude-opus-5-5
          input: 29
          output: 4664
          cache_read: 1264948
          cache_write: 28114
          cost: 0.487
cost_of_delay:
  inputs:
    time_lost_per_cycle: 3m
    by: flai
    at: 2026-12-09T00:06:18Z
  value: 7.5
  by: planner-S-0909
  at: 2026-12-09T05:07:29Z
forecast:
  duration: 1h30m
  delivery: 2026-12-09T23:48:00Z
  basis: "Its own forecast of 1h30m; 1st in the pull order with an in-progress limit of 2, behind S-0905 and S-0922."
  by: flai
  at: 2026-12-09T20:40:52Z
finalized:
  by: alex
  at: 2026-12-09T05:11:56Z
---
# S-0909 The release build's goreleaser hooks run go mod tidy and the whole test suite with the cosign key and its password in the environment

## Goal

This story remediates [I-0418](../../../design/issues/I-0418-the-release-build-s-goreleaser-hooks-run-go-mod-tidy-and-the-whole-test-suite.md), "The release build's goreleaser hooks run go mod tidy and the whole test suite with the cosign key and its password in the environment", which the analysis in [2026-11-27-all.md](../../../design/analysis/2026-11-27-all.md) found. The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [x] The cause I-0418 describes no longer occurs, with a test that reproduces it where one fits
- [x] I-0418 is closed with `flai issue close I-0418 --reason` saying what fixed it

## Tasks
- T-3843 The release workflow checks the tagged tree in a job without the release key, and GoReleaser runs no before hooks
- T-3845 scripts/ci-pins.sh fails a GoReleaser before hook and a release-environment job that runs the tree's tests or tooling
- T-3848 release-signing.md says the release key's jobs run no test or tidy, and a job without the key checks the tagged tree
- T-3859 Close I-0418 with what fixed it

## Notes

The analyzer found I-0418: the analysis the goal links gives its evidence.

Cost of delay inputs set by flai from I-0418. time_lost_per_cycle 3m: 5m per occurrence × 1 occurrence ÷ 1.6 cycles of 168h (first reported 2026-11-27T22:47:08Z, 11.1 days before this story).

Strategic usage carried over from I-0418: analyzer 1m25s, 1.4522 USD.

### Planning

The proposed remedy, for the story's agent to confirm in its `## Decisions`:

- `flai/.goreleaser.yaml` loses its `before` hooks.
- `release-flai.yml` gains a `verify` job outside the environment `release` that runs `go mod tidy -diff` and the Go tests, and the `goreleaser` job needs it.
- `flai.yml`'s `lint` job checks tidiness before a tag is made.
- `scripts/ci-pins.sh` fails a `before` hook, or a release-environment job that runs the tree's tests or tooling. `scripts/ci-pins-test.sh` reproduces I-0418 against it.

This follows `release-flaiover.yml`, whose image build already runs outside the environment. GoReleaser's own `go build` and cosign still run with the key, as `signs` needs it; `go build` with `CGO_ENABLED=0` runs no dependency's code.

Touches, each a file:

| Touch | Source | Why |
|-------|--------|-----|
| `flai/.goreleaser.yaml` | design | the hooks I-0418 names |
| `.github/workflows/release-flai.yml` | design | the job that holds the key, and the new `verify` job |
| `.github/workflows/flai.yml` | co-change | 3 of 16 commits with the seed paths; the tidy check before a tag |
| `scripts/flai-snapshot.sh` | co-change | 3 of 16 commits; its `--skip=before` and comment name the hooks |
| `scripts/ci-pins.sh` | layout | the CI check every CI run and the smoke tier run |
| `scripts/ci-pins-test.sh` | layout | new: the test that reproduces I-0418 |
| `scripts/smoke.sh` | layout | runs the new test beside `ci-pins.sh` |
| `design/tech/ci.md` | design | the workflow rows and the `ci-pins.sh` rules |
| `design/system/release-signing.md` | design | the release build and the key's confinement |
| `design/issues/I-0418-the-release-build-s-goreleaser-hooks-run-go-mod-tidy-and-the-whole-test-suite.md` | design | the second criterion's close |
| `design/issues/summary.md` | design | regenerated by the close |

`flai touches suggest` listed nothing while the story declared no touches. Seeded with the first three paths, it listed `flai.yml`, `system-flow-check.yml`, and `flai-snapshot.sh`. `system-flow-check.yml` is left out: it runs `ci-pins.sh` already and needs no change. No folder touch. No `after`: the story reads no other story's output.

Figures:

- Forecast 1h30m, raised from flai's 25m. The story touches `flai/`, so its close-out runs the integration and smoke tiers, which took 14m and 31m for S-0897 and S-0900 today. The awk rule and its fixture test add work. Delivery is flai's 07:17Z moved by the same 65m.
- Cost of delay 7.50 USD a week, as `flai cod` gives it from flai's input of 3m lost per cycle. It stands: the inputs measure the analyzer's five minutes, not the exposure of the release key, which only the operator can price.

### Accepted by the orchestrator

- Verified: 12955dd9205f656dbb569b115e92a1a271809c7f
- At: 2026-12-09T21:13:25Z

Verdict: pass. Both criteria are met at 12955dd; the close-out passed every step there.
- 1: flai/.goreleaser.yaml, .github/workflows/release-flai.yml, .github/workflows/flai.yml, scripts/ci-pins.sh, scripts/ci-pins-release-key-test.sh, scripts/smoke.sh, scripts/flai-snapshot.sh, design/system/release-signing.md, design/tech/ci.md, scripts/README.md
- 2: design/issues/I-0418-the-release-build-s-goreleaser-hooks-run-go-mod-tidy-and-the-whole-test-suite.md, design/issues/summary.md
