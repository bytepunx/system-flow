---
id: S-1224
type: story
nature: improvement
title: The assistant cannot run flai issue story, so an issues.no-story warning that blocks a template upgrade's finish goes back to the operator's shell
status: backlog
owner: alex
created: 2027-01-02T09:00:45Z
updated: 2027-01-02T09:00:45Z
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
# S-1224 The assistant cannot run flai issue story, so an issues.no-story warning that blocks a template upgrade's finish goes back to the operator's shell

## Goal

This story remediates [I-0611](../../../design/issues/I-0611-the-assistant-cannot-run-flai-issue-story-so-an-issues-no-story-warning-that.md), "The assistant cannot run flai issue story, so an issues.no-story warning that blocks a template upgrade's finish goes back to the operator's shell". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0611 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0611 is closed with `flai issue close I-0611 --reason` saying what fixed it

## Tasks

## Notes
