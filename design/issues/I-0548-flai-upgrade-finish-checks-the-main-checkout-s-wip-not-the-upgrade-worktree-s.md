---
id: I-0548
title: flai upgrade finish checks the main checkout's wip, not the upgrade worktree's, so a broken wip/kanban/board.md passes
class: defect
status: open
count: 1
first_reported: 2026-12-25T05:14:38Z
last_reported: 2026-12-25T05:14:38Z
updated: 2027-01-02T09:00:32Z
---

# I-0548 flai upgrade finish checks the main checkout's wip, not the upgrade worktree's, so a broken wip/kanban/board.md passes

## Description
flai upgrade finish checks the main checkout's wip, not the upgrade worktree's, so a broken wip/kanban/board.md passes

## Instances

### 2026-12-25T05:14:38Z
Project: spotter.
Upgrading spotter to v1.1.92. flai check --strict run in .flai-cache/upgrade/worktree reports its wip findings under ../../../wip, the main checkout's folder. The worktree's own board.md, which the upgrade changes and lands, had ready: twice under wip_limits and an empty order:, and no finding named it, while the same kind of duplicate key in design/conventions/logging.md was an error. It also hid that wip_limits named validate, a state the project's workflow lacks: board.wip-state reported that only after the upgrade had landed. This is probably why flai check did not stop the finish in I-0542. Proposed fix: for an upgrade worktree, check the wip files the upgrade changes as they are in the worktree.

## Remediation

Story S-1215 remediates this issue, created from it at 2027-01-02T09:00:32Z.
