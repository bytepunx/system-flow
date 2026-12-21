---
id: I-0510
title: A template upgrade session cuts its branch from the main checkout's HEAD, not main, and fails on git's lock error when a branch named template-upgrade exists
class: defect
status: open
count: 1
cost: 30m
first_reported: 2026-12-20T22:23:56Z
last_reported: 2026-12-20T22:23:56Z
updated: 2026-12-20T22:23:56Z
---

# I-0510 A template upgrade session cuts its branch from the main checkout's HEAD, not main, and fails on git's lock error when a branch named template-upgrade exists

## Description
A template upgrade session cuts its branch from the main checkout's HEAD, not main, and fails on git's lock error when a branch named template-upgrade exists

## Instances

### 2026-12-20T22:23:56Z
The operator ran the dashboard's template upgrade on authstar with flai 1.135.1. It failed with git's own words: "cannot lock ref 'refs/heads/template-upgrade/v1.1.89': 'refs/heads/template-upgrade' exists". authstar's main checkout had been on a branch named template-upgrade since 2026-12-19, left over from an earlier replace-all upgrade made by hand. Two faults in flai/internal/upgrade/session.go. (1) The session takes `git rev-parse HEAD` as its start (line 382). flai upgrade session start's help says "main's head commit", so on a checkout that is on another branch, the session would build on that branch's commits, here a replace-all that removed the project's test scripts. (2) A branch named template-upgrade, or any other ref in the way of template-upgrade/v<to>, is not checked first, so the operator gets git's raw lock error. The session should refuse while the main checkout is not on main, and should name the branch in the way and what to do with it.

## Remediation
