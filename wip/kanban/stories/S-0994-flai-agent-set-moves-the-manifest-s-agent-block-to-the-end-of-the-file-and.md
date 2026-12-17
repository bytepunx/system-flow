---
id: S-0994
type: story
nature: remediation
title: flai agent set moves the manifest's agent block to the end of the file and deletes its comments and those of the key after it
status: backlog
owner: alex
created: 2026-12-17T08:26:37Z
updated: 2026-12-17T08:27:02Z
transitions: []
tags: []
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
cost_of_delay:
  inputs:
    time_lost_per_cycle: 2m
    by: flai
    at: 2026-12-17T08:26:37Z
finalized:
  by: alex
  at: 2026-12-17T08:27:02Z
---
# S-0994 flai agent set moves the manifest's agent block to the end of the file and deletes its comments and those of the key after it

## Goal

This story remediates [I-0468](../../../design/issues/I-0468-flai-agent-set-moves-the-manifest-s-agent-block-to-the-end-of-the-file-and.md), "flai agent set moves the manifest's agent block to the end of the file and deletes its comments and those of the key after it". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0468 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0468 is closed with `flai issue close I-0468 --reason` saying what fixed it

## Tasks

## Notes

Cost of delay inputs set by flai from I-0468. time_lost_per_cycle 2m: 2m per occurrence × 1 occurrence ÷ 1 cycle of 168h (first reported 2026-12-11T08:28:51Z, 6 days before this story; under one cycle counts as one).
