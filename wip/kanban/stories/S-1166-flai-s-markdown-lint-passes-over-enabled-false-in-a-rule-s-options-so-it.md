---
id: S-1166
type: story
nature: remediation
title: "flai's markdown lint passes over enabled: false in a rule's options, so it applies a rule markdownlint turns off"
status: backlog
owner: alex
created: 2027-01-02T08:59:26Z
updated: 2027-01-02T08:59:26Z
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
    time_lost_per_cycle: 10m
    by: flai
    at: 2027-01-02T08:59:26Z
---
# S-1166 flai's markdown lint passes over enabled: false in a rule's options, so it applies a rule markdownlint turns off

## Goal

This story remediates [I-0615](../../../design/issues/I-0615-flai-s-markdown-lint-passes-over-enabled-false-in-a-rule-s-options-so-it.md), "flai's markdown lint passes over enabled: false in a rule's options, so it applies a rule markdownlint turns off". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0615 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0615 is closed with `flai issue close I-0615 --reason` saying what fixed it

## Tasks

## Notes

Cost of delay inputs set by flai from I-0615. time_lost_per_cycle 10m: 10m per occurrence × 1 occurrence ÷ 1 cycle of 168h (first reported 2026-12-30T16:15:47Z, 2.7 days before this story; under one cycle counts as one).
