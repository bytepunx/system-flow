---
id: S-0932
type: story
nature: remediation
title: TestMCPOverHTTPListensOnEveryAddress fails now and then with a connection reset by peer on its second address
status: backlog
owner: alex
created: 2026-12-11T04:44:21Z
updated: 2026-12-11T04:46:38Z
transitions: []
tags: []
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
cost_of_delay:
  inputs:
    time_lost_per_cycle: 15m
    by: flai
    at: 2026-12-11T04:44:21Z
finalized:
  by: alex
  at: 2026-12-11T04:46:38Z
---
# S-0932 TestMCPOverHTTPListensOnEveryAddress fails now and then with a connection reset by peer on its second address

## Goal

This story remediates [I-0466](../../../design/issues/I-0466-testmcpoverhttplistensoneveryaddress-fails-now-and-then-with-a-connection-reset.md), "TestMCPOverHTTPListensOnEveryAddress fails now and then with a connection reset by peer on its second address". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0466 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0466 is closed with `flai issue close I-0466 --reason` saying what fixed it

## Tasks

## Notes

Cost of delay inputs set by flai from I-0466. time_lost_per_cycle 15m: 15m per occurrence × 1 occurrence ÷ 1 cycle of 168h (first reported 2026-12-11T03:40:18Z, 0 days before this story; under one cycle counts as one).
