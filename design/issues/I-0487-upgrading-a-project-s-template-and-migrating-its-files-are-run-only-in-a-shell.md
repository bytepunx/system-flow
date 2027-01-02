---
id: I-0487
title: Upgrading a project's template and migrating its files are run only in a shell
class: efficiency
status: open
count: 3
first_reported: 2026-12-16T16:26:26Z
last_reported: 2026-12-30T12:12:10Z
updated: 2027-01-02T09:00:14Z
---

# I-0487 Upgrading a project's template and migrating its files are run only in a shell

## Description
Upgrading a project's template and migrating its files are run only in a shell

## Instances

### 2026-12-16T16:26:26Z
Story: S-0977.
flai upgrade applies a newer template, and flai migrate ids, flai migrate settings, and flai serve checks move and clear --host-wide move a project's older files and settings to the current form. Each shows its changes and asks first, in a terminal. No page says that a newer template is out, shows what it would change, or applies it. Found while listing what the operator still does in a shell (ADR-0385); the cost of one occurrence was not measured.

### 2026-12-19T06:28:04Z
Project: authstar.
The operator asked the assistant to upgrade this project to the newest template with flai upgrade, keeping the project's own additions to the template. The guard refused flai upgrade, even with --dry-run, because the assistant's role file lists no such call. The operator has to run flai upgrade in a terminal on a clean tree and settle each conflict there.

### 2026-12-30T12:12:10Z
Project: broadkeep.
The operator asked the assistant to resolve a stuck template upgrade (1.1.92 to 1.1.105). The assistant could fix the file that failed the check, but its role cannot run flai upgrade status, approve, or finish, so the operator has to approve the fixed file and land the upgrade from a shell.

## Remediation

S-1040 settles the step of moving or clearing a host-wide checks list: the host API's `settings.checks_move` and `settings.checks_clear` do what `flai serve checks move` and `flai serve checks clear --host-wide` do, under the `settings` host action on for every project, and flai serve's thread on the list and the Features settings page draw them as **Move the checks** and **Clear the checks**. The issue stays open for `flai upgrade`, which applies a newer template, and `flai migrate`, which still run only in a shell.

Story S-1202 remediates this issue, created from it at 2027-01-02T09:00:14Z.
