---
id: S-1238
type: story
nature: improvement
title: The orchestrator opens a thread for each small gap it finds, though its role file lets it record an issue
status: backlog
owner: alex
created: 2027-01-02T09:06:01Z
updated: 2027-01-02T09:06:01Z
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
# S-1238 The orchestrator opens a thread for each small gap it finds, though its role file lets it record an issue

## Goal

This story remediates [I-0653](../../../design/issues/I-0653-the-orchestrator-opens-a-thread-for-each-small-gap-it-finds-though-its-role.md), "The orchestrator opens a thread for each small gap it finds, though its role file lets it record an issue". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0653 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0653 is closed with `flai issue close I-0653 --reason` saying what fixed it

## Tasks

## Notes
