---
id: S-0899
type: story
nature: remediation
title: "A Go test that runs zsh -c reads the host's startup files, so a ~/.zshenv that prints terminal escapes fails TestKlusterEnvQuotesForTheShell"
status: done
owner: alex
created: 2026-12-09T00:06:09Z
updated: 2026-12-09T01:25:21Z
transitions:
  - to: ready
    at: 2026-12-09T00:38:57Z
    by: orchestrator
  - to: in-progress
    at: 2026-12-09T00:39:27Z
    by: agent-S-0899
  - to: review
    at: 2026-12-09T01:22:16Z
    by: agent-S-0899
  - to: done
    at: 2026-12-09T01:25:21Z
    by: orchestrator
tags: []
topics: [testing]
touches: [flai/cmd/kluster_test.go, design/issues/I-0439-a-go-test-that-runs-zsh-c-reads-the-host-s-startup-files-so-a-zshenv-that.md, design/issues/summary.md]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 2576
  priced_by: harness
  turns:
    - day: 2026-12-09
      work: 55
  models:
    - model: claude-opus-5-5
      input: 116
      output: 12173
      cache_read: 12446295
      cache_write: 239846
      cost: 4.652
  strategic:
    - kind: planner
      seconds: 98
      estimated: true
      models:
        - model: claude-haiku-5-5
          input: 126
          output: 474
          cache_read: 5416994
          cache_write: 263766
          cost: 0.3891
        - model: claude-opus-5-5
          input: 228
          output: 10824
          cache_read: 11320395
          cache_write: 519818
          cost: 3.7613
    - kind: orchestrator
      seconds: 161
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 41
          output: 404
          cache_read: 1547517
          cache_write: 228778
          cost: 0.5941
        - model: claude-sonnet-5-5
          input: 2
          output: 16
          cache_read: 7387
          cache_write: 5981
          cost: 0.0112
cost_of_delay:
  inputs:
    time_lost_per_cycle: 10m
    by: flai
    at: 2026-12-09T00:06:09Z
  value: 25
  by: planner-S-0899
  at: 2026-12-09T00:32:28Z
forecast:
  duration: 20m
  delivery: 2026-12-09T01:10:00Z
  basis: "flai forecast's 6m (median 160 s per size unit over 27 small remediation stories, size 2) raised to 20m: the change is one test, but the close-out runs the Go tiers flai/cmd selects, which took 11m to 22m in recent close-outs (S-0893, S-0889); delivery moved by the same 14m."
  by: planner-S-0899
  at: 2026-12-09T00:32:28Z
finalized:
  by: orchestrator
  at: 2026-12-09T00:38:27Z
---
# S-0899 A Go test that runs zsh -c reads the host's startup files, so a ~/.zshenv that prints terminal escapes fails TestKlusterEnvQuotesForTheShell

## Goal

This story remediates [I-0439](../../../design/issues/I-0439-a-go-test-that-runs-zsh-c-reads-the-host-s-startup-files-so-a-zshenv-that.md), "A Go test that runs zsh -c reads the host's startup files, so a ~/.zshenv that prints terminal escapes fails TestKlusterEnvQuotesForTheShell". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [x] The cause I-0439 describes no longer occurs, with a test that reproduces it where one fits
- [x] I-0439 is closed with `flai issue close I-0439 --reason` saying what fixed it

## Tasks
- T-3798 TestKlusterEnvQuotesForTheShell runs its zsh against a ~/.zshenv that prints terminal escapes, and passes
- T-3799 Close I-0439, naming the -f fix and the test that reproduces the cause

## Notes

Cost of delay inputs set by flai from I-0439. time_lost_per_cycle 10m: 10m per occurrence × 1 occurrence ÷ 1 cycle of 168h (first reported 2026-12-02T20:08:57Z, 6.2 days before this story; under one cycle counts as one).

### Planning

Proposed fix, from I-0439's one instance: the fix is on main already. T-3696 (S-0866, commit 9c9ce624a) runs the test's zsh with `-f`, reading none of the host's startup files. What is left is a test that reproduces the cause on any host: T-3798 runs the test's zsh with `ZDOTDIR` and `HOME` at a temporary folder whose `.zshenv` prints the escapes I-0439 names, so dropping `-f` fails everywhere. T-3799 then closes I-0439. A grep on 2026-12-09 found no other `exec.Command` of `zsh` or `bash` under `flai/`; the `sh -c` calls read no startup file when not interactive.

Touches, all files, no folder:

- `flai/cmd/kluster_test.go`: design, the test I-0439 names; `flai touches suggest S-0899 flai/cmd/kluster_test.go` lists `flai/cmd/kluster.go` and the kluster docs as co-changes, left out because the change is to the test alone.
- `design/issues/I-0439-…md` and `design/issues/summary.md`: layout, what `flai issue close` writes (criterion 2).

Figures:

- Forecast 20m, raised from flai forecast's 6m: the close-out runs the Go tiers `flai/cmd` selects, which took 11m to 22m in recent close-outs (S-0893, S-0889). Delivery moved by the same 14m, to 2026-12-09T01:10Z.
- Cost of delay 25 USD a week, as `flai cod S-0899` gives it from the inputs flai set (10m lost per 168h cycle at 150 USD an hour); it stands. The defect no longer occurs on main, so the figure overstates what waiting costs now.

Tasks: T-3798 (first layer) writes the test; T-3799 (second layer, after T-3798) closes I-0439, since its reason names that test. No `after` on another story.

### Accepted by the orchestrator

- Verified: b52ded8f810b5d1a33b8c38c544ff27321c33716
- At: 2026-12-09T01:25:21Z

Verdict: pass
- 1: flai/cmd/kluster_test.go
- 2: design/issues/I-0439-a-go-test-that-runs-zsh-c-reads-the-host-s-startup-files-so-a-zshenv-that.md, design/issues/summary.md
