---
id: I-0427
title: A story made from an issue that is still uncommitted in the main checkout cannot close it with flai issue close --commit, since its worktree has no copy of the issue file
class: efficiency
status: closed
count: 1
cost: 5m
first_reported: 2026-11-29T07:50:53Z
last_reported: 2026-11-29T07:50:53Z
updated: 2026-12-09T15:26:29Z
---

# I-0427 A story made from an issue that is still uncommitted in the main checkout cannot close it with flai issue close --commit, since its worktree has no copy of the issue file

## Description
A story made from an issue that is still uncommitted in the main checkout cannot close it with flai issue close --commit, since its worktree has no copy of the issue file

## Instances

### 2026-11-29T07:50:53Z
Story: S-0858.
S-0858 was made from I-0426, whose file was written in the main checkout and not yet committed (git status there shows it untracked). The story's worktree, branched from main, has no copy, so `flai issue close I-0426 --reason ... --commit` in the worktree failed with `I-0426 not found`, though the planner's T-3664 and the story's second criterion ask for that close. The agent closed it in the main checkout without --commit, leaving it for the acceptance to commit with main's other uncommitted design files (ADR-0248).

## Remediation

Story S-0911 remediates this issue, created from it at 2026-12-09T00:06:20Z.
Closed 2026-12-09T15:26:29Z: Fixed by S-0911 (ADR-0352): flai story start, flai stream open, and flai serve's container launch commit the main checkout's uncommitted issues folder on main before cutting a new branch for a story an issue there names as made from it, so the story's worktree has the issue and flai issue close --commit finds it there.
