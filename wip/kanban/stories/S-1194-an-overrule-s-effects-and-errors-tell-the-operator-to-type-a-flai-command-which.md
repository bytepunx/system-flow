---
id: S-1194
type: story
nature: improvement
title: An overrule's effects and errors tell the operator to type a flai command, which the dashboard's ledger card shows
status: backlog
owner: alex
created: 2027-01-02T09:00:00Z
updated: 2027-01-02T09:00:00Z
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
    at: 2027-01-02T09:00:00Z
---
# S-1194 An overrule's effects and errors tell the operator to type a flai command, which the dashboard's ledger card shows

## Goal

This story remediates [I-0639](../../../design/issues/I-0639-an-overrule-s-effects-and-errors-tell-the-operator-to-type-a-flai-command-which.md), "An overrule's effects and errors tell the operator to type a flai command, which the dashboard's ledger card shows". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0639 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0639 is closed with `flai issue close I-0639 --reason` saying what fixed it

## Tasks

## Notes

Cost of delay inputs set by flai from I-0639. time_lost_per_cycle 5m: 5m per occurrence × 1 occurrence ÷ 1 cycle of 168h (first reported 2027-01-02T07:00:59Z, 0.1 days before this story; under one cycle counts as one).
