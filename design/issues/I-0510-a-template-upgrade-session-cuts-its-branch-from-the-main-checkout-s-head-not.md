---
id: I-0510
title: A template upgrade session cuts its branch from the main checkout's HEAD, not main, and fails on git's lock error when a branch named template-upgrade exists
class: defect
status: closed
count: 3
cost: 23m
first_reported: 2026-12-20T22:23:56Z
last_reported: 2026-12-21T10:18:17Z
updated: 2026-12-30T13:38:00Z
usage:
  strategic:
    - kind: analyzer
      seconds: 63
      estimated: true
      models:
        - model: claude-fable-5-2
          input: 9
          output: 5800
          cache_read: 662491
          cache_write: 27739
          cost: 0.8084
        - model: claude-haiku-5-5
          input: 26
          output: 8302
          cache_read: 1183320
          cache_write: 34193
          cost: 0.0658
---

# I-0510 A template upgrade session cuts its branch from the main checkout's HEAD, not main, and fails on git's lock error when a branch named template-upgrade exists

## Description
A template upgrade session cuts its branch from the main checkout's HEAD, not main, and fails on git's lock error when a branch named template-upgrade exists

## Instances

### 2026-12-20T22:23:56Z
The operator ran the dashboard's template upgrade on authstar with flai 1.135.1. It failed with git's own words: "cannot lock ref 'refs/heads/template-upgrade/v1.1.89': 'refs/heads/template-upgrade' exists". authstar's main checkout had been on a branch named template-upgrade since 2026-12-19, left over from an earlier replace-all upgrade made by hand. Two faults in flai/internal/upgrade/session.go. (1) The session takes `git rev-parse HEAD` as its start (line 382). flai upgrade session start's help says "main's head commit", so on a checkout that is on another branch, the session would build on that branch's commits, here a replace-all that removed the project's test scripts. (2) A branch named template-upgrade, or any other ref in the way of template-upgrade/v<to>, is not checked first, so the operator gets git's raw lock error. The session should refuse while the main checkout is not on main, and should name the branch in the way and what to do with it.

### 2026-12-21T07:55:10Z
Report: design/analysis/2026-12-21-all.md.
Confirmed in the code by the analysis of 2026-12-21: the session reads HEAD of the main checkout, whatever branch it is on, and cuts the upgrade's branch from it.

### 2026-12-21T10:18:17Z
Project: system-flow.
Happened again on authstar with flai 1.135.3: the operator started the dashboard's template upgrade to 1.1.90 and got git's raw lock error on refs/heads/template-upgrade/v1.1.90, because the main checkout is still on the branch template-upgrade left by a replace-all upgrade made by hand on 2026-12-19. 1.135.3 changes neither fault. flai offers no way out from the dashboard or a command: the operator has to commit the checkout's wip, put it back on main, carry the wip over, and rename the old branch in a shell. Renaming the old branch alone would hide the error and cut the upgrade from the replace-all commit, since the session starts at HEAD. Two story branches were also rebased onto the old branch and hold its replace-all commit, so an ordinary rebase onto main would carry it along and land it with the story.

## Impact
Read at e0ad3d9e6: flai/internal/upgrade/session.go line 382 runs `git rev-parse HEAD` in the project's root, the main checkout, and line 397 runs `git worktree add -q -b <branch> <worktree> <head>` with it. ADR-0398 has the branch made from main's head commit. I-0490's instance of 2026-12-20 records what followed in authstar: the main checkout on template-upgrade for a day, and S-0114 and S-0120 sent back.

## Remediation

Found by the analysis in [2026-12-21-all.md](../analysis/2026-12-21-all.md).

Story S-1095 remediates this issue, created from it at 2026-12-30T12:32:59Z.
Closed 2026-12-30T13:38:00Z: Fixed by S-1095 (ADR-0418). A template upgrade no longer takes the branch checked out in the main checkout as main. `flai upgrade start` refuses a main checkout that is off the project's main branch, naming the branch checked out, main, and the way back, so a session's branch is always cut from main's head. It also refuses a branch in the way of `template-upgrade/v<to>`, such as one named `template-upgrade`, and gives the `git branch -m` that clears it, in place of git's lock error; one refusal names both faults when both hold. `flai upgrade finish` refuses off main too, with the session left open, so an upgrade lands on no other branch. The runbook docs/operators/runbooks/migrate.md has the steps back to main in order. Two things stay open in I-0490, which S-1096 remediates: the dashboard has no way to put a main checkout back on main, and an acceptance or a sync still takes the branch checked out as main.
