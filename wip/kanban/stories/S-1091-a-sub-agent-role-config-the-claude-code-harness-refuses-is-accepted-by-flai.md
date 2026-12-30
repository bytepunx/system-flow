---
id: S-1091
type: story
nature: remediation
title: A sub-agent role config the claude-code harness refuses is accepted by flai agent set, every strategic start then fails with no thread to the operator, and a story made meanwhile keeps the refused block after the default is fixed
status: backlog
owner: alex
created: 2026-12-30T12:32:54Z
updated: 2026-12-30T12:32:54Z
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
    time_lost_per_cycle: 48h
    by: flai
    at: 2026-12-30T12:32:54Z
---
# S-1091 A sub-agent role config the claude-code harness refuses is accepted by flai agent set, every strategic start then fails with no thread to the operator, and a story made meanwhile keeps the refused block after the default is fixed

## Goal

This story remediates [I-0586](../../../design/issues/I-0586-a-sub-agent-role-config-the-claude-code-harness-refuses-is-accepted-by-flai.md), "A sub-agent role config the claude-code harness refuses is accepted by flai agent set, every strategic start then fails with no thread to the operator, and a story made meanwhile keeps the refused block after the default is fixed", which the analysis in [2026-12-30-all.md](../../../design/analysis/2026-12-30-all.md) found. The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0586 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0586 is closed with `flai issue close I-0586 --reason` saying what fixed it

## Tasks

## Notes

The analyzer found I-0586: the analysis the goal links gives its evidence.

Cost of delay inputs set by flai from I-0586. time_lost_per_cycle 48h carried over from I-0586's Impact section. Its Impact time_lost_per_cycle was taken rather than the 48h derived from its cost and count.
