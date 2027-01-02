---
id: I-0547
title: flai upgrade finish refuses to land over findings main already has, which the upgrade did not cause
class: defect
status: open
count: 3
first_reported: 2026-12-25T05:14:38Z
last_reported: 2026-12-30T13:51:50Z
updated: 2027-01-02T09:00:31Z
---

# I-0547 flai upgrade finish refuses to land over findings main already has, which the upgrade did not cause

## Description
flai upgrade finish refuses to land over findings main already has, which the upgrade did not cause

## Instances

### 2026-12-25T05:14:38Z
Project: spotter.
Upgrading spotter to v1.1.92. Once the two errors the upgrade caused were fixed, finish still refused on 0 errors and 17 warnings. Ten of them, issues.no-story on I-0002, I-0003, I-0004, I-0007, I-0011, I-0013, I-0015, I-0017, I-0024 and I-0025, failed --strict, and all ten were on main before the upgrade. The refusal says to fix the findings in the worktree, though the remedy is a story per issue in the main checkout, and it lists the first ten findings only, mostly wip.after-hub and wip.overlap warnings that --strict passes over. The upgrade landed after the operator had stories made for the issues. Proposed fix: compare with main's findings and refuse only on those the upgrade adds, as a story's close-out scopes its check, and list first the findings that fail.

### 2026-12-30T12:12:11Z
Project: broadkeep.
Upgrading 1.1.92 to 1.1.105, after the upgrade's own error was fixed, finish still fails strict check on an issues.no-story warning for an issue opened days before the upgrade. Main fails it the same way, so the upgrade cannot land until the operator turns that issue into a story or closes it.

### 2026-12-30T13:51:50Z
Project: authstar.
A fully approved upgrade session's finish was refused on one issues.no-story warning that main has too: an issue resolved outside the repository whose closing never reached main because its story was cancelled. Nothing in the upgrade caused it.

## Remediation

Story S-1214 remediates this issue, created from it at 2027-01-02T09:00:31Z.
