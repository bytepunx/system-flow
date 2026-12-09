---
id: S-0903
type: story
nature: improvement
title: "flai file show follows a symlink under design or docs out of the repository: docedit/file.go confines by string prefix and os.Stat, unlike hostapi/docs.go's EvalSymlinks"
status: done
owner: alex
created: 2026-12-09T00:06:13Z
updated: 2026-12-09T09:39:42Z
transitions:
  - to: ready
    at: 2026-12-09T05:09:05Z
    by: orchestrator
  - to: in-progress
    at: 2026-12-09T05:10:13Z
    by: agent-S-0903
  - to: review
    at: 2026-12-09T05:50:25Z
    by: agent-S-0903
  - to: done
    at: 2026-12-09T09:39:42Z
    by: orchestrator
tags: [flai, security]
topics: [security]
touches: [flai/internal/docedit/confine.go, flai/internal/docedit/confine_test.go, flai/internal/docedit/file.go, flai/internal/docedit/file_test.go, flai/internal/docedit/docedit.go, flai/internal/docedit/docedit_test.go, flai/cmd/file.go, flai/cmd/doc.go, docs/users/flai-reference.md, design/system/flai-cli.md, design/issues/I-0392-flai-file-show-follows-a-symlink-under-design-or-docs-out-of-the-repository.md, design/issues/summary.md, docs/users/flai.md]
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: log
  seconds: 2424
  priced_by: harness
  turns:
    - day: 2026-12-09
      ceremony: 2
      work: 77
  models:
    - model: claude-opus-5-5
      input: 168
      output: 29024
      cache_read: 21626771
      cache_write: 313600
      cost: 7.4153
  strategic:
    - kind: planner
      seconds: 18
      estimated: true
      models:
        - model: claude-haiku-5-5
          input: 42
          output: 180
          cache_read: 3082976
          cache_write: 87105
          cost: 0.2168
        - model: claude-opus-5-5
          input: 118
          output: 6430
          cache_read: 7678509
          cache_write: 70438
          cost: 2.3769
    - kind: orchestrator
      seconds: 97
      estimated: true
      models:
        - model: claude-opus-5-5
          input: 28
          output: 246
          cache_read: 1398932
          cache_write: 145619
          cost: 0.5197
        - model: claude-sonnet-5-5
          input: 12
          output: 893
          cache_read: 96824
          cache_write: 62937
          cost: 0.1344
    - kind: analyzer
      seconds: 99
      estimated: true
      models:
        - model: claude-fable-5-1
          input: 47
          output: 6584
          cache_read: 349359
          cache_write: 34305
          cost: 1.1031
        - model: claude-haiku-5-5
          input: 35
          output: 14842
          cache_read: 2398930
          cache_write: 47318
          cost: 0.1557
cost_of_delay:
  inputs:
    time_lost_per_cycle: 2m
    by: flai
    at: 2026-12-09T00:06:13Z
  value: 5
  by: planner-S-0903
  at: 2026-12-09T05:05:36Z
forecast:
  duration: 45m
  delivery: 2026-12-09T06:05:00Z
  basis: "flai forecast's 27m (112 s per unit of size over 211 done large improvement stories on claude-opus-5-5, times size 14) raised to 45m: the fix reaches two locate paths and the create path through a linked folder, each needing symlink tests, and the reference must be regenerated"
  by: planner-S-0903
  at: 2026-12-09T05:05:36Z
finalized:
  by: orchestrator
  at: 2026-12-09T05:08:40Z
---
# S-0903 flai file show follows a symlink under design or docs out of the repository: docedit/file.go confines by string prefix and os.Stat, unlike hostapi/docs.go's EvalSymlinks

## Goal

