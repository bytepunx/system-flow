---
id: S-1088
type: story
nature: remediation
title: CLAUDE.md lists the states without validating, and the strategic-agents convention names four roles, not the assistant or the merger
status: backlog
owner: alex
created: 2026-12-30T05:57:35Z
updated: 2026-12-30T05:57:35Z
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
usage:
  source: sum
  seconds: 0
  models: []
  strategic:
    - kind: analyzer
      seconds: 63
      estimated: true
      models:
        - model: claude-fable-5-2
          input: 8
          output: 5799
          cache_read: 662491
          cache_write: 27739
          cost: 0.8084
        - model: claude-haiku-5-5
          input: 26
          output: 8302
          cache_read: 1183320
          cache_write: 34193
          cost: 0.0658
draft: true
---
# S-1088 CLAUDE.md lists the states without validating, and the strategic-agents convention names four roles, not the assistant or the merger

## Goal

This story remediates [I-0513](../../../design/issues/I-0513-claude-md-lists-the-states-without-validating-and-the-strategic-agents.md), "CLAUDE.md lists the states without validating, and the strategic-agents convention names four roles, not the assistant or the merger", which the analyses in [2026-12-21-all.md](../../../design/analysis/2026-12-21-all.md) and [2026-12-30-all.md](../../../design/analysis/2026-12-30-all.md) found. The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0513 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0513 is closed with `flai issue close I-0513 --reason` saying what fixed it

## Tasks

## Notes

The analyzer found I-0513: the analyses the goal links give its evidence.

Strategic usage carried over from I-0513: analyzer 1m3s, 0.8742 USD.
