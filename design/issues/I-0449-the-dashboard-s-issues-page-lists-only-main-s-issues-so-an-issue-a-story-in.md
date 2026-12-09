---
id: I-0449
title: The dashboard's issues page lists only main's issues, so an issue a story in progress recorded on its branch is invisible there until the story is accepted
class: defect
status: closed
count: 1
cost: 10m
first_reported: 2026-12-07T23:42:24Z
last_reported: 2026-12-07T23:42:24Z
updated: 2026-12-09T03:49:05Z
---

# I-0449 The dashboard's issues page lists only main's issues, so an issue a story in progress recorded on its branch is invisible there until the story is accepted

## Description
The dashboard's issues page lists only main's issues, so an issue a story in progress recorded on its branch is invisible there until the story is accepted

## Instances

### 2026-12-07T23:42:24Z
authstar, 2026-12-07 (flai 1.115.15, 11a663af0). agent-S-0092 recorded I-0083 with flai issue new --commit, which writes it in the story's worktree and commits it on story/S-0092 (b3e941a6), as designed: a story's issues stay on its branch until acceptance. I-0083 is a harness defect that makes every second golden-path run in a namespace fail, so every story whose head moves after its first passing run goes through a fail, send-back, teardown, and redeploy cycle. The operator went to the issues page to act on it and could not find it. flaiover's /api/issues calls issue.list without story unless asked with ?story=S-nnnn, and only lib/components/Review.svelte asks that way, so the issues page reads main alone. flai issue list --story S-0092 does list I-0083 (and I-0079) from the worktree. The operator also cannot make I-0083 into a story from main before S-0092 is accepted, and recording it again on main would take a new number and duplicate it at the merge. Expected: the issues page also lists the issues open stories recorded on their branches, marked with the story and its state ('recorded by S-0092, in progress, on its branch until accepted'), and, if possible, lets the operator make a story from one before the recording story is accepted.

## Remediation

Story S-0900 remediates this issue, created from it at 2026-12-09T00:06:10Z.
Closed 2026-12-09T03:49:05Z: S-0900: flai issue list --open-stories lists main's issues, then the open issues each story in progress or in review recorded on its branch, each with recorded_by naming the story and its state; the host method issue.list passes it as open_stories, and the Issues page asks with it and lists those issues below the summary table, each with its story linked and its state. TestIssueListOpenStories, TestIssueListWithOpenStories, and IssueStories.svelte.test.ts reproduce the instance. A story is made from a branch issue once its recording story is accepted: making one before is I-0456 (TH-1397).
