---
id: S-1070
type: story
nature: remediation
title: Waiving criteria has no effect
status: backlog
owner: alex
created: 2026-12-28T23:29:45Z
updated: 2026-12-28T23:29:45Z
transitions: []
tags: [dashboard, cli]
agent:
  harness: claude-code
  model: claude-opus-5-6
  config:
    effort: high
  roles:
    explore:
      model: claude-haiku-5-5
cost_of_delay:
  inputs:
    time_lost_per_cycle: 30m
    by: alex
    at: 2026-12-28T23:29:45Z
---
# S-1070 Waiving criteria has no effect

## Goal

When an operator waves criteria it is noted and captured but it does not satisfy the check at review. This requires the operator to edit the story and hand-tick the criteria in order for it to pass - subverting the purpose of waving it in the first place.

## Acceptance criteria
- [ ] When an operator has waived criteria, it should no longer be treated as a blocker for acceptance in the review stage
- [ ] As long as all criteria for a story are either met or waived, the story can be approved, validated (against satisfied criteria), and published
- [ ] Story's with one or more unsatisfied criterion that have not been waived should still block acceptance during review

## Tasks

## Notes
