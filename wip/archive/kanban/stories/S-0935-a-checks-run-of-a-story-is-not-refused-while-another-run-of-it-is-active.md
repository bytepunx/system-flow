---
id: S-0935
type: story
nature: remediation
title: A checks run of a story is not refused while another run of it is active between checks, because RunAs looks only at the run's PID, which is 0 then
status: done
owner: alex
created: 2026-12-11T04:44:26Z
updated: 2026-12-12T22:15:03Z
transitions:
  - to: ready
    at: 2026-12-12T19:09:51Z
    by: alex
  - to: in-progress
    at: 2026-12-12T21:47:27Z
    by: agent-S-0935
  - to: review
    at: 2026-12-12T22:13:20Z
    by: agent-S-0935
  - to: done
    at: 2026-12-12T22:15:03Z
    by: orchestrator
tags: []
touches: [design/system/flai-cli.md, flai/internal/serve/checks.go, flai/internal/serve/checks_test.go, design/issues/I-0458-a-checks-run-of-a-story-is-not-refused-while-another-run-of-it-is-active.md, design/issues/summary.md]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 1566
  priced_by: harness
  turns:
    - day: 2026-12-12
      ceremony: 1
      work: 48
  models:
    - model: claude-opus-5-5
      input: 106
      output: 12954
      cache_read: 9309655
      cache_write: 221927
      cost: 3.8969
  strategic:
    - kind: planner
      seconds: 3
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 4
          output: 19
          cache_read: 14332
          cache_write: 14917
          cost: 0.0081
    - kind: orchestrator
      seconds: 156
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 37
          output: 344
          cache_read: 1151635
          cache_write: 210809
          cost: 0.478
        - model: claude-sonnet-5-5
          input: 12
          output: 110
          cache_read: 145243
          cache_write: 34773
          cost: 0.152
cost_of_delay:
  inputs:
    time_lost_per_cycle: 10m
    by: flai
    at: 2026-12-11T04:44:26Z
finalized:
  by: alex
  at: 2026-12-11T04:47:01Z
---
# S-0935 A checks run of a story is not refused while another run of it is active between checks, because RunAs looks only at the run's PID, which is 0 then

## Goal

This story remediates [I-0458](../../../design/issues/I-0458-a-checks-run-of-a-story-is-not-refused-while-another-run-of-it-is-active.md), "A checks run of a story is not refused while another run of it is active between checks, because RunAs looks only at the run's PID, which is 0 then". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [x] The cause I-0458 describes no longer occurs, with a test that reproduces it where one fits
- [x] I-0458 is closed with `flai issue close I-0458 --reason` saying what fixed it

## Tasks
- T-4059 Refuse a second checks run of a story while the first is live by its owner, not only by its check's PID

## Notes

Cost of delay inputs set by flai from I-0458. time_lost_per_cycle 10m: 10m per occurrence × 1 occurrence ÷ 1 cycle of 168h (first reported 2026-12-09T19:18:34Z, 1.4 days before this story; under one cycle counts as one).

### Accepted by the orchestrator

- Verified: 2b9c1aad4d56cc7688200caf904785eb36aa1aa6
- At: 2026-12-12T22:15:03Z

Verdict: pass, close-out passed every step at 2b9c1aad4d56cc7688200caf904785eb36aa1aa6; RunAs refuses on Live() (owner or PID alive), with a test reproducing the PID-0 case
- 1: flai/internal/serve/checks.go, flai/internal/serve/checks_test.go, design/system/flai-cli.md
- 2: design/issues/I-0458-a-checks-run-of-a-story-is-not-refused-while-another-run-of-it-is-active.md, design/issues/summary.md
