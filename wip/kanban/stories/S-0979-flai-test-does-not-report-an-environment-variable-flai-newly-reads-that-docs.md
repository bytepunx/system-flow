---
id: S-0979
type: story
nature: improvement
title: flai test does not report an environment variable flai newly reads that docs/operators/settings.md does not name, so it first fails in the close-out
status: backlog
owner: alex
created: 2026-12-17T03:27:19Z
updated: 2026-12-17T03:27:19Z
transitions: []
tags: []
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
draft: true
cost_of_delay:
  inputs:
    time_lost_per_cycle: 15m
    by: flai
    at: 2026-12-17T03:27:19Z
---
# S-0979 flai test does not report an environment variable flai newly reads that docs/operators/settings.md does not name, so it first fails in the close-out

## Goal

This story remediates [I-0498](../../../design/issues/I-0498-flai-test-does-not-report-an-environment-variable-flai-newly-reads-that-docs.md), "flai test does not report an environment variable flai newly reads that docs/operators/settings.md does not name, so it first fails in the close-out". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0498 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0498 is closed with `flai issue close I-0498 --reason` saying what fixed it

## Tasks

## Notes

Cost of delay inputs set by flai from I-0498. time_lost_per_cycle 15m: 15m per occurrence × 1 occurrence ÷ 1 cycle of 168h (first reported 2026-12-16T22:27:31Z, 0.2 days before this story; under one cycle counts as one).
