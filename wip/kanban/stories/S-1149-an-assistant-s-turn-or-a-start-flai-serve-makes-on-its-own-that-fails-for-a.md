---
id: S-1149
type: story
nature: remediation
title: An assistant's turn, or a start flai serve makes on its own, that fails for a provider's key says only the words, without the operators guide's reason and Why
status: backlog
owner: alex
created: 2027-01-02T08:59:07Z
updated: 2027-01-02T08:59:07Z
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
    at: 2027-01-02T08:59:07Z
---
# S-1149 An assistant's turn, or a start flai serve makes on its own, that fails for a provider's key says only the words, without the operators guide's reason and Why

## Goal

This story remediates [I-0581](../../../design/issues/I-0581-an-assistant-s-turn-or-a-start-flai-serve-makes-on-its-own-that-fails-for-a.md), "An assistant's turn, or a start flai serve makes on its own, that fails for a provider's key says only the words, without the operators guide's reason and Why". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0581 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0581 is closed with `flai issue close I-0581 --reason` saying what fixed it

## Tasks

## Notes

Cost of delay inputs set by flai from I-0581. time_lost_per_cycle 15m: 15m per occurrence × 1 occurrence ÷ 1 cycle of 168h (first reported 2026-12-29T20:34:53Z, 3.5 days before this story; under one cycle counts as one).
