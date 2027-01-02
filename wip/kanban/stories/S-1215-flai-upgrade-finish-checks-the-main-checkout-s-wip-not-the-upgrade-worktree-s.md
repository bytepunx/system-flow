---
id: S-1215
type: story
nature: remediation
title: flai upgrade finish checks the main checkout's wip, not the upgrade worktree's, so a broken wip/kanban/board.md passes
status: backlog
owner: alex
created: 2027-01-02T09:00:32Z
updated: 2027-01-02T09:00:32Z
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
# S-1215 flai upgrade finish checks the main checkout's wip, not the upgrade worktree's, so a broken wip/kanban/board.md passes

## Goal

This story remediates [I-0548](../../../design/issues/I-0548-flai-upgrade-finish-checks-the-main-checkout-s-wip-not-the-upgrade-worktree-s.md), "flai upgrade finish checks the main checkout's wip, not the upgrade worktree's, so a broken wip/kanban/board.md passes". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0548 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0548 is closed with `flai issue close I-0548 --reason` saying what fixed it

## Tasks

## Notes
