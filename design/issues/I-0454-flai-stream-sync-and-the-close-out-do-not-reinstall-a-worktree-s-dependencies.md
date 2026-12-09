---
id: I-0454
title: flai stream sync and the close-out do not reinstall a worktree's dependencies when a synced commit changes a package.json or lockfile, so a story fails another project's tier on a dependency it never touched
class: efficiency
status: open
count: 1
cost: 5m
first_reported: 2026-12-08T23:37:57Z
last_reported: 2026-12-08T23:37:57Z
updated: 2026-12-09T00:06:23Z
---

# I-0454 flai stream sync and the close-out do not reinstall a worktree's dependencies when a synced commit changes a package.json or lockfile, so a story fails another project's tier on a dependency it never touched

## Description
flai stream sync and the close-out do not reinstall a worktree's dependencies when a synced commit changes a package.json or lockfile, so a story fails another project's tier on a dependency it never touched

## Instances

### 2026-12-08T23:37:57Z
authstar, first recorded there as its I-0090 on story/S-0092 at 2026-12-08T08:37:54Z, filed here because sync and the close-out are flai's. S-0092's close-out at f783704a stopped at the keep tier with tsc errors in keep/src/lib/pg-pool.ts (TS7016: no declaration file for 'pg', and more). S-0101, accepted while S-0092 waited, added @types/pg and pg ^8.23.1 to keep/package.json. The sync brought those in, but the worktree's keep/node_modules still held pg 8.22.0 and no @types/pg from its install of 2026-12-07. Running scripts/install.sh in the worktree fixed it. Neither flai stream sync nor the close-out reinstalls when a synced commit changes a package.json or lockfile, so a story that touches no npm project can fail on another's dependency change.

## Remediation

Story S-0914 remediates this issue, created from it at 2026-12-09T00:06:23Z.
