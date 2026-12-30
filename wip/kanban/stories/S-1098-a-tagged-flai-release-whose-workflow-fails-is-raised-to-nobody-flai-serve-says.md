---
id: S-1098
type: story
nature: improvement
title: "A tagged flai release whose workflow fails is raised to nobody: flai serve says only that the release is not published, and the host stays behind main"
status: backlog
owner: alex
created: 2026-12-30T12:33:03Z
updated: 2026-12-30T12:33:03Z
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
    time_lost_per_cycle: 1h
    by: flai
    at: 2026-12-30T12:33:03Z
---
# S-1098 A tagged flai release whose workflow fails is raised to nobody: flai serve says only that the release is not published, and the host stays behind main

## Goal

This story remediates [I-0587](../../../design/issues/I-0587-a-tagged-flai-release-whose-workflow-fails-is-raised-to-nobody-flai-serve-says.md), "A tagged flai release whose workflow fails is raised to nobody: flai serve says only that the release is not published, and the host stays behind main", which the analysis in [2026-12-30-all.md](../../../design/analysis/2026-12-30-all.md) found. The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0587 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0587 is closed with `flai issue close I-0587 --reason` saying what fixed it

## Tasks

## Notes

The analyzer found I-0587: the analysis the goal links gives its evidence.

Cost of delay inputs set by flai from I-0587. time_lost_per_cycle 1h carried over from I-0587's Impact section. Its Impact time_lost_per_cycle was taken rather than the 1h derived from its cost and count.
