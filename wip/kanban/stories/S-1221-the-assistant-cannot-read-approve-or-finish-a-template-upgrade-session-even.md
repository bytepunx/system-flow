---
id: S-1221
type: story
nature: improvement
title: The assistant cannot read, approve, or finish a template upgrade session, even when the operator asks it to resolve one
status: backlog
owner: alex
created: 2027-01-02T09:00:41Z
updated: 2027-01-02T09:00:41Z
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
# S-1221 The assistant cannot read, approve, or finish a template upgrade session, even when the operator asks it to resolve one

## Goal

This story remediates [I-0602](../../../design/issues/I-0602-the-assistant-cannot-read-approve-or-finish-a-template-upgrade-session-even.md), "The assistant cannot read, approve, or finish a template upgrade session, even when the operator asks it to resolve one". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0602 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0602 is closed with `flai issue close I-0602 --reason` saying what fixed it

## Tasks

## Notes
