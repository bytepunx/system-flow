---
id: S-1110
type: story
nature: remediation
title: TestChecksRunJobWaitsForAFailingRun panics when serveKluster's goroutine reports after its test ended
status: backlog
owner: alex
created: 2026-12-30T15:05:18Z
updated: 2026-12-30T15:05:18Z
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
draft: true
cost_of_delay:
  inputs:
    time_lost_per_cycle: 20m
    by: flai
    at: 2026-12-30T15:05:18Z
---
# S-1110 TestChecksRunJobWaitsForAFailingRun panics when serveKluster's goroutine reports after its test ended

## Goal

This story remediates [I-0541](../../../design/issues/I-0541-testchecksrunjobwaitsforafailingrun-panics-when-servekluster-s-goroutine.md), "TestChecksRunJobWaitsForAFailingRun panics when serveKluster's goroutine reports after its test ended". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0541 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0541 is closed with `flai issue close I-0541 --reason` saying what fixed it

## Tasks

## Notes

Cost of delay inputs set by flai from I-0541. time_lost_per_cycle 20m: 20m per occurrence × 1 occurrence ÷ 1 cycle of 168h (first reported 2026-12-24T22:51:34Z, 5.7 days before this story; under one cycle counts as one).
