---
id: S-1148
type: story
nature: remediation
title: flai serve's auto-upgrade restart kills an assistant turn in progress and records it as stopped by the operator
status: backlog
owner: alex
created: 2027-01-02T08:59:06Z
updated: 2027-01-02T08:59:06Z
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
    time_lost_per_cycle: 13m
    by: flai
    at: 2027-01-02T08:59:06Z
---
# S-1148 flai serve's auto-upgrade restart kills an assistant turn in progress and records it as stopped by the operator

## Goal

This story remediates [I-0536](../../../design/issues/I-0536-flai-serve-s-auto-upgrade-restart-kills-an-assistant-turn-in-progress-and.md), "flai serve's auto-upgrade restart kills an assistant turn in progress and records it as stopped by the operator". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0536 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0536 is closed with `flai issue close I-0536 --reason` saying what fixed it

## Tasks

## Notes

Cost of delay inputs set by flai from I-0536. time_lost_per_cycle 13m: 15m per occurrence × 1 occurrence ÷ 1.2 cycles of 168h (first reported 2026-12-24T16:41:29Z, 8.7 days before this story).
