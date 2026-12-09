---
id: S-0907
type: story
nature: improvement
title: flai board's text shows each column's place and limit but not its kind, which only --json and board.get give
status: backlog
owner: alex
created: 2026-12-09T00:06:17Z
updated: 2026-12-09T00:06:17Z
transitions: []
tags: []
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
draft: true
cost_of_delay:
  inputs:
    time_lost_per_cycle: 2m
    by: flai
    at: 2026-12-09T00:06:17Z
---
# S-0907 flai board's text shows each column's place and limit but not its kind, which only --json and board.get give

## Goal

This story remediates [I-0404](../../../design/issues/I-0404-flai-board-s-text-shows-each-column-s-place-and-limit-but-not-its-kind-which.md), "flai board's text shows each column's place and limit but not its kind, which only --json and board.get give". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0404 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0404 is closed with `flai issue close I-0404 --reason` saying what fixed it

## Tasks

## Notes

Cost of delay inputs set by flai from I-0404. time_lost_per_cycle 2m: 5m per occurrence × 1 occurrence ÷ 3.1 cycles of 168h (first reported 2026-11-17T11:35:28Z, 21.5 days before this story).