This story remediates [I-0392](../../../design/issues/I-0392-flai-file-show-follows-a-symlink-under-design-or-docs-out-of-the-repository.md), "flai file show follows a symlink under design or docs out of the repository: docedit/file.go confines by string prefix and os.Stat, unlike hostapi/docs.go's EvalSymlinks", which the analysis in [2026-11-16-all.md](../../../design/analysis/2026-11-16-all.md) found. The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [x] The cause I-0392 describes no longer occurs, with a test that reproduces it where one fits
- [x] I-0392 is closed with `flai issue close I-0392 --reason` saying what fixed it

## Tasks
- T-3831 Confine flai file show and save to the real checkout: refuse a path whose links lead out of it
- T-3833 Confine flai doc show and save the same way: resolveIn refuses a markdown path whose links lead out of the checkout
- T-3835 Document that flai file and flai doc refuse a link leading out of the checkout, and close I-0392

## Notes

The analyzer found I-0392: the analysis the goal links gives its evidence.

Cost of delay inputs set by flai from I-0392. time_lost_per_cycle 2m: 5m per occurrence × 1 occurrence ÷ 3.2 cycles of 168h (first reported 2026-11-16T06:16:39Z, 22.7 days before this story).

Strategic usage carried over from I-0392: analyzer 1m39s, 1.2588 USD.

### Planning

Proposed fix, which the goal asks for: one helper in `flai/internal/docedit/confine.go` resolves a path's real location with `filepath.EvalSymlinks`, or for a file not there yet its deepest existing folder. It refuses a real location outside the real root of the checkout or worktree the file was found in. This follows `hostapi/docs.go` and ADR-0300's log read. `locateFile`, `writeStylesheet` (T-3831), and `resolveIn` (T-3833) call it. A link that stays inside the checkout is still reached.

Touches, all files, no folder:

- Code: `flai/internal/docedit/file.go`, `file_test.go`, `docedit.go`, and `docedit_test.go`. I-0392's Impact names `file.go`. `docedit.go` holds the same cause in `resolveIn` and is the top co-change of `file.go` in `flai touches suggest S-0903 flai/internal/docedit/file.go flai/internal/docedit/docedit.go`.
- Layout: `flai/internal/docedit/confine.go` and `confine_test.go`, new files that hold the shared helper.
- Design: `design/system/flai-cli.md`, whose rows for `flai doc` and `flai file` describe what they reach.
- Co-change: `flai/cmd/file.go`, `flai/cmd/doc.go`, and `docs/users/flai-reference.md`. The reference is generated from the commands' help.
- Criterion 2: `design/issues/I-0392-flai-file-show-follows-a-symlink-under-design-or-docs-out-of-the-repository.md` and `design/issues/summary.md`, which `flai issue close` writes.

Not touched: `flai/internal/hostapi/writes_streams.go` and `writes_spec.go`. They pre-check the path with `FileReach` by string only, and then run `flai file`, which now confines.

Forecast: `flai forecast S-0903` gave 27m. I raised it to 45m because the fix reaches two locate paths and the create path through a linked folder, each with symlink tests, and the reference must be regenerated.

Cost of delay: `flai cod S-0903` gives 5.00 USD a week from the 2m time-lost input. I kept that value. The inputs price no risk of a host file being read or overwritten through a link. That is the operator's to add as `penalty_per_week` if they want this story pulled sooner.

No `after`: the story reads no other story's output.

### Accepted by the orchestrator

- Verified: e07894f165f6dfde4ca3d60f3b3e646075209ceb
- At: 2026-12-09T09:39:42Z

Verdict: pass at e07894f165f6dfde4ca3d60f3b3e646075209ceb
- 1: flai/internal/docedit/confine.go, flai/internal/docedit/confine_test.go, flai/internal/docedit/file.go, flai/internal/docedit/file_test.go, flai/internal/docedit/docedit.go, flai/internal/docedit/docedit_test.go
- 2: design/issues/I-0392-flai-file-show-follows-a-symlink-under-design-or-docs-out-of-the-repository.md, design/issues/summary.md
