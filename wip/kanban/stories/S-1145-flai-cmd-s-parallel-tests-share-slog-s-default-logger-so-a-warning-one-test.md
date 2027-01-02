---
id: S-1145
type: story
nature: remediation
title: flai/cmd's parallel tests share slog's default logger, so a warning one test logs is written to another test's buffer and the race tier fails now and then
status: backlog
owner: alex
created: 2027-01-02T08:59:03Z
updated: 2027-01-02T08:59:03Z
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
    at: 2027-01-02T08:59:03Z
---
# S-1145 flai/cmd's parallel tests share slog's default logger, so a warning one test logs is written to another test's buffer and the race tier fails now and then

## Goal

This story remediates [I-0634](../../../design/issues/I-0634-flai-cmd-s-parallel-tests-share-slog-s-default-logger-so-a-warning-one-test.md), "flai/cmd's parallel tests share slog's default logger, so a warning one test logs is written to another test's buffer and the race tier fails now and then". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0634 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0634 is closed with `flai issue close I-0634 --reason` saying what fixed it

## Tasks

## Notes

Cost of delay inputs set by flai from I-0634. time_lost_per_cycle 20m: 20m per occurrence × 1 occurrence ÷ 1 cycle of 168h (first reported 2027-01-01T14:50:55Z, 0.8 days before this story; under one cycle counts as one).
