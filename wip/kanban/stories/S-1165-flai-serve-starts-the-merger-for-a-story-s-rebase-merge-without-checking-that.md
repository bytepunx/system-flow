---
id: S-1165
type: story
nature: remediation
title: flai serve starts the merger for a story's rebase merge without checking that the project's merger role file covers it, so a project at template 1.1.90 gets a merger run that settles nothing
status: backlog
owner: alex
created: 2027-01-02T08:59:25Z
updated: 2027-01-02T08:59:25Z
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
    time_lost_per_cycle: 10m
    by: flai
    at: 2027-01-02T08:59:25Z
---
# S-1165 flai serve starts the merger for a story's rebase merge without checking that the project's merger role file covers it, so a project at template 1.1.90 gets a merger run that settles nothing

## Goal

This story remediates [I-0607](../../../design/issues/I-0607-flai-serve-starts-the-merger-for-a-story-s-rebase-merge-without-checking-that.md), "flai serve starts the merger for a story's rebase merge without checking that the project's merger role file covers it, so a project at template 1.1.90 gets a merger run that settles nothing". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0607 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0607 is closed with `flai issue close I-0607 --reason` saying what fixed it

## Tasks

## Notes

Cost of delay inputs set by flai from I-0607. time_lost_per_cycle 10m: 10m per occurrence × 1 occurrence ÷ 1 cycle of 168h (first reported 2026-12-30T14:10:37Z, 2.8 days before this story; under one cycle counts as one).
