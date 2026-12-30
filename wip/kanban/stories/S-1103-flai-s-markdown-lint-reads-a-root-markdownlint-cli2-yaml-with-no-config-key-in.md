---
id: S-1103
type: story
nature: remediation
title: flai's markdown lint reads a root .markdownlint-cli2.yaml with no config key in place of .markdownlint.yaml, and follows no extends, so it lints wip/ with markdownlint's default rules
status: backlog
owner: alex
created: 2026-12-30T15:04:39Z
updated: 2026-12-30T15:04:39Z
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
    time_lost_per_cycle: 30m
    by: flai
    at: 2026-12-30T15:04:39Z
---
# S-1103 flai's markdown lint reads a root .markdownlint-cli2.yaml with no config key in place of .markdownlint.yaml, and follows no extends, so it lints wip/ with markdownlint's default rules

## Goal

This story remediates [I-0603](../../../design/issues/I-0603-flai-s-markdown-lint-reads-a-root-markdownlint-cli2-yaml-with-no-config-key-in.md), "flai's markdown lint reads a root .markdownlint-cli2.yaml with no config key in place of .markdownlint.yaml, and follows no extends, so it lints wip/ with markdownlint's default rules". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0603 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0603 is closed with `flai issue close I-0603 --reason` saying what fixed it

## Tasks

## Notes

Cost of delay inputs set by flai from I-0603. time_lost_per_cycle 30m: 30m per occurrence × 1 occurrence ÷ 1 cycle of 168h (first reported 2026-12-30T13:49:21Z, 0.1 days before this story; under one cycle counts as one).
