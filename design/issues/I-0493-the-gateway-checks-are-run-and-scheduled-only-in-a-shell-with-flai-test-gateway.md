---
id: I-0493
title: The gateway checks are run and scheduled only in a shell, with flai test gateway and the host's own scheduler
class: efficiency
status: closed
count: 1
first_reported: 2026-12-16T16:26:28Z
last_reported: 2026-12-16T16:26:28Z
updated: 2026-12-17T14:46:26Z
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
Closed 2026-12-17T14:46:26Z: S-0985 (ADR-0391): a manual tier's schedule is the manifest's test_schedules entry, set with flai config set or from the dashboard; flai serve runs a due tier while the manual-tests host action is on, keeping its record under .flai-cache/tests/<tier>/ and opening a thread on a failed run; the dashboard's Ops › Tests page lists each manual tier (tests.manual) and runs one through test.run's tier. The host's cron or systemd timer is no longer needed.
