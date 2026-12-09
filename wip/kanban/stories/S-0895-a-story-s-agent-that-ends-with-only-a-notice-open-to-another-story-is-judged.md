---
id: S-0895
type: story
nature: remediation
title: A story's agent that ends with only a notice open to another story is judged asked, waiting for a reply the notice never needs, so flai serve never starts it again, even when it crashed
status: backlog
owner: alex
created: 2026-12-09T00:05:59Z
updated: 2026-12-09T00:05:59Z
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
    time_lost_per_cycle: 1h15m
    by: flai
    at: 2026-12-09T00:05:59Z
---
# S-0895 A story's agent that ends with only a notice open to another story is judged asked, waiting for a reply the notice never needs, so flai serve never starts it again, even when it crashed

## Goal

This story remediates [I-0452](../../../design/issues/I-0452-a-story-s-agent-that-ends-with-only-a-notice-open-to-another-story-is-judged.md), "A story's agent that ends with only a notice open to another story is judged asked, waiting for a reply the notice never needs, so flai serve never starts it again, even when it crashed". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0452 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0452 is closed with `flai issue close I-0452 --reason` saying what fixed it

## Tasks

## Notes

Cost of delay inputs set by flai from I-0452. time_lost_per_cycle 1h15m: 1h15m per occurrence × 1 occurrence ÷ 1 cycle of 168h (first reported 2026-12-08T22:59:31Z, 0 days before this story; under one cycle counts as one).
