---
id: S-0924
type: story
nature: remediation
title: flai builds with Go 1.26.0, whose standard library has 29 vulnerabilities flai's code reaches, all fixed in go1.26.12
status: done
owner: alex
created: 2026-12-10T02:33:12Z
updated: 2026-12-10T20:28:23Z
transitions:
  - to: ready
    at: 2026-12-10T04:05:33Z
    by: orchestrator
  - to: in-progress
    at: 2026-12-10T04:05:38Z
    by: agent-S-0924
  - to: review
    at: 2026-12-10T04:28:09Z
    by: agent-S-0924
  - to: done
    at: 2026-12-10T20:28:23Z
    by: alex
tags: [cli, security]
topics: [go]
touches: [flai/go.mod, flai/images/system-flow/Dockerfile, flai/images/bedrock/Dockerfile, system-flow.yaml, scripts/ci-pins.sh, scripts/ci-pins-test.sh, design/tech/go.md, design/tech/docker.md, design/tech/ci.md, design/issues/I-0460-flai-builds-with-go-1-26-0-whose-standard-library-has-29-vulnerabilities-flai-s.md, design/issues/summary.md]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 1359
  priced_by: harness
  turns:
    - day: 2026-12-10
      ceremony: 3
      work: 35
  models:
    - model: claude-opus-5-5
      input: 138
      output: 35144
      cache_read: 10127859
      cache_write: 361472
      cost: 5.3756
  strategic:
    - kind: planner
      seconds: 107
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 25
          output: 8453
          cache_read: 2019120
          cache_write: 73882
          cost: 1.164
    - kind: orchestrator
      seconds: 74
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 31
          output: 295
          cache_read: 1243609
          cache_write: 150416
          cost: 0.4766
        - model: claude-sonnet-5-5
          input: 8
          output: 61
          cache_read: 110703
          cache_write: 20388
          cost: 0.1109
cost_of_delay:
  inputs:
    time_lost_per_cycle: 10m
    by: flai
    at: 2026-12-10T02:33:12Z
  value: 25
  by: planner-S-0924
  at: 2026-12-10T02:37:18Z
forecast:
  duration: 45m
  delivery: 2026-12-10T05:32:00Z
  basis: "Its own forecast of 45m; 2nd in the pull order with an in-progress limit of 2, behind S-0917, S-0926 and S-0241."
  by: flai
  at: 2026-12-10T03:40:14Z
finalized:
  by: orchestrator
  at: 2026-12-10T02:39:56Z
---
# S-0924 flai builds with Go 1.26.0, whose standard library has 29 vulnerabilities flai's code reaches, all fixed in go1.26.12

## Goal

This story remediates [I-0460](../../../design/issues/I-0460-flai-builds-with-go-1-26-0-whose-standard-library-has-29-vulnerabilities-flai-s.md), "flai builds with Go 1.26.0, whose standard library has 29 vulnerabilities flai's code reaches, all fixed in go1.26.12". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [x] The cause I-0460 describes no longer occurs, with a test that reproduces it where one fits
- [x] I-0460 is closed with `flai issue close I-0460 --reason` saying what fixed it

## Tasks
- T-3929 Build flai with go1.26.12 through flai/go.mod's toolchain line
- T-3931 Move the agent images' GO_VERSION to 1.26.12
- T-3934 Set system-flow.yaml's agent.image.args.GO_VERSION to 1.26.12
- T-3935 ci-pins.sh fails when the agent images' Go differs from the Go flai/go.mod builds with
- T-3936 Record go1.26.12 in the tech documents and close I-0460

## Notes

Cost of delay inputs set by flai from I-0460. time_lost_per_cycle 10m: 10m per occurrence × 1 occurrence ÷ 1 cycle of 168h (first reported 2026-12-09T20:47:43Z, 0.2 days before this story; under one cycle counts as one).

### Planning

Proposed fix, from I-0460's instance and TH-1430: CI and the release build with go1.26.12 through a `toolchain go1.26.12` line in `flai/go.mod`. The `go` line stays 1.26.0, so an agent image still on Go 1.26.0 with `GOTOOLCHAIN=local` keeps building the tree until it is rebuilt. The agent images and the manifest's `GO_VERSION` move to 1.26.12. A `scripts/ci-pins.sh` rule keeps the four in step; its test case is I-0460 as found.

Touches, each a file:

| Touch | Source | Why |
|-------|--------|-----|
| `flai/go.mod` | design | I-0460 names its go line; `setup-go` reads it in every workflow (T-3929) |
| `flai/images/system-flow/Dockerfile` | design | I-0460 names its `ARG GO_VERSION` (T-3931) |
| `flai/images/bedrock/Dockerfile` | layout | Its `ARG GO_VERSION=1.26.0` and golang digest build the `tree` target (T-3931) |
| `system-flow.yaml` | design | I-0460 names `agent.image.args.GO_VERSION`, which overrides the Dockerfile's default (T-3934) |
| `scripts/ci-pins.sh` | layout | Holds the pin rules; the new version rule goes there (T-3935) |
| `scripts/ci-pins-test.sh` | layout | Checks `ci-pins.sh`'s rules against a copy (T-3935) |
| `design/tech/go.md` | design | I-0460 names it (T-3936) |
| `design/tech/docker.md` | layout | Names Go 1.26.0 for both images (T-3936) |
| `design/tech/ci.md` | layout | Says the scan uses the Go `flai/go.mod` names (T-3936) |

`flai touches suggest` lists hub files (`design/system/flai-cli.md`, `docs/users/flai.md`, `docs/operators/index.md`) at 26% or less. None names the Go version, so none is kept. The examples that say `GO_VERSION=1.26.0` in `docs/users/flai.md`, `docs/users/flai-reference.md`, `flai/cmd/manifest.go`, and `design/system/project-manifest.md` show the command's form, not this repository's pin, and stay.

Forecast: flai gives 30m from 164 s per unit of size, over 79 remediation stories in the medium band, times size 11 (2 criteria, 9 touches). Adjusted to 45m. T-3929 must check what `actions/setup-go` reads. T-3931 must look up a golang tag and its index digest on the registry. The close-out runs the integration and smoke tiers, since the story touches `flai/`. The size count weighs none of that. Delivery moves 15m later with it.

Cost of delay: 25.00 USD a week, flai's figure from the operator's input of 10m lost per 168h cycle at 150 USD an hour, kept. The input counts the red scan's time. It does not count the 29 reachable vulnerabilities in every release binary until this lands. The plan's thread asks whether the operator wants a `penalty_per_week` for that.

No `after`: the story reads nothing another open story writes. S-0905 wrote the scan, and it is accepted.
