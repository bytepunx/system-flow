---
id: S-1107
type: story
nature: remediation
title: flai issue new and bump write an instance whose markdown the project's lint rejects, which stops every story entering validate until a branch fixes it
status: backlog
owner: alex
created: 2026-12-30T15:05:03Z
updated: 2026-12-30T15:05:03Z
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
    time_lost_per_cycle: 25m
    by: flai
    at: 2026-12-30T15:05:03Z
---
# S-1107 flai issue new and bump write an instance whose markdown the project's lint rejects, which stops every story entering validate until a branch fixes it

## Goal

This story remediates [I-0605](../../../design/issues/I-0605-flai-issue-new-and-bump-write-an-instance-whose-markdown-the-project-s-lint.md), "flai issue new and bump write an instance whose markdown the project's lint rejects, which stops every story entering validate until a branch fixes it". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0605 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0605 is closed with `flai issue close I-0605 --reason` saying what fixed it

## Tasks

## Notes

Cost of delay inputs set by flai from I-0605. time_lost_per_cycle 25m: 25m per occurrence × 1 occurrence ÷ 1 cycle of 168h (first reported 2026-12-30T14:04:49Z, 0 days before this story; under one cycle counts as one).
