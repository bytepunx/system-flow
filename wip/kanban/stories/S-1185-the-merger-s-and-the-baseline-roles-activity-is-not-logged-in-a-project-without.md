---
id: S-1185
type: story
nature: remediation
title: The merger's and the baseline roles' activity is not logged in a project without design/workflows/roles/merger.md, since Repo.ActivityKinds takes the merger from its role file alone
status: backlog
owner: alex
created: 2027-01-02T08:59:47Z
updated: 2027-01-02T08:59:47Z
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
    time_lost_per_cycle: 5m
    by: flai
    at: 2027-01-02T08:59:47Z
---
# S-1185 The merger's and the baseline roles' activity is not logged in a project without design/workflows/roles/merger.md, since Repo.ActivityKinds takes the merger from its role file alone

## Goal

This story remediates [I-0594](../../../design/issues/I-0594-the-merger-s-and-the-baseline-roles-activity-is-not-logged-in-a-project-without.md), "The merger's and the baseline roles' activity is not logged in a project without design/workflows/roles/merger.md, since Repo.ActivityKinds takes the merger from its role file alone". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0594 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0594 is closed with `flai issue close I-0594 --reason` saying what fixed it

## Tasks

## Notes

Cost of delay inputs set by flai from I-0594. time_lost_per_cycle 5m: 5m per occurrence × 1 occurrence ÷ 1 cycle of 168h (first reported 2026-12-30T07:56:02Z, 3 days before this story; under one cycle counts as one).
