---
id: S-0863
type: story
nature: improvement
title: A project that lists no shared paths gets overlap conversations on design/issues/summary.md, which flai generates, and on additive issue bumps, each waking another story's agent
status: backlog
owner: alex
created: 2026-11-29T08:09:18Z
updated: 2026-11-29T08:09:18Z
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
    time_lost_per_cycle: 30m
    by: flai
    at: 2026-11-29T08:09:18Z
---
# S-0863 A project that lists no shared paths gets overlap conversations on design/issues/summary.md, which flai generates, and on additive issue bumps, each waking another story's agent

## Goal

This story remediates [I-0432](../../../design/issues/I-0432-a-project-that-lists-no-shared-paths-gets-overlap-conversations-on-design.md), "A project that lists no shared paths gets overlap conversations on design/issues/summary.md, which flai generates, and on additive issue bumps, each waking another story's agent". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0432 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0432 is closed with `flai issue close I-0432 --reason` saying what fixed it

## Tasks

## Notes

Cost of delay inputs set by flai from I-0432. time_lost_per_cycle 30m carried over from I-0432's Impact section. Its Impact time_lost_per_cycle was taken rather than the 6m derived from its cost and count.
