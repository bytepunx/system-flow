---
id: S-1183
type: story
nature: remediation
title: Over HTTP, auto-approve never reaches a story's agent whose configured name the server makes safe, since mcpServedAgent compares the run's raw name with the safe one
status: backlog
owner: alex
created: 2027-01-02T08:59:45Z
updated: 2027-01-02T08:59:45Z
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
    at: 2027-01-02T08:59:45Z
---
# S-1183 Over HTTP, auto-approve never reaches a story's agent whose configured name the server makes safe, since mcpServedAgent compares the run's raw name with the safe one

## Goal

This story remediates [I-0592](../../../design/issues/I-0592-over-http-auto-approve-never-reaches-a-story-s-agent-whose-configured-name-the.md), "Over HTTP, auto-approve never reaches a story's agent whose configured name the server makes safe, since mcpServedAgent compares the run's raw name with the safe one". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0592 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0592 is closed with `flai issue close I-0592 --reason` saying what fixed it

## Tasks

## Notes

Cost of delay inputs set by flai from I-0592. time_lost_per_cycle 5m: 5m per occurrence × 1 occurrence ÷ 1 cycle of 168h (first reported 2026-12-30T07:11:32Z, 3.1 days before this story; under one cycle counts as one).
