---
id: S-1213
type: story
nature: remediation
title: Restoring a block of a template upgrade writes the project's lines beside the template lines they replaced, and the file can then be approved and landed
status: backlog
owner: alex
created: 2027-01-02T09:00:30Z
updated: 2027-01-02T09:00:30Z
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
# S-1213 Restoring a block of a template upgrade writes the project's lines beside the template lines they replaced, and the file can then be approved and landed

## Goal

This story remediates [I-0546](../../../design/issues/I-0546-restoring-a-block-of-a-template-upgrade-writes-the-project-s-lines-beside-the.md), "Restoring a block of a template upgrade writes the project's lines beside the template lines they replaced, and the file can then be approved and landed". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0546 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0546 is closed with `flai issue close I-0546 --reason` saying what fixed it

## Tasks

## Notes
