---
id: S-1237
type: story
nature: remediation
title: A container can point its worktree's git elsewhere with a link and a parent folder, past the check that guards the host
status: backlog
owner: alex
created: 2027-01-02T09:05:35Z
updated: 2027-01-02T09:05:35Z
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
      seconds: 18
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
# S-1237 A container can point its worktree's git elsewhere with a link and a parent folder, past the check that guards the host

## Goal

This story remediates [I-0644](../../../design/issues/I-0644-a-container-can-point-its-worktree-s-git-elsewhere-with-a-link-and-a-parent.md), "A container can point its worktree's git elsewhere with a link and a parent folder, past the check that guards the host". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0644 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0644 is closed with `flai issue close I-0644 --reason` saying what fixed it

## Tasks

## Notes
