---
id: S-0903
type: story
nature: improvement
title: "flai file show follows a symlink under design or docs out of the repository: docedit/file.go confines by string prefix and os.Stat, unlike hostapi/docs.go's EvalSymlinks"
status: backlog
owner: alex
created: 2026-12-09T00:06:13Z
updated: 2026-12-09T00:06:13Z
transitions: []
tags: []
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: sum
  seconds: 0
  models: []
  strategic:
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
draft: true
cost_of_delay:
  inputs:
    time_lost_per_cycle: 2m
    by: flai
    at: 2026-12-09T00:06:13Z
---
# S-0903 flai file show follows a symlink under design or docs out of the repository: docedit/file.go confines by string prefix and os.Stat, unlike hostapi/docs.go's EvalSymlinks

## Goal

This story remediates [I-0392](../../../design/issues/I-0392-flai-file-show-follows-a-symlink-under-design-or-docs-out-of-the-repository.md), "flai file show follows a symlink under design or docs out of the repository: docedit/file.go confines by string prefix and os.Stat, unlike hostapi/docs.go's EvalSymlinks", which the analysis in [2026-11-16-all.md](../../../design/analysis/2026-11-16-all.md) found. The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0392 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0392 is closed with `flai issue close I-0392 --reason` saying what fixed it

## Tasks

## Notes

The analyzer found I-0392: the analysis the goal links gives its evidence.

Cost of delay inputs set by flai from I-0392. time_lost_per_cycle 2m: 5m per occurrence × 1 occurrence ÷ 3.2 cycles of 168h (first reported 2026-11-16T06:16:39Z, 22.7 days before this story).

Strategic usage carried over from I-0392: analyzer 1m39s, 1.2588 USD.
