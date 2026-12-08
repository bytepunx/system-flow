---
id: S-0894
type: story
nature: improvement
title: "flai serve warns of a held host-wide checks list only at its start, with no thread per served project as ADR-0341 §4 names"
status: backlog
owner: alex
created: 2026-12-08T08:46:53Z
updated: 2026-12-08T08:46:53Z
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
    time_lost_per_cycle: 10m
    by: flai
    at: 2026-12-08T08:46:53Z
---
# S-0894 flai serve warns of a held host-wide checks list only at its start, with no thread per served project as ADR-0341 §4 names

## Goal

This story remediates [I-0450](../../../design/issues/I-0450-flai-serve-warns-of-a-held-host-wide-checks-list-only-at-its-start-with-no.md), "flai serve warns of a held host-wide checks list only at its start, with no thread per served project as ADR-0341 §4 names". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0450 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0450 is closed with `flai issue close I-0450 --reason` saying what fixed it

## Tasks

## Notes

Cost of delay inputs set by flai from I-0450. time_lost_per_cycle 10m: 10m per occurrence × 1 occurrence ÷ 1 cycle of 168h (first reported 2026-12-08T07:41:49Z, 0 days before this story; under one cycle counts as one).
