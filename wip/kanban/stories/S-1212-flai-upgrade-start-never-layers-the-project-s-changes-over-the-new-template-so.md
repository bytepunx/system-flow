---
id: S-1212
type: story
nature: remediation
title: flai upgrade start never layers the project's changes over the new template, so every project edit in a conflicting file is dropped
status: backlog
owner: alex
created: 2027-01-02T09:00:28Z
updated: 2027-01-02T09:00:28Z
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
# S-1212 flai upgrade start never layers the project's changes over the new template, so every project edit in a conflicting file is dropped

## Goal

This story remediates [I-0545](../../../design/issues/I-0545-flai-upgrade-start-never-layers-the-project-s-changes-over-the-new-template-so.md), "flai upgrade start never layers the project's changes over the new template, so every project edit in a conflicting file is dropped". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0545 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0545 is closed with `flai issue close I-0545 --reason` saying what fixed it

## Tasks

## Notes
