---
id: I-0493
title: The gateway checks are run and scheduled only in a shell, with flai test gateway and the host's own scheduler
class: efficiency
status: open
count: 1
first_reported: 2026-12-16T16:26:28Z
last_reported: 2026-12-16T16:26:28Z
updated: 2026-12-17T08:26:27Z
---

# I-0493 The gateway checks are run and scheduled only in a shell, with flai test gateway and the host's own scheduler

## Description
The gateway checks are run and scheduled only in a shell, with flai test gateway and the host's own scheduler

## Instances

### 2026-12-16T16:26:28Z
Story: S-0977.
The gateway tier is manual because it spends on a key. docs/operators/index.md gives a cron line and a systemd user timer to write by hand, since flai keeps no schedule for it, and no page runs a manual tier. The dashboard schedules the planner, the analyzer, the curator, and formulas, which spend too. Found while listing what the operator still does in a shell (ADR-0385); the cost of one occurrence was not measured.

## Remediation

Story S-0985 remediates this issue, created from it at 2026-12-17T08:26:27Z.
