---
id: I-0499
title: The assistant cannot fetch, pull, or check out a branch in another repository, so a stale clone has to be brought up to date by hand before it can commit a fix there
class: efficiency
status: closed
count: 2
first_reported: 2026-12-17T04:16:56Z
last_reported: 2026-12-17T04:57:43Z
updated: 2026-12-17T11:11:37Z
---

# I-0499 The assistant cannot fetch, pull, or check out a branch in another repository, so a stale clone has to be brought up to date by hand before it can commit a fix there

## Description
The assistant cannot fetch, pull, or check out a branch in another repository, so a stale clone has to be brought up to date by hand before it can commit a fix there

## Instances

### 2026-12-17T04:16:56Z
Project: authstar.
The operator asked the assistant to land an upstream library fix that a story had prepared as a patch. The host's clone of that library was behind its remote by a release and on an old feature branch. flai guard lets the assistant run only git's reads plus add, commit, tag, remote add, and push, so it could not fetch the remote or switch the clone to the released tag or main. The operator has to fetch and check out the right branch in a shell before the assistant can apply the patch, commit, and push.

### 2026-12-17T04:57:43Z
Project: authstar.
The operator asked the assistant to make and release an upstream npm package fix that a story is blocked on. The only clone of that package on the host is several releases behind and on a feature branch; flai guard refused git fetch and git ls-remote, so the assistant could not bring the clone to the released tag to commit, tag, and push the fix there. The operator has to fetch, check out main, and fast-forward the clone by hand before the assistant can go on.

## Remediation

Story S-0981 remediates this issue, created from it at 2026-12-17T08:26:22Z.
Closed 2026-12-17T11:11:37Z: S-0981 fixed it (ADR-0388): under commit_repos the assistant may now bring another repository's clone up to date with git -C <folder> fetch, ls-remote, switch, checkout -b or --detach, merge --ff-only, and pull --ff-only, and flai guard refuses every form that forces, prunes, discards local changes, resets a branch, or runs in this project's checkouts
