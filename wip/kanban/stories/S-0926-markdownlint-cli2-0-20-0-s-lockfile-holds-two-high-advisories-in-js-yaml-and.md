---
id: S-0926
type: story
nature: remediation
title: markdownlint-cli2 0.20.0's lockfile holds two high advisories, in js-yaml and markdown-it, that npm audit fails on and only markdownlint-cli2 0.24.2 fixes
status: backlog
owner: alex
created: 2026-12-10T02:33:14Z
updated: 2026-12-10T02:33:14Z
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
    time_lost_per_cycle: 5m
    by: flai
    at: 2026-12-10T02:33:14Z
---
# S-0926 markdownlint-cli2 0.20.0's lockfile holds two high advisories, in js-yaml and markdown-it, that npm audit fails on and only markdownlint-cli2 0.24.2 fixes

## Goal

This story remediates [I-0462](../../../design/issues/I-0462-markdownlint-cli2-0-20-0-s-lockfile-holds-two-high-advisories-in-js-yaml-and.md), "markdownlint-cli2 0.20.0's lockfile holds two high advisories, in js-yaml and markdown-it, that npm audit fails on and only markdownlint-cli2 0.24.2 fixes". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0462 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0462 is closed with `flai issue close I-0462 --reason` saying what fixed it

## Tasks

## Notes

Cost of delay inputs set by flai from I-0462. time_lost_per_cycle 5m: 5m per occurrence × 1 occurrence ÷ 1 cycle of 168h (first reported 2026-12-09T20:53:53Z, 0.2 days before this story; under one cycle counts as one).
