---
id: S-1172
type: story
nature: improvement
title: A container flai serve could not stop is stopped only in a shell, with docker stop
status: backlog
owner: alex
created: 2027-01-02T08:59:32Z
updated: 2027-01-02T12:26:21Z
transitions: []
tags: [cli]
topics: [docker, harness]
touches: [flai/internal/serve/container_left.go, flai/internal/serve/container_left_test.go, flai/internal/serve/container.go, flai/internal/serve/container_test.go, flai/internal/serve/stop.go, flai/internal/serve/orchestrate.go, flai/internal/serve/orchestrate_hold.go, flai/internal/serve/agents_state.go, flai/internal/serve/serve.go, design/system/flai-cli.md, design/system/flaiover-dashboard.md, docs/users/flai.md, docs/operators/index.md, design/issues/I-0532-a-container-flai-serve-could-not-stop-is-stopped-only-in-a-shell-with-docker.md, design/issues/summary.md]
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
    time_lost_per_cycle: 4m
    by: flai
    at: 2027-01-02T08:59:32Z
---
# S-1172 A container flai serve could not stop is stopped only in a shell, with docker stop

## Goal

This story remediates [I-0532](../../../design/issues/I-0532-a-container-flai-serve-could-not-stop-is-stopped-only-in-a-shell-with-docker.md), "A container flai serve could not stop is stopped only in a shell, with docker stop". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0532 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0532 is closed with `flai issue close I-0532 --reason` saying what fixed it

## Tasks
- T-5064 flai serve records a container it could not stop and stops it itself, every minute until it is gone
- T-5065 The activity page says which stopped agent's container still runs, and that flai serve goes on trying to stop it
- T-5066 The operators guide no longer lists docker stop for a story's container as a shell step, and I-0532 is closed

## Notes

Cost of delay inputs set by flai from I-0532. time_lost_per_cycle 4m: 5m per occurrence × 1 occurrence ÷ 1.2 cycles of 168h (first reported 2026-12-24T16:23:37Z, 8.7 days before this story).
