---
id: S-1205
type: story
nature: improvement
title: The host's state is backed up, its agent credential rotated, and a half-made story start repaired only in a shell
status: backlog
owner: alex
created: 2027-01-02T09:00:18Z
updated: 2027-01-02T09:00:18Z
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
# S-1205 The host's state is backed up, its agent credential rotated, and a half-made story start repaired only in a shell

## Goal

This story remediates [I-0491](../../../design/issues/I-0491-the-host-s-state-is-backed-up-its-agent-credential-rotated-and-a-half-made.md), "The host's state is backed up, its agent credential rotated, and a half-made story start repaired only in a shell". The issue recommends this solution:

S-1043 settles the step of finishing a half-made story start, or opening a story's missing narrative or worktree: the host API's `stream.open` runs `flai stream open` in the main checkout for a story in progress or in review, under no host action. The item page of such a story whose narrative is missing draws it as **Open the narrative**. So do flai serve's close-out and rebase and resolve answers, and the other refusals of a story with no worktree. The issue stays open for backing up the host's state and changing the credential between the dashboard and the host, which still run only in a shell.

## Acceptance criteria
- [ ] The cause I-0491 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0491 is closed with `flai issue close I-0491 --reason` saying what fixed it

## Tasks

## Notes
