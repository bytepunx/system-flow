---
id: S-1197
type: story
nature: improvement
title: The short tests of guard, components, and one command take over two minutes, much of it waiting, in each run that selects them
status: backlog
owner: alex
created: 2027-01-02T09:00:05Z
updated: 2027-01-02T09:00:05Z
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
    time_lost_per_cycle: 2m
    by: flai
    at: 2027-01-02T09:00:05Z
---
# S-1197 The short tests of guard, components, and one command take over two minutes, much of it waiting, in each run that selects them

## Goal

This story remediates [I-0625](../../../design/issues/I-0625-the-short-tests-of-guard-components-and-one-command-take-over-two-minutes-much.md), "The short tests of guard, components, and one command take over two minutes, much of it waiting, in each run that selects them". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0625 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0625 is closed with `flai issue close I-0625 --reason` saying what fixed it

## Tasks

## Notes

Cost of delay inputs set by flai from I-0625. time_lost_per_cycle 2m: 2m per occurrence × 1 occurrence ÷ 1 cycle of 168h (first reported 2026-12-31T23:58:00Z, 1.4 days before this story; under one cycle counts as one).
