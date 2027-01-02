---
id: S-1202
type: story
nature: improvement
title: Upgrading a project's template and migrating its files are run only in a shell
status: backlog
owner: alex
created: 2027-01-02T09:00:14Z
updated: 2027-01-02T09:00:14Z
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
# S-1202 Upgrading a project's template and migrating its files are run only in a shell

## Goal

This story remediates [I-0487](../../../design/issues/I-0487-upgrading-a-project-s-template-and-migrating-its-files-are-run-only-in-a-shell.md), "Upgrading a project's template and migrating its files are run only in a shell". The issue recommends this solution:

S-1040 settles the step of moving or clearing a host-wide checks list: the host API's `settings.checks_move` and `settings.checks_clear` do what `flai serve checks move` and `flai serve checks clear --host-wide` do, under the `settings` host action on for every project, and flai serve's thread on the list and the Features settings page draw them as **Move the checks** and **Clear the checks**. The issue stays open for `flai upgrade`, which applies a newer template, and `flai migrate`, which still run only in a shell.

## Acceptance criteria
- [ ] The cause I-0487 describes no longer occurs, with a test that reproduces it where one fits
- [ ] I-0487 is closed with `flai issue close I-0487 --reason` saying what fixed it

## Tasks

## Notes
