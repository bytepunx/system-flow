---
id: S-0936
type: story
nature: remediation
title: TestLayerGivesTheArgumentsScriptsAgentImageGives looks for PNPM_VERSION in install-tools.sh, which S-0905 moved to scripts/tools/pnpm/package.json, and fails on main
status: backlog
owner: alex
created: 2026-12-11T04:44:27Z
updated: 2026-12-11T04:47:02Z
transitions: []
tags: []
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
cost_of_delay:
  inputs:
    time_lost_per_cycle: 10m
    by: flai
    at: 2026-12-11T04:44:27Z
finalized:
  by: alex
  at: 2026-12-11T04:47:02Z
---
# S-0936 TestLayerGivesTheArgumentsScriptsAgentImageGives looks for PNPM_VERSION in install-tools.sh, which S-0905 moved to scripts/tools/pnpm/package.json, and fails on main

## Goal

This story remediates [I-0464](../../../design/issues/I-0464-testlayergivestheargumentsscriptsagentimagegives-looks-for-pnpm-version-in.md), "TestLayerGivesTheArgumentsScriptsAgentImageGives looks for PNPM_VERSION in install-tools.sh, which S-0905 moved to scripts/tools/pnpm/package.json, and fails on main". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0464 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0464 is closed with `flai issue close I-0464 --reason` saying what fixed it

## Tasks

## Notes

Cost of delay inputs set by flai from I-0464. time_lost_per_cycle 10m: 10m per occurrence × 1 occurrence ÷ 1 cycle of 168h (first reported 2026-12-10T03:04:46Z, 1.1 days before this story; under one cycle counts as one).
