---
id: S-1093
type: story
nature: remediation
title: "TestAStorySentBackOnTheOperatorsReplyGetsItsAgentInItsSessionOnce fails in a close-out's integration tier: a second look starts the agent again for the same send back"
status: backlog
owner: alex
created: 2026-12-30T12:32:57Z
updated: 2026-12-30T12:32:57Z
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
    time_lost_per_cycle: 1h56m
    by: flai
    at: 2026-12-30T12:32:57Z
---
# S-1093 TestAStorySentBackOnTheOperatorsReplyGetsItsAgentInItsSessionOnce fails in a close-out's integration tier: a second look starts the agent again for the same send back

## Goal

This story remediates [I-0577](../../../design/issues/I-0577-testastorysentbackontheoperatorsreplygetsitsagentinitssessiononce-fails-in-a.md), "TestAStorySentBackOnTheOperatorsReplyGetsItsAgentInItsSessionOnce fails in a close-out's integration tier: a second look starts the agent again for the same send back". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0577 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0577 is closed with `flai issue close I-0577 --reason` saying what fixed it

## Tasks

## Notes

Cost of delay inputs set by flai from I-0577. time_lost_per_cycle 1h56m: 29m per occurrence × 4 occurrences ÷ 1 cycle of 168h (first reported 2026-12-29T17:47:40Z, 0.8 days before this story; under one cycle counts as one).
