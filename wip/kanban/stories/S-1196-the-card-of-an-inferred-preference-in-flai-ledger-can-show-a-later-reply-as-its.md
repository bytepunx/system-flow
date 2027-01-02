---
id: S-1196
type: story
nature: remediation
title: The card of an inferred preference in flai ledger can show a later reply as its question
status: backlog
owner: alex
created: 2027-01-02T09:00:04Z
updated: 2027-01-02T09:00:04Z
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
    at: 2027-01-02T09:00:04Z
---
# S-1196 The card of an inferred preference in flai ledger can show a later reply as its question

## Goal

This story remediates [I-0641](../../../design/issues/I-0641-the-card-of-an-inferred-preference-in-flai-ledger-can-show-a-later-reply-as-its.md), "The card of an inferred preference in flai ledger can show a later reply as its question". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0641 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0641 is closed with `flai issue close I-0641 --reason` saying what fixed it

## Tasks

## Notes

Cost of delay inputs set by flai from I-0641. time_lost_per_cycle 5m: 5m per occurrence × 1 occurrence ÷ 1 cycle of 168h (first reported 2027-01-02T07:52:16Z, 0 days before this story; under one cycle counts as one).
