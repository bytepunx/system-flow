---
id: I-0519
title: The close-out commits edits made while its tiers ran and records its pass at that commit
class: defect
status: open
count: 1
cost: 15m
first_reported: 2026-12-22T17:16:13Z
last_reported: 2026-12-22T17:16:13Z
updated: 2027-01-02T08:59:05Z
---

# I-0519 The close-out commits edits made while its tiers ran and records its pass at that commit

## Description
The close-out commits edits made while its tiers ran and records its pass at that commit

## Instances

### 2026-12-22T17:16:13Z
Story: S-1027.
S-1027: while the close-out job ran (verify tool, with a commit message), I edited flai/internal/storygit/sync.go, its test, and docs/users/flai.md in the worktree. The job's commit at its end (f456d2fa) took those edits too, and the verify record holds a passing verdict for that commit, though the tiers may have run before the edits. The next verify call answered "passed" from the record; only verify with fresh caught it, at the cost of another 14-minute run. The close-out should commit before its tiers run, or refuse to record a pass when the worktree changed during the run.

## Remediation

Story S-1147 remediates this issue, created from it at 2027-01-02T08:59:05Z.
