---
id: S-1154
type: story
nature: remediation
title: "flai upgrade approve does not record a file's open blocks as erased, as ADR-0398 §5 says it does"
status: backlog
owner: alex
created: 2027-01-02T08:59:12Z
updated: 2027-01-02T08:59:12Z
transitions: []
tags: []
agent:
  harness: claude-code
  model: claude-opus-5-6
  config:
    effort: high
  roles:
    explore:
      model: claude-haiku-5-5
usage:
  source: sum
  seconds: 0
  models: []
  strategic:
    - kind: analyzer
      seconds: 63
      estimated: true
      models:
        - model: claude-fable-5-2
          input: 9
          output: 5800
          cache_read: 662491
          cache_write: 27739
          cost: 0.8084
        - model: claude-haiku-5-5
          input: 26
          output: 8302
          cache_read: 1183320
          cache_write: 34193
          cost: 0.0658
draft: true
cost_of_delay:
  inputs:
    time_lost_per_cycle: 5m
    by: flai
    at: 2027-01-02T08:59:12Z
---
# S-1154 flai upgrade approve does not record a file's open blocks as erased, as ADR-0398 §5 says it does

## Goal

This story remediates [I-0506](../../../design/issues/I-0506-flai-upgrade-approve-does-not-record-a-file-s-open-blocks-as-erased-as-adr-0398.md), "flai upgrade approve does not record a file's open blocks as erased, as ADR-0398 §5 says it does", which the analysis in [2026-12-21-all.md](../../../design/analysis/2026-12-21-all.md) found. The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0506 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0506 is closed with `flai issue close I-0506 --reason` saying what fixed it

## Tasks

## Notes

The analyzer found I-0506: the analysis the goal links gives its evidence.

Cost of delay inputs set by flai from I-0506. time_lost_per_cycle 5m: 5m per occurrence × 2 occurrences ÷ 1.9 cycles of 168h (first reported 2026-12-20T04:52:08Z, 13.2 days before this story).

Strategic usage carried over from I-0506: analyzer 1m3s, 0.8742 USD.
