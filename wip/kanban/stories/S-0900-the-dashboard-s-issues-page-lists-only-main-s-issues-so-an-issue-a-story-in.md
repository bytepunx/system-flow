---
id: S-0900
type: story
nature: remediation
title: The dashboard's issues page lists only main's issues, so an issue a story in progress recorded on its branch is invisible there until the story is accepted
status: backlog
owner: alex
created: 2026-12-09T00:06:10Z
updated: 2026-12-09T00:06:10Z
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
    at: 2026-12-09T00:06:10Z
---
# S-0900 The dashboard's issues page lists only main's issues, so an issue a story in progress recorded on its branch is invisible there until the story is accepted

## Goal

This story remediates [I-0449](../../../design/issues/I-0449-the-dashboard-s-issues-page-lists-only-main-s-issues-so-an-issue-a-story-in.md), "The dashboard's issues page lists only main's issues, so an issue a story in progress recorded on its branch is invisible there until the story is accepted". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0449 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0449 is closed with `flai issue close I-0449 --reason` saying what fixed it

## Tasks

## Notes

Cost of delay inputs set by flai from I-0449. time_lost_per_cycle 10m: 10m per occurrence × 1 occurrence ÷ 1 cycle of 168h (first reported 2026-12-07T23:42:24Z, 1 day before this story; under one cycle counts as one).
