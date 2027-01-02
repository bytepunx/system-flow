---
id: S-1231
type: story
nature: remediation
title: flai guard takes a flag for given when it is another flag's value, so a role with no publish permission may publish with flai release --pending --deliver --evaluate
status: backlog
owner: alex
created: 2027-01-02T09:00:54Z
updated: 2027-01-02T09:00:54Z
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
# S-1231 flai guard takes a flag for given when it is another flag's value, so a role with no publish permission may publish with flai release --pending --deliver --evaluate

## Goal

This story remediates [I-0630](../../../design/issues/I-0630-flai-guard-takes-a-flag-for-given-when-it-is-another-flag-s-value-so-a-role.md), "flai guard takes a flag for given when it is another flag's value, so a role with no publish permission may publish with flai release --pending --deliver --evaluate". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0630 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0630 is closed with `flai issue close I-0630 --reason` saying what fixed it

## Tasks

## Notes
