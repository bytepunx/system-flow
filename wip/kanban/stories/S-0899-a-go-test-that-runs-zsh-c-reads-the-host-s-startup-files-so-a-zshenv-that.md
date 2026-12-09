---
id: S-0899
type: story
nature: remediation
title: "A Go test that runs zsh -c reads the host's startup files, so a ~/.zshenv that prints terminal escapes fails TestKlusterEnvQuotesForTheShell"
status: backlog
owner: alex
created: 2026-12-09T00:06:09Z
updated: 2026-12-09T00:06:09Z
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
    at: 2026-12-09T00:06:09Z
---
# S-0899 A Go test that runs zsh -c reads the host's startup files, so a ~/.zshenv that prints terminal escapes fails TestKlusterEnvQuotesForTheShell

## Goal

This story remediates [I-0439](../../../design/issues/I-0439-a-go-test-that-runs-zsh-c-reads-the-host-s-startup-files-so-a-zshenv-that.md), "A Go test that runs zsh -c reads the host's startup files, so a ~/.zshenv that prints terminal escapes fails TestKlusterEnvQuotesForTheShell". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0439 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0439 is closed with `flai issue close I-0439 --reason` saying what fixed it

## Tasks

## Notes

Cost of delay inputs set by flai from I-0439. time_lost_per_cycle 10m: 10m per occurrence × 1 occurrence ÷ 1 cycle of 168h (first reported 2026-12-02T20:08:57Z, 6.2 days before this story; under one cycle counts as one).
