---
id: I-0542
title: A template upgrade's merge of main commits conflict markers into wip/kanban/board.md, and only a shell commit lands the resolution
class: defect
status: open
count: 1
first_reported: 2026-12-25T01:05:50Z
last_reported: 2026-12-25T01:05:50Z
updated: 2027-01-02T09:00:27Z
---

# I-0542 A template upgrade's merge of main commits conflict markers into wip/kanban/board.md, and only a shell commit lands the resolution

## Description
A template upgrade's merge of main commits conflict markers into wip/kanban/board.md, and only a shell commit lands the resolution

## Instances

### 2026-12-25T01:05:50Z
Project: broadkeep.
Finishing the v1.1.92 upgrade, the merge of main into the upgrade branch committed git conflict markers into the board's wip_limits: the template's default limits on one side, the project's raised limits on the other. flai check did not stop the finish. The assistant resolved the file from the shell, keeping the project's limits and the template's new validate limit, but cannot commit in the project, so the operator has to commit the board by hand.

## Remediation

Story S-1211 remediates this issue, created from it at 2027-01-02T09:00:27Z.
