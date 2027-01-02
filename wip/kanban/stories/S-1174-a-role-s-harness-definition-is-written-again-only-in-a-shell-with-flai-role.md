---
id: S-1174
type: story
nature: improvement
title: A role's harness definition is written again only in a shell, with flai role definition
status: backlog
owner: alex
created: 2027-01-02T08:59:35Z
updated: 2027-01-02T08:59:35Z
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
    at: 2027-01-02T08:59:35Z
---
# S-1174 A role's harness definition is written again only in a shell, with flai role definition

## Goal

This story remediates [I-0534](../../../design/issues/I-0534-a-role-s-harness-definition-is-written-again-only-in-a-shell-with-flai-role.md), "A role's harness definition is written again only in a shell, with flai role definition". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0534 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0534 is closed with `flai issue close I-0534 --reason` saying what fixed it

## Tasks

## Notes

Cost of delay inputs set by flai from I-0534. time_lost_per_cycle 4m: 5m per occurrence × 1 occurrence ÷ 1.2 cycles of 168h (first reported 2026-12-24T16:23:38Z, 8.7 days before this story).
