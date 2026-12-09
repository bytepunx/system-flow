---
id: S-0913
type: story
nature: improvement
title: flai guard refuses a story's agent a Bash line that names a path under flai/internal/kluster/, reading it as the kluster program
status: backlog
owner: alex
created: 2026-12-09T00:06:22Z
updated: 2026-12-09T00:06:22Z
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
    time_lost_per_cycle: 4m
    by: flai
    at: 2026-12-09T00:06:22Z
---
# S-0913 flai guard refuses a story's agent a Bash line that names a path under flai/internal/kluster/, reading it as the kluster program

## Goal

This story remediates [I-0434](../../../design/issues/I-0434-flai-guard-refuses-a-story-s-agent-a-bash-line-that-names-a-path-under-flai.md), "flai guard refuses a story's agent a Bash line that names a path under flai/internal/kluster/, reading it as the kluster program". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0434 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0434 is closed with `flai issue close I-0434 --reason` saying what fixed it

## Tasks

## Notes

Cost of delay inputs set by flai from I-0434. time_lost_per_cycle 4m: 5m per occurrence × 1 occurrence ÷ 1.4 cycles of 168h (first reported 2026-11-29T10:20:46Z, 9.6 days before this story).
