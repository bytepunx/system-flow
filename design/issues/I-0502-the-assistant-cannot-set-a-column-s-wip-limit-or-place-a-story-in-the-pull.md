---
id: I-0502
title: The assistant cannot set a column's WIP limit or place a story in the pull order by hand, even when the operator asks it to
class: efficiency
status: open
count: 1
first_reported: 2026-12-17T20:28:09Z
last_reported: 2026-12-17T20:28:09Z
updated: 2027-01-02T09:00:21Z
---

# I-0502 The assistant cannot set a column's WIP limit or place a story in the pull order by hand, even when the operator asks it to

## Description
The assistant cannot set a column's WIP limit or place a story in the pull order by hand, even when the operator asks it to

## Instances

### 2026-12-17T20:28:09Z
Project: spotter.
The operator asked the assistant to plan, finalize, and order the stories by their dependency chain, and said it could change WIP limits as needed. flai guard refused flai board limit (the assistant role file lists no such call) and refused flai order with --top or --after (only flai order --by <policy> --apply is allowed). No policy orders by dependency, so the ready column could only be ordered by cost of delay, and the in-progress limit stayed at 2 with one of the two slots held by a story blocked on the operator. The operator has to run flai board limit and flai order <story> --before/--after themselves, or drag the cards on the dashboard.

## Remediation

Story S-1207 remediates this issue, created from it at 2027-01-02T09:00:21Z.
