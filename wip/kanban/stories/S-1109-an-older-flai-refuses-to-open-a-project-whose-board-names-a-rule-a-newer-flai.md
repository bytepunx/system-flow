---
id: S-1109
type: story
nature: improvement
title: An older flai refuses to open a project whose board names a rule a newer flai added, so a story cannot add a new rule to this repository's own board
status: backlog
owner: alex
created: 2026-12-30T15:05:13Z
updated: 2026-12-30T15:05:13Z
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
    time_lost_per_cycle: 18m
    by: flai
    at: 2026-12-30T15:05:13Z
---
# S-1109 An older flai refuses to open a project whose board names a rule a newer flai added, so a story cannot add a new rule to this repository's own board

## Goal

This story remediates [I-0518](../../../design/issues/I-0518-an-older-flai-refuses-to-open-a-project-whose-board-names-a-rule-a-newer-flai.md), "An older flai refuses to open a project whose board names a rule a newer flai added, so a story cannot add a new rule to this repository's own board". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0518 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0518 is closed with `flai issue close I-0518 --reason` saying what fixed it

## Tasks

## Notes

Cost of delay inputs set by flai from I-0518. time_lost_per_cycle 18m: 20m per occurrence × 1 occurrence ÷ 1.1 cycles of 168h (first reported 2026-12-22T13:57:55Z, 8 days before this story).
