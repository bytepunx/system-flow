---
id: S-0906
type: story
nature: remediation
title: "A refusal and a command's help name the baseline's states where a project's workflow adds one: has-task says before it goes to review, flai board limit lists ready, in-progress, or review"
status: backlog
owner: alex
created: 2026-12-09T00:06:16Z
updated: 2026-12-09T00:06:16Z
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
    at: 2026-12-09T00:06:16Z
---
# S-0906 A refusal and a command's help name the baseline's states where a project's workflow adds one: has-task says before it goes to review, flai board limit lists ready, in-progress, or review

## Goal

This story remediates [I-0403](../../../design/issues/I-0403-a-refusal-and-a-command-s-help-name-the-baseline-s-states-where-a-project-s.md), "A refusal and a command's help name the baseline's states where a project's workflow adds one: has-task says before it goes to review, flai board limit lists ready, in-progress, or review". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0403 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0403 is closed with `flai issue close I-0403 --reason` saying what fixed it

## Tasks

## Notes

Cost of delay inputs set by flai from I-0403. time_lost_per_cycle 2m: 5m per occurrence × 1 occurrence ÷ 3.1 cycles of 168h (first reported 2026-11-17T11:35:25Z, 21.5 days before this story).
