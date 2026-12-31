---
id: S-1130
type: story
nature: remediation
title: A rebase and resolve job that sends a story back opens no thread when the close-out output it quotes fails the markdown lint, so the story's agent is never started again and the story sits in progress with nobody on it
status: backlog
owner: alex
created: 2026-12-31T23:45:43Z
updated: 2026-12-31T23:45:43Z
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
    time_lost_per_cycle: 5h
    by: flai
    at: 2026-12-31T23:45:43Z
---
# S-1130 A rebase and resolve job that sends a story back opens no thread when the close-out output it quotes fails the markdown lint, so the story's agent is never started again and the story sits in progress with nobody on it

## Goal

This story remediates [I-0614](../../../design/issues/I-0614-a-rebase-and-resolve-job-that-sends-a-story-back-opens-no-thread-when-the-close.md), "A rebase and resolve job that sends a story back opens no thread when the close-out output it quotes fails the markdown lint, so the story's agent is never started again and the story sits in progress with nobody on it". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0614 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0614 is closed with `flai issue close I-0614 --reason` saying what fixed it

## Tasks

## Notes

Cost of delay inputs set by flai from I-0614. time_lost_per_cycle 5h: 5h per occurrence × 1 occurrence ÷ 1 cycle of 168h (first reported 2026-12-30T15:20:06Z, 1.4 days before this story; under one cycle counts as one).
