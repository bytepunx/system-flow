---
id: S-1173
type: story
nature: improvement
title: The ADR index and the issues summary are written again only in a shell, with flai check --fix, flai adr index, or flai issue summary
status: backlog
owner: alex
created: 2027-01-02T08:59:34Z
updated: 2027-01-02T08:59:34Z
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
    time_lost_per_cycle: 4m
    by: flai
    at: 2027-01-02T08:59:34Z
---
# S-1173 The ADR index and the issues summary are written again only in a shell, with flai check --fix, flai adr index, or flai issue summary

## Goal

This story remediates [I-0533](../../../design/issues/I-0533-the-adr-index-and-the-issues-summary-are-written-again-only-in-a-shell-with.md), "The ADR index and the issues summary are written again only in a shell, with flai check --fix, flai adr index, or flai issue summary". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0533 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0533 is closed with `flai issue close I-0533 --reason` saying what fixed it

## Tasks

## Notes

Cost of delay inputs set by flai from I-0533. time_lost_per_cycle 4m: 5m per occurrence × 1 occurrence ÷ 1.2 cycles of 168h (first reported 2026-12-24T16:23:37Z, 8.7 days before this story).
