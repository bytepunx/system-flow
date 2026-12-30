---
id: S-1097
type: story
nature: remediation
title: flai serve's validate job checks a story with the host's own flai, not the manifest's flai.command, so a host behind the tree fails every story ticked with evidence
status: backlog
owner: alex
created: 2026-12-30T12:33:01Z
updated: 2026-12-30T12:33:01Z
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
    at: 2026-12-30T12:33:01Z
---
# S-1097 flai serve's validate job checks a story with the host's own flai, not the manifest's flai.command, so a host behind the tree fails every story ticked with evidence

## Goal

This story remediates [I-0575](../../../design/issues/I-0575-flai-serve-s-validate-job-checks-a-story-with-the-host-s-own-flai-not-the.md), "flai serve's validate job checks a story with the host's own flai, not the manifest's flai.command, so a host behind the tree fails every story ticked with evidence", which the analysis in [2026-12-30-all.md](../../../design/analysis/2026-12-30-all.md) found. The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0575 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0575 is closed with `flai issue close I-0575 --reason` saying what fixed it

## Tasks

## Notes

The analyzer found I-0575: the analysis the goal links gives its evidence.

Cost of delay inputs set by flai from I-0575. time_lost_per_cycle 1h carried over from I-0575's Impact section. Its Impact time_lost_per_cycle was taken rather than the 1h derived from its cost and count.
