---
id: S-0981
type: story
nature: improvement
title: The assistant cannot fetch, pull, or check out a branch in another repository, so a stale clone has to be brought up to date by hand before it can commit a fix there
status: backlog
owner: alex
created: 2026-12-17T08:26:22Z
updated: 2026-12-17T08:26:47Z
transitions: []
tags: []
agent:
  harness: claude-code
  model: claude-opus-5-5
  config:
    effort: high
finalized:
  by: alex
  at: 2026-12-17T08:26:47Z
---
# S-0981 The assistant cannot fetch, pull, or check out a branch in another repository, so a stale clone has to be brought up to date by hand before it can commit a fix there

## Goal

This story remediates [I-0499](../../../design/issues/I-0499-the-assistant-cannot-fetch-pull-or-check-out-a-branch-in-another-repository-so.md), "The assistant cannot fetch, pull, or check out a branch in another repository, so a stale clone has to be brought up to date by hand before it can commit a fix there". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0499 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0499 is closed with `flai issue close I-0499 --reason` saying what fixed it

## Tasks

## Notes
