---
id: S-1180
type: story
nature: remediation
title: "One mermaid diagram that does not parse blanks the whole documentation page and shows the error as [object Object]"
status: backlog
owner: alex
created: 2027-01-02T08:59:41Z
updated: 2027-01-02T08:59:41Z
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
    at: 2027-01-02T08:59:41Z
---
# S-1180 One mermaid diagram that does not parse blanks the whole documentation page and shows the error as [object Object]

## Goal

This story remediates [I-0570](../../../design/issues/I-0570-one-mermaid-diagram-that-does-not-parse-blanks-the-whole-documentation-page-and.md), "One mermaid diagram that does not parse blanks the whole documentation page and shows the error as [object Object]". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0570 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0570 is closed with `flai issue close I-0570 --reason` saying what fixed it

## Tasks

## Notes

Cost of delay inputs set by flai from I-0570. time_lost_per_cycle 5m: 5m per occurrence × 1 occurrence ÷ 1 cycle of 168h (first reported 2026-12-29T02:57:18Z, 4.3 days before this story; under one cycle counts as one).
