---
id: I-0485
title: The dashboard's own image, tag, port, and address are changed only in a shell, with flai config set
class: efficiency
status: open
count: 1
first_reported: 2026-12-16T16:26:26Z
last_reported: 2026-12-16T16:26:26Z
updated: 2027-01-02T09:00:11Z
---

# I-0485 The dashboard's own image, tag, port, and address are changed only in a shell, with flai config set

## Description
The dashboard's own image, tag, port, and address are changed only in a shell, with flai config set

## Instances

### 2026-12-16T16:26:26Z
Story: S-0977.
dashboard.image, dashboard.tag, dashboard.port, dashboard.bind, and dashboard.no_restart on the host are set with flai config set, or the flags of flai dashboard. The Host page upgrades and restarts the dashboard but shows none of them as a setting. ADR-0117 keeps dashboard.tag as a way to pin a release and gives no reason for it to be set in a shell. Found while listing what the operator still does in a shell (ADR-0385); the cost of one occurrence was not measured.

## Remediation

Story S-1200 remediates this issue, created from it at 2027-01-02T09:00:11Z.
