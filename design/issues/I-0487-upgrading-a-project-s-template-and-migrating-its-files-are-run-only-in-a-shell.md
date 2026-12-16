---
id: I-0487
title: Upgrading a project's template and migrating its files are run only in a shell
class: efficiency
status: open
count: 1
first_reported: 2026-12-16T16:26:26Z
last_reported: 2026-12-16T16:26:26Z
updated: 2026-12-16T16:26:26Z
---

# I-0487 Upgrading a project's template and migrating its files are run only in a shell

## Description
Upgrading a project's template and migrating its files are run only in a shell

## Instances

### 2026-12-16T16:26:26Z
Story: S-0977.
flai upgrade applies a newer template, and flai migrate ids, flai migrate settings, and flai serve checks move and clear --host-wide move a project's older files and settings to the current form. Each shows its changes and asks first, in a terminal. No page says that a newer template is out, shows what it would change, or applies it. Found while listing what the operator still does in a shell (ADR-0385); the cost of one occurrence was not measured.

## Remediation
