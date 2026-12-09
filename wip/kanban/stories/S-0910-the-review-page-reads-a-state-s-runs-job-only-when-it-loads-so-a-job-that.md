---
id: S-0910
type: story
nature: improvement
title: The review page reads a state's runs job only when it loads, so a job that starts while the page is open shows only after a reload
status: backlog
owner: alex
created: 2026-12-09T00:06:19Z
updated: 2026-12-09T00:06:19Z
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
    time_lost_per_cycle: 3m
    by: flai
    at: 2026-12-09T00:06:19Z
---
# S-0910 The review page reads a state's runs job only when it loads, so a job that starts while the page is open shows only after a reload

## Goal

This story remediates [I-0421](../../../design/issues/I-0421-the-review-page-reads-a-state-s-runs-job-only-when-it-loads-so-a-job-that.md), "The review page reads a state's runs job only when it loads, so a job that starts while the page is open shows only after a reload". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0421 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0421 is closed with `flai issue close I-0421 --reason` saying what fixed it

## Tasks

## Notes

Cost of delay inputs set by flai from I-0421. time_lost_per_cycle 3m: 5m per occurrence × 1 occurrence ÷ 1.6 cycles of 168h (first reported 2026-11-28T01:47:30Z, 10.9 days before this story).
