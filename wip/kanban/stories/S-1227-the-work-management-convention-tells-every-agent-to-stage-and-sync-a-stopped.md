---
id: S-1227
type: story
nature: remediation
title: The work-management convention tells every agent to stage and sync a stopped rebase itself, which an agent in a container cannot do
status: backlog
owner: alex
created: 2027-01-02T09:00:49Z
updated: 2027-01-02T09:00:49Z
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
# S-1227 The work-management convention tells every agent to stage and sync a stopped rebase itself, which an agent in a container cannot do

## Goal

This story remediates [I-0620](../../../design/issues/I-0620-the-work-management-convention-tells-every-agent-to-stage-and-sync-a-stopped.md), "The work-management convention tells every agent to stage and sync a stopped rebase itself, which an agent in a container cannot do". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0620 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0620 is closed with `flai issue close I-0620 --reason` saying what fixed it

## Tasks

## Notes
