---
id: I-0483
title: A budget or login hold is cleared early only in a shell, with flai serve budget clear
class: efficiency
status: open
count: 1
first_reported: 2026-12-16T16:26:25Z
last_reported: 2026-12-16T16:26:25Z
updated: 2026-12-16T16:26:25Z
---

# I-0483 A budget or login hold is cleared early only in a shell, with flai serve budget clear

## Description
A budget or login hold is cleared early only in a shell, with flai serve budget clear

## Instances

### 2026-12-16T16:26:25Z
Story: S-0977.
The dashboard's banner shows each hold and prints flai serve budget clear <key> for the operator to run on the host (flaiover/src/lib/components/BudgetBanner.svelte). ADR-0290 keeps agents from clearing one; no document says why the operator has no button. Found while listing what the operator still does in a shell (ADR-0385); the cost of one occurrence was not measured.

## Remediation
