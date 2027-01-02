---
id: S-1190
type: story
nature: remediation
title: TestInstalledFlaiOutputThatIsNotAResultIsAnError fails with text file busy when a parallel test forks while its fake flai is written
status: backlog
owner: alex
created: 2027-01-02T08:59:54Z
updated: 2027-01-02T08:59:54Z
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
    time_lost_per_cycle: 5m
    by: flai
    at: 2027-01-02T08:59:54Z
---
# S-1190 TestInstalledFlaiOutputThatIsNotAResultIsAnError fails with text file busy when a parallel test forks while its fake flai is written

## Goal

This story remediates [I-0618](../../../design/issues/I-0618-testinstalledflaioutputthatisnotaresultisanerror-fails-with-text-file-busy-when.md), "TestInstalledFlaiOutputThatIsNotAResultIsAnError fails with text file busy when a parallel test forks while its fake flai is written". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0618 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0618 is closed with `flai issue close I-0618 --reason` saying what fixed it

## Tasks

## Notes

Cost of delay inputs set by flai from I-0618. time_lost_per_cycle 5m: 5m per occurrence × 1 occurrence ÷ 1 cycle of 168h (first reported 2026-12-31T07:12:32Z, 2.1 days before this story; under one cycle counts as one).
