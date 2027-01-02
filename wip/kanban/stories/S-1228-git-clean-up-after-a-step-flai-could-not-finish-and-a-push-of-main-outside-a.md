---
id: S-1228
type: story
nature: improvement
title: Git clean-up after a step flai could not finish, and a push of main outside a publish, are done only in a shell
status: backlog
owner: alex
created: 2027-01-02T09:00:50Z
updated: 2027-01-02T09:00:50Z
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
# S-1228 Git clean-up after a step flai could not finish, and a push of main outside a publish, are done only in a shell

## Goal

This story remediates [I-0621](../../../design/issues/I-0621-git-clean-up-after-a-step-flai-could-not-finish-and-a-push-of-main-outside-a.md), "Git clean-up after a step flai could not finish, and a push of main outside a publish, are done only in a shell". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0621 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0621 is closed with `flai issue close I-0621 --reason` saying what fixed it

## Tasks

## Notes
