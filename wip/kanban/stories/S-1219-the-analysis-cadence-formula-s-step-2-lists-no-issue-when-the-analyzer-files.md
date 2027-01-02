---
id: S-1219
type: story
nature: remediation
title: The analysis-cadence formula's step 2 lists no issue when the analyzer files under its instance, since it reads the main checkout and flai writes those issues in the instance's worktree
status: backlog
owner: alex
created: 2027-01-02T09:00:38Z
updated: 2027-01-02T09:00:38Z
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
# S-1219 The analysis-cadence formula's step 2 lists no issue when the analyzer files under its instance, since it reads the main checkout and flai writes those issues in the instance's worktree

## Goal

This story remediates [I-0589](../../../design/issues/I-0589-the-analysis-cadence-formula-s-step-2-lists-no-issue-when-the-analyzer-files.md), "The analysis-cadence formula's step 2 lists no issue when the analyzer files under its instance, since it reads the main checkout and flai writes those issues in the instance's worktree". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0589 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0589 is closed with `flai issue close I-0589 --reason` saying what fixed it

## Tasks

## Notes
