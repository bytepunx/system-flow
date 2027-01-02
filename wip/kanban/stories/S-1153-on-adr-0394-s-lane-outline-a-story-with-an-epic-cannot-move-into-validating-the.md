---
id: S-1153
type: story
nature: remediation
title: "On ADR-0394's lane outline a story with an epic cannot move into validating: the epic follows it, and the epic's review-to-validating move needs children-closed"
status: backlog
owner: alex
created: 2027-01-02T08:59:11Z
updated: 2027-01-02T08:59:11Z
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
    at: 2027-01-02T08:59:11Z
---
# S-1153 On ADR-0394's lane outline a story with an epic cannot move into validating: the epic follows it, and the epic's review-to-validating move needs children-closed

## Goal

This story remediates [I-0503](../../../design/issues/I-0503-on-adr-0394-s-lane-outline-a-story-with-an-epic-cannot-move-into-validating-the.md), "On ADR-0394's lane outline a story with an epic cannot move into validating: the epic follows it, and the epic's review-to-validating move needs children-closed". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0503 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0503 is closed with `flai issue close I-0503 --reason` saying what fixed it

## Tasks

## Notes

Cost of delay inputs set by flai from I-0503. time_lost_per_cycle 5m: 10m per occurrence × 1 occurrence ÷ 2.1 cycles of 168h (first reported 2026-12-18T19:08:29Z, 14.6 days before this story).
