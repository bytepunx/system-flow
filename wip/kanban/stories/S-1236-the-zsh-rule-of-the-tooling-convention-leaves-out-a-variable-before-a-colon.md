---
id: S-1236
type: story
nature: improvement
title: The zsh rule of the tooling convention leaves out a variable before a colon, which zsh changes even inside double quotes
status: backlog
owner: alex
created: 2027-01-02T09:05:34Z
updated: 2027-01-02T09:05:34Z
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
usage:
  source: sum
  seconds: 0
  models: []
  strategic:
    - kind: orchestrator
      seconds: 19
      estimated: true
      models:
        - model: claude-opus-5-6
          input: 1
          output: 17
          cache_read: 92725
          cache_write: 8022
          cost: 0.1288
draft: true
---
# S-1236 The zsh rule of the tooling convention leaves out a variable before a colon, which zsh changes even inside double quotes

## Goal

This story remediates [I-0643](../../../design/issues/I-0643-the-zsh-rule-of-the-tooling-convention-leaves-out-a-variable-before-a-colon.md), "The zsh rule of the tooling convention leaves out a variable before a colon, which zsh changes even inside double quotes". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0643 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0643 is closed with `flai issue close I-0643 --reason` saying what fixed it

## Tasks

## Notes
