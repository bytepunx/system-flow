---
id: S-0891
type: story
nature: remediation
title: After a k3d API port moves, flai kluster deploy's own flai-agent ServiceAccount step reads the stale kept kubeconfig and fails a deploy whose deploy script passed
status: backlog
owner: alex
created: 2026-12-08T08:46:51Z
updated: 2026-12-08T08:46:51Z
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
    time_lost_per_cycle: 1h20m
    by: flai
    at: 2026-12-08T08:46:51Z
---
# S-0891 After a k3d API port moves, flai kluster deploy's own flai-agent ServiceAccount step reads the stale kept kubeconfig and fails a deploy whose deploy script passed

## Goal

This story remediates [I-0446](../../../design/issues/I-0446-after-a-k3d-api-port-moves-flai-kluster-deploy-s-own-flai-agent-serviceaccount.md), "After a k3d API port moves, flai kluster deploy's own flai-agent ServiceAccount step reads the stale kept kubeconfig and fails a deploy whose deploy script passed". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0446 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0446 is closed with `flai issue close I-0446 --reason` saying what fixed it

## Tasks

## Notes

Cost of delay inputs set by flai from I-0446. time_lost_per_cycle 1h20m: 40m per occurrence × 2 occurrences ÷ 1 cycle of 168h (first reported 2026-12-07T19:57:37Z, 0.5 days before this story; under one cycle counts as one).
