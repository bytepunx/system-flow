---
id: S-1223
type: story
nature: remediation
title: flai upgrade finish's refusal lists the warnings --strict passes over first and cuts the list, so the finding that fails is never shown
status: backlog
owner: alex
created: 2027-01-02T09:00:44Z
updated: 2027-01-02T09:00:44Z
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
# S-1223 flai upgrade finish's refusal lists the warnings --strict passes over first and cuts the list, so the finding that fails is never shown

## Goal

This story remediates [I-0610](../../../design/issues/I-0610-flai-upgrade-finish-s-refusal-lists-the-warnings-strict-passes-over-first-and.md), "flai upgrade finish's refusal lists the warnings --strict passes over first and cuts the list, so the finding that fails is never shown". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0610 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0610 is closed with `flai issue close I-0610 --reason` saying what fixed it

## Tasks

## Notes
