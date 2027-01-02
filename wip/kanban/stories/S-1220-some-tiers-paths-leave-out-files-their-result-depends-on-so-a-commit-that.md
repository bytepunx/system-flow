---
id: S-1220
type: story
nature: remediation
title: Some tiers' paths leave out files their result depends on, so a commit that changes only those reuses the tier
status: backlog
owner: alex
created: 2027-01-02T09:00:40Z
updated: 2027-01-02T09:00:40Z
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
# S-1220 Some tiers' paths leave out files their result depends on, so a commit that changes only those reuses the tier

## Goal

This story remediates [I-0596](../../../design/issues/I-0596-some-tiers-paths-leave-out-files-their-result-depends-on-so-a-commit-that.md), "Some tiers' paths leave out files their result depends on, so a commit that changes only those reuses the tier". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0596 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0596 is closed with `flai issue close I-0596 --reason` saying what fixed it

## Tasks

## Notes
