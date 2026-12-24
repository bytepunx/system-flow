---
id: S-1058
type: story
nature: remediation
title: E-0043's inventory misses places that tell the operator or an agent to type a command
status: backlog
parent: E-0043
owner: alex
created: 2026-12-24T04:21:23Z
updated: 2026-12-24T04:21:23Z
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
    time_lost_per_cycle: 30m
    by: flai
    at: 2026-12-24T04:21:23Z
---
# S-1058 E-0043's inventory misses places that tell the operator or an agent to type a command

## Goal

This story remediates [I-0524](../../../design/issues/I-0524-e-0043-s-inventory-misses-places-that-tell-the-operator-or-an-agent-to-type-a.md), "E-0043's inventory misses places that tell the operator or an agent to type a command". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0524 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0524 is closed with `flai issue close I-0524 --reason` saying what fixed it

## Tasks

## Notes

Cost of delay inputs set by flai from I-0524. time_lost_per_cycle 30m: 30m per occurrence × 1 occurrence ÷ 1 cycle of 168h (first reported 2026-12-24T04:21:12Z, 0 days before this story; under one cycle counts as one).
