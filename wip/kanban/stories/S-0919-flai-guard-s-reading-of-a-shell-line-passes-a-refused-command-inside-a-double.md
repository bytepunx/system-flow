---
id: S-0919
type: story
nature: improvement
title: flai guard's reading of a shell line passes a refused command inside a double-quoted substitution, behind a backslash or a variable, piped into a shell, or beside a -h given as a flag's value
status: backlog
owner: alex
created: 2026-12-09T00:06:30Z
updated: 2026-12-09T00:06:30Z
transitions: []
tags: []
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
usage:
  source: sum
  seconds: 0
  models: []
  strategic:
    - kind: analyzer
      seconds: 106
      estimated: true
      models:
        - model: claude-fable-5-2
          input: 8
          output: 7072
          cache_read: 799263
          cache_write: 38597
          cost: 1.0604
        - model: claude-haiku-5-5
          input: 34
          output: 14894
          cache_read: 2105039
          cache_write: 49846
          cost: 0.1326
draft: true
---
# S-0919 flai guard's reading of a shell line passes a refused command inside a double-quoted substitution, behind a backslash or a variable, piped into a shell, or beside a -h given as a flag's value

## Goal

This story remediates [I-0442](../../../design/issues/I-0442-flai-guard-s-reading-of-a-shell-line-passes-a-refused-command-inside-a-double.md), "flai guard's reading of a shell line passes a refused command inside a double-quoted substitution, behind a backslash or a variable, piped into a shell, or beside a -h given as a flag's value", which the analysis in [2026-12-02-all.md](../../../design/analysis/2026-12-02-all.md) found. The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0442 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0442 is closed with `flai issue close I-0442 --reason` saying what fixed it

## Tasks

## Notes

The analyzer found I-0442: the analysis the goal links gives its evidence.

Strategic usage carried over from I-0442: analyzer 1m46s, 1.1930 USD.
