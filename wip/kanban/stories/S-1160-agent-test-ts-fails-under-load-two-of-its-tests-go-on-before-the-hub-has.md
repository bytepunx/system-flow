---
id: S-1160
type: story
nature: remediation
title: "agent.test.ts fails under load: two of its tests go on before the hub has handled a closed connection"
status: backlog
owner: alex
created: 2027-01-02T08:59:19Z
updated: 2027-01-02T08:59:19Z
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
    time_lost_per_cycle: 10m
    by: flai
    at: 2027-01-02T08:59:19Z
---
# S-1160 agent.test.ts fails under load: two of its tests go on before the hub has handled a closed connection

## Goal

This story remediates [I-0584](../../../design/issues/I-0584-agent-test-ts-fails-under-load-two-of-its-tests-go-on-before-the-hub-has.md), "agent.test.ts fails under load: two of its tests go on before the hub has handled a closed connection". The issue recommends this solution:

The file's `connect` also goes on a fixed 30 ms after its proof, whether or not the registry has taken the flai up, the cause of I-0600. S-1112 fixed that wait in `projects.test.ts` and `project-events.test.ts` with `connectedWithin` and left it here, since some of this file's tests connect a flai that is meant to be refused. The story for this issue is to take it.

## Acceptance criteria
- [ ] The cause I-0584 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0584 is closed with `flai issue close I-0584 --reason` saying what fixed it

## Tasks

## Notes

Cost of delay inputs set by flai from I-0584. time_lost_per_cycle 10m: 10m per occurrence × 1 occurrence ÷ 1 cycle of 168h (first reported 2026-12-29T23:44:23Z, 3.4 days before this story; under one cycle counts as one).
