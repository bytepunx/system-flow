---
id: S-0925
type: story
nature: remediation
title: flaiover's pnpm lockfile holds 1 critical and 18 high advisories that pnpm audit fails on, most fixed by patch updates and one only by SvelteKit 3
status: backlog
owner: alex
created: 2026-12-10T02:33:13Z
updated: 2026-12-10T02:33:13Z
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
    time_lost_per_cycle: 10m
    by: flai
    at: 2026-12-10T02:33:13Z
---
# S-0925 flaiover's pnpm lockfile holds 1 critical and 18 high advisories that pnpm audit fails on, most fixed by patch updates and one only by SvelteKit 3

## Goal

This story remediates [I-0461](../../../design/issues/I-0461-flaiover-s-pnpm-lockfile-holds-1-critical-and-18-high-advisories-that-pnpm.md), "flaiover's pnpm lockfile holds 1 critical and 18 high advisories that pnpm audit fails on, most fixed by patch updates and one only by SvelteKit 3". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0461 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0461 is closed with `flai issue close I-0461 --reason` saying what fixed it

## Tasks

## Notes

Cost of delay inputs set by flai from I-0461. time_lost_per_cycle 10m: 10m per occurrence × 1 occurrence ÷ 1 cycle of 168h (first reported 2026-12-09T20:47:49Z, 0.2 days before this story; under one cycle counts as one).
