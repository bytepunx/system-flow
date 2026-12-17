---
id: S-0989
type: story
nature: improvement
title: flai test and flai verify show only the first failure a Go test reports, and do not say there were more, so a table test with several wrong rows is fixed one row per run
status: backlog
owner: alex
created: 2026-12-17T08:26:31Z
updated: 2026-12-17T08:26:31Z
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
    time_lost_per_cycle: 25m
    by: flai
    at: 2026-12-17T08:26:31Z
---
# S-0989 flai test and flai verify show only the first failure a Go test reports, and do not say there were more, so a table test with several wrong rows is fixed one row per run

## Goal

This story remediates [I-0497](../../../design/issues/I-0497-flai-test-and-flai-verify-show-only-the-first-failure-a-go-test-reports-and-do.md), "flai test and flai verify show only the first failure a Go test reports, and do not say there were more, so a table test with several wrong rows is fixed one row per run". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0497 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0497 is closed with `flai issue close I-0497 --reason` saying what fixed it

## Tasks

## Notes

Cost of delay inputs set by flai from I-0497. time_lost_per_cycle 25m: 25m per occurrence × 1 occurrence ÷ 1 cycle of 168h (first reported 2026-12-16T17:37:10Z, 0.6 days before this story; under one cycle counts as one).
