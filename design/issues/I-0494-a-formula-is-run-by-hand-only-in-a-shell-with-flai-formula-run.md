---
id: I-0494
title: A formula is run by hand only in a shell, with flai formula run
class: efficiency
status: open
count: 1
first_reported: 2026-12-16T16:27:08Z
last_reported: 2026-12-16T16:27:08Z
updated: 2026-12-17T08:26:26Z
---

# I-0494 A formula is run by hand only in a shell, with flai formula run

## Description
A formula is run by hand only in a shell, with flai formula run

## Instances

### 2026-12-16T16:27:08Z
Story: S-0977.
flai formula run <name> makes a formula's story and tasks, with the operator's inputs. The dashboard makes an instance only as part of an import, and flai serve only on a schedule; flai on the host offers the dashboard no method to run a formula the operator picks, and no page lists formulas to run (docs/operators/index.md, Writing and running a formula). Found while listing what the operator still does in a shell (ADR-0385); the cost of one occurrence was not measured.

## Remediation

Story S-0984 remediates this issue, created from it at 2026-12-17T08:26:26Z.
