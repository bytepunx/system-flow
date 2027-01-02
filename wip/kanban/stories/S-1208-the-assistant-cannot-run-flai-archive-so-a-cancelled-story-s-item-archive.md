---
id: S-1208
type: story
nature: improvement
title: The assistant cannot run flai archive, so a cancelled story's item.archive warning that blocks a template upgrade's finish goes back to the operator's shell
status: backlog
owner: alex
created: 2027-01-02T09:00:23Z
updated: 2027-01-02T09:00:23Z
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
# S-1208 The assistant cannot run flai archive, so a cancelled story's item.archive warning that blocks a template upgrade's finish goes back to the operator's shell

## Goal

This story remediates [I-0516](../../../design/issues/I-0516-the-assistant-cannot-run-flai-archive-so-a-cancelled-story-s-item-archive.md), "The assistant cannot run flai archive, so a cancelled story's item.archive warning that blocks a template upgrade's finish goes back to the operator's shell". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0516 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0516 is closed with `flai issue close I-0516 --reason` saying what fixed it

## Tasks

## Notes
