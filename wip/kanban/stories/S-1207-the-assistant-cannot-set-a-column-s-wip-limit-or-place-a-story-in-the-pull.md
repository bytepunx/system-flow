---
id: S-1207
type: story
nature: improvement
title: The assistant cannot set a column's WIP limit or place a story in the pull order by hand, even when the operator asks it to
status: backlog
owner: alex
created: 2027-01-02T09:00:21Z
updated: 2027-01-02T09:00:21Z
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
# S-1207 The assistant cannot set a column's WIP limit or place a story in the pull order by hand, even when the operator asks it to

## Goal

This story remediates [I-0502](../../../design/issues/I-0502-the-assistant-cannot-set-a-column-s-wip-limit-or-place-a-story-in-the-pull.md), "The assistant cannot set a column's WIP limit or place a story in the pull order by hand, even when the operator asks it to". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0502 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0502 is closed with `flai issue close I-0502 --reason` saying what fixed it

## Tasks

## Notes
