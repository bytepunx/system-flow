---
id: S-0865
type: story
nature: remediation
title: flai stream sync reports a rebased branch undoes main's line when both extend the same one-line list in system-flow.yaml and the branch keeps every entry of main's
status: backlog
owner: alex
created: 2026-12-02T19:26:11Z
updated: 2026-12-02T19:26:11Z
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
    time_lost_per_cycle: 20m
    by: flai
    at: 2026-12-02T19:26:11Z
---
# S-0865 flai stream sync reports a rebased branch undoes main's line when both extend the same one-line list in system-flow.yaml and the branch keeps every entry of main's

## Goal

This story remediates [I-0437](../../../design/issues/I-0437-flai-stream-sync-reports-a-rebased-branch-undoes-main-s-line-when-both-extend.md), "flai stream sync reports a rebased branch undoes main's line when both extend the same one-line list in system-flow.yaml and the branch keeps every entry of main's". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0437 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0437 is closed with `flai issue close I-0437 --reason` saying what fixed it

## Tasks

## Notes

Cost of delay inputs set by flai from I-0437. time_lost_per_cycle 20m carried over from I-0437's Impact section. Its Impact time_lost_per_cycle was taken rather than the 20m derived from its cost and count.
