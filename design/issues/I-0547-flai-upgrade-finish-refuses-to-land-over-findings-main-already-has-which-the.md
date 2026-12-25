---
id: I-0547
title: flai upgrade finish refuses to land over findings main already has, which the upgrade did not cause
class: defect
status: open
count: 1
first_reported: 2026-12-25T05:14:38Z
last_reported: 2026-12-25T05:14:38Z
updated: 2026-12-25T05:14:38Z
---

# I-0547 flai upgrade finish refuses to land over findings main already has, which the upgrade did not cause

## Description
flai upgrade finish refuses to land over findings main already has, which the upgrade did not cause

## Instances

### 2026-12-25T05:14:38Z
Project: spotter.
Upgrading spotter to v1.1.92. Once the two errors the upgrade caused were fixed, finish still refused on 0 errors and 17 warnings. Ten of them, issues.no-story on I-0002, I-0003, I-0004, I-0007, I-0011, I-0013, I-0015, I-0017, I-0024 and I-0025, failed --strict, and all ten were on main before the upgrade. The refusal says to fix the findings in the worktree, though the remedy is a story per issue in the main checkout, and it lists the first ten findings only, mostly wip.after-hub and wip.overlap warnings that --strict passes over. The upgrade landed after the operator had stories made for the issues. Proposed fix: compare with main's findings and refuse only on those the upgrade adds, as a story's close-out scopes its check, and list first the findings that fail.

## Remediation
