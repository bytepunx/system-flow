---
id: S-0995
type: story
nature: remediation
title: A named harness of type container is not seen as container by the checks, the verify job, or the image list, which compare the harness name to container
status: backlog
owner: alex
created: 2026-12-17T08:26:38Z
updated: 2026-12-17T08:27:00Z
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
      seconds: 98
      estimated: true
      models:
        - model: claude-fable-5-2
          input: 7
          output: 5231
          cache_read: 623054
          cache_write: 28285
          cost: 0.7865
        - model: claude-haiku-5-5
          input: 34
          output: 12547
          cache_read: 2158055
          cache_write: 43062
          cost: 0.1387
finalized:
  by: alex
  at: 2026-12-17T08:27:00Z
---
# S-0995 A named harness of type container is not seen as container by the checks, the verify job, or the image list, which compare the harness name to container

## Goal

This story remediates [I-0470](../../../design/issues/I-0470-a-named-harness-of-type-container-is-not-seen-as-container-by-the-checks-the.md), "A named harness of type container is not seen as container by the checks, the verify job, or the image list, which compare the harness name to container", which the analysis in [2026-12-14-all.md](../../../design/analysis/2026-12-14-all.md) found. The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0470 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0470 is closed with `flai issue close I-0470 --reason` saying what fixed it

## Tasks

## Notes

The analyzer found I-0470: the analysis the goal links gives its evidence.

Strategic usage carried over from I-0470: analyzer 1m38s, 0.9252 USD.
