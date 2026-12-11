---
id: S-0937
type: story
nature: remediation
title: The work-management convention says an agent over HTTP sends the project token and names itself in X-Flai-Agent, which since ADR-0348 holds only for a session started by hand
status: backlog
owner: alex
created: 2026-12-11T04:44:28Z
updated: 2026-12-11T04:47:06Z
transitions: []
tags: []
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
cost_of_delay:
  inputs:
    time_lost_per_cycle: 5m
    by: flai
    at: 2026-12-11T04:44:28Z
finalized:
  by: alex
  at: 2026-12-11T04:47:06Z
---
# S-0937 The work-management convention says an agent over HTTP sends the project token and names itself in X-Flai-Agent, which since ADR-0348 holds only for a session started by hand

## Goal

This story remediates [I-0455](../../../design/issues/I-0455-the-work-management-convention-says-an-agent-over-http-sends-the-project-token.md), "The work-management convention says an agent over HTTP sends the project token and names itself in X-Flai-Agent, which since ADR-0348 holds only for a session started by hand". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0455 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0455 is closed with `flai issue close I-0455 --reason` saying what fixed it

## Tasks

## Notes

Cost of delay inputs set by flai from I-0455. time_lost_per_cycle 5m: 5m per occurrence × 1 occurrence ÷ 1 cycle of 168h (first reported 2026-12-09T03:36:58Z, 2 days before this story; under one cycle counts as one).
