---
id: I-0511
title: Issues a story was made from stay uncommitted in the main checkout, so issue_close from the story's worktree cannot find them
class: efficiency
status: open
count: 2
cost: 5m
first_reported: 2026-12-20T22:45:29Z
last_reported: 2026-12-21T07:50:47Z
updated: 2027-01-02T08:59:13Z
---

# I-0511 Issues a story was made from stay uncommitted in the main checkout, so issue_close from the story's worktree cannot find them

## Description
Issues a story was made from stay uncommitted in the main checkout, so issue_close from the story's worktree cannot find them

## Instances

### 2026-12-20T22:45:29Z
Story: S-1024.
S-1024 was made to remediate I-0508 and I-0509, which were left untracked in the main checkout (git status ?? on both) when flai story start cut story/S-1024, so the branch lacked them. issue_close with commit from the worktree refused both ("not found in S-1024's worktree ... run flai stream sync first"), and a sync cannot bring a file main never committed. The agent copied the two files into the worktree and closed them there. ADR-0352 says story start commits such issue files on main first when an issue names the story as made from it; these two apparently did not name S-1024 that way, or the commit did not run.

### 2026-12-21T07:50:47Z
Story: S-1024.
The workaround recorded above, copying the two uncommitted issue files into the worktree and closing them there, got S-1024 sent back from acceptance (TH-1562). The acceptance first committed the main checkout's open copies on main (972bdb32d), so main and the branch each added the same files, and the rebase stopped: an issue merge needs the file's base version, and a file both sides added has none (git show :1: failed). The agent took the branch's closed copies, which held all of main's text, and regenerated summary.md with flai issue summary. Committing the issue files on main before the branch is cut avoids both; so would an issue merge that treats a missing base as empty.

## Remediation

Story S-1155 remediates this issue, created from it at 2027-01-02T08:59:13Z.
