---
id: S-1218
type: story
nature: improvement
title: A flai-actions block in text that flai quotes into its own thread entry is read back as the entry's actions, so a move's reason written by someone else can put a button in front of the operator
status: backlog
owner: alex
created: 2027-01-02T09:00:36Z
updated: 2027-01-02T09:00:36Z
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
---
# S-1218 A flai-actions block in text that flai quotes into its own thread entry is read back as the entry's actions, so a move's reason written by someone else can put a button in front of the operator

## Goal

This story remediates [I-0588](../../../design/issues/I-0588-a-flai-actions-block-in-text-that-flai-quotes-into-its-own-thread-entry-is-read.md), "A flai-actions block in text that flai quotes into its own thread entry is read back as the entry's actions, so a move's reason written by someone else can put a button in front of the operator", which the analysis in [2026-12-30-all.md](../../../design/analysis/2026-12-30-all.md) found. The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0588 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0588 is closed with `flai issue close I-0588 --reason` saying what fixed it

## Tasks

## Notes

The analyzer found I-0588: the analysis the goal links gives its evidence.
