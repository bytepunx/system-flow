---
id: S-1150
type: story
nature: remediation
title: flai takes the branch checked out in the main checkout as the main branch, so sync, the review lane, resolve, send-back, accept, and the merge queue rebase stories onto any branch left there
status: backlog
owner: alex
created: 2027-01-02T08:59:08Z
updated: 2027-01-02T08:59:08Z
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
    time_lost_per_cycle: 15m
    by: flai
    at: 2027-01-02T08:59:08Z
---
# S-1150 flai takes the branch checked out in the main checkout as the main branch, so sync, the review lane, resolve, send-back, accept, and the merge queue rebase stories onto any branch left there

## Goal

This story remediates [I-0606](../../../design/issues/I-0606-flai-takes-the-branch-checked-out-in-the-main-checkout-as-the-main-branch-so.md), "flai takes the branch checked out in the main checkout as the main branch, so sync, the review lane, resolve, send-back, accept, and the merge queue rebase stories onto any branch left there". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0606 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0606 is closed with `flai issue close I-0606 --reason` saying what fixed it

## Tasks

## Notes

Cost of delay inputs set by flai from I-0606. time_lost_per_cycle 15m: 15m per occurrence × 1 occurrence ÷ 1 cycle of 168h (first reported 2026-12-30T14:08:38Z, 2.8 days before this story; under one cycle counts as one).
