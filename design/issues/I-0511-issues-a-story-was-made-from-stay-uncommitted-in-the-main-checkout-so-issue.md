---
id: I-0511
title: Issues a story was made from stay uncommitted in the main checkout, so issue_close from the story's worktree cannot find them
class: efficiency
status: open
count: 1
cost: 5m
first_reported: 2026-12-20T22:45:29Z
last_reported: 2026-12-20T22:45:29Z
updated: 2026-12-20T22:45:29Z
---

# I-0511 Issues a story was made from stay uncommitted in the main checkout, so issue_close from the story's worktree cannot find them

## Description
Issues a story was made from stay uncommitted in the main checkout, so issue_close from the story's worktree cannot find them

## Instances

### 2026-12-20T22:45:29Z
Story: S-1024.
S-1024 was made to remediate I-0508 and I-0509, which were left untracked in the main checkout (git status ?? on both) when flai story start cut story/S-1024, so the branch lacked them. issue_close with commit from the worktree refused both ("not found in S-1024's worktree ... run flai stream sync first"), and a sync cannot bring a file main never committed. The agent copied the two files into the worktree and closed them there. ADR-0352 says story start commits such issue files on main first when an issue names the story as made from it; these two apparently did not name S-1024 that way, or the commit did not run.

## Remediation
