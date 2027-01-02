---
id: S-1222
type: story
nature: remediation
title: TestCommitCommitsWhatTheSendBackWroteAndLeavesTheRest fails under load when flai keeps its parsed items in a repository with no .gitignore
status: backlog
owner: alex
created: 2027-01-02T09:00:42Z
updated: 2027-01-02T09:00:42Z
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
# S-1222 TestCommitCommitsWhatTheSendBackWroteAndLeavesTheRest fails under load when flai keeps its parsed items in a repository with no .gitignore

## Goal

This story remediates [I-0604](../../../design/issues/I-0604-testcommitcommitswhatthesendbackwroteandleavestherest-fails-under-load-when.md), "TestCommitCommitsWhatTheSendBackWroteAndLeavesTheRest fails under load when flai keeps its parsed items in a repository with no .gitignore". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0604 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0604 is closed with `flai issue close I-0604 --reason` saying what fixed it

## Tasks

## Notes
