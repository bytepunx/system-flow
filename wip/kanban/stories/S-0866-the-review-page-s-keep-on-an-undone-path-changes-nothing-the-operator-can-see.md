---
id: S-0866
type: story
nature: remediation
title: The review page's Keep on an undone path changes nothing the operator can see while another blocker holds Accept, and Rebase and resolve is offered for blockers no rebase clears
status: backlog
owner: alex
created: 2026-12-02T19:26:12Z
updated: 2026-12-02T19:26:12Z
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
    time_lost_per_cycle: 15m
    by: flai
    at: 2026-12-02T19:26:12Z
---
# S-0866 The review page's Keep on an undone path changes nothing the operator can see while another blocker holds Accept, and Rebase and resolve is offered for blockers no rebase clears

## Goal

This story remediates [I-0438](../../../design/issues/I-0438-the-review-page-s-keep-on-an-undone-path-changes-nothing-the-operator-can-see.md), "The review page's Keep on an undone path changes nothing the operator can see while another blocker holds Accept, and Rebase and resolve is offered for blockers no rebase clears". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0438 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0438 is closed with `flai issue close I-0438 --reason` saying what fixed it

## Tasks

## Notes

Cost of delay inputs set by flai from I-0438. time_lost_per_cycle 15m carried over from I-0438's Impact section. Its Impact time_lost_per_cycle was taken rather than the 15m derived from its cost and count.
