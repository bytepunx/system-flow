---
id: S-0862
type: story
nature: remediation
title: A flai serve restart cancels a story's kluster deploy or checks, and the cancelled run is taken as a failure that sends the story back from review
status: backlog
owner: alex
created: 2026-11-29T08:09:17Z
updated: 2026-11-29T08:09:17Z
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
    time_lost_per_cycle: 1h
    by: flai
    at: 2026-11-29T08:09:17Z
---
# S-0862 A flai serve restart cancels a story's kluster deploy or checks, and the cancelled run is taken as a failure that sends the story back from review

## Goal

This story remediates [I-0431](../../../design/issues/I-0431-a-flai-serve-restart-cancels-a-story-s-kluster-deploy-or-checks-and-the.md), "A flai serve restart cancels a story's kluster deploy or checks, and the cancelled run is taken as a failure that sends the story back from review". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0431 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0431 is closed with `flai issue close I-0431 --reason` saying what fixed it

## Tasks

## Notes

Cost of delay inputs set by flai from I-0431. time_lost_per_cycle 1h carried over from I-0431's Impact section. Its Impact time_lost_per_cycle was taken rather than the 12m derived from its cost and count.
