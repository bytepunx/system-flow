---
id: S-0893
type: story
nature: improvement
title: flai serve confirms after confirm_after a recommendation whose action only the operator can take, and starts the story's agent again with nothing changed
status: backlog
owner: alex
created: 2026-12-08T08:46:52Z
updated: 2026-12-08T08:46:52Z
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
      seconds: 232
      estimated: true
      models:
        - model: claude-fable-5-2
          input: 30
          output: 19347
          cache_read: 2905733
          cache_write: 104787
          cost: 3.0319
        - model: claude-haiku-5-5
          input: 69
          output: 29545
          cache_read: 3853476
          cache_write: 112758
          cost: 0.2382
draft: true
cost_of_delay:
  inputs:
    time_lost_per_cycle: 48h
    by: flai
    at: 2026-12-08T08:46:52Z
---
# S-0893 flai serve confirms after confirm_after a recommendation whose action only the operator can take, and starts the story's agent again with nothing changed

## Goal

This story remediates [I-0441](../../../design/issues/I-0441-flai-serve-confirms-after-confirm-after-a-recommendation-whose-action-only-the.md), "flai serve confirms after confirm_after a recommendation whose action only the operator can take, and starts the story's agent again with nothing changed", which the analyses in [2026-12-02-all.md](../../../design/analysis/2026-12-02-all.md) and [2026-12-07-all.md](../../../design/analysis/2026-12-07-all.md) found. The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0441 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0441 is closed with `flai issue close I-0441 --reason` saying what fixed it

## Tasks

## Notes

The analyzer found I-0441: the analyses the goal links give its evidence.

Cost of delay inputs set by flai from I-0441. time_lost_per_cycle 48h carried over from I-0441's Impact section. Its Impact time_lost_per_cycle was taken rather than the 96h derived from its cost and count.

Strategic usage carried over from I-0441: analyzer 3m52s, 3.2701 USD.
