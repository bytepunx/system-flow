---
id: S-1229
type: story
nature: remediation
title: The Claude Code check and the formula check leave out the assistant and the merger, so a project with only their host actions on gets no permission-prompt check, and flai check passes a role step flai refuses to start
status: backlog
owner: alex
created: 2027-01-02T09:00:51Z
updated: 2027-01-02T09:00:51Z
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
# S-1229 The Claude Code check and the formula check leave out the assistant and the merger, so a project with only their host actions on gets no permission-prompt check, and flai check passes a role step flai refuses to start

## Goal

This story remediates [I-0628](../../../design/issues/I-0628-the-claude-code-check-and-the-formula-check-leave-out-the-assistant-and-the.md), "The Claude Code check and the formula check leave out the assistant and the merger, so a project with only their host actions on gets no permission-prompt check, and flai check passes a role step flai refuses to start". The issue recommends no solution yet: propose one from its instances before building it.

## Acceptance criteria
- [ ] The cause I-0628 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0628 is closed with `flai issue close I-0628 --reason` saying what fixed it

## Tasks

## Notes
